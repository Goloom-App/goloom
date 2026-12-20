package postgres

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"git.f4mily.net/goloom/internal/domain"
)

func (s *Store) ListPostedTargetsForMetricSync(ctx context.Context, notBefore time.Time, utcDay string, limit int) ([]domain.PostedTargetForMetricSync, error) {
	if limit <= 0 {
		limit = 500
	}
	now := time.Now().UTC()
	recentPostCutoff := now.Add(-72 * time.Hour)
	recentSyncCutoff := now.Add(-10 * time.Minute)
	olderSyncCutoff := now.Add(-2 * time.Hour)
	utcDay = strings.TrimSpace(utcDay)
	if utcDay == "" {
		utcDay = time.Now().UTC().Format("2006-01-02")
	}
	_ = utcDay
	const query = `
		select t.post_id, t.published_url, t.publish_metadata,
		       a.id, a.team_id, a.provider, a.auth_type, coalesce(a.provider_instance_id::text, ''), a.instance_url, a.username, a.remote_account_id,
		       a.avatar_url,
		       a.access_token_ciphertext, a.refresh_token_ciphertext, a.max_chars_override, a.created_at
		from scheduled_post_targets t
		inner join scheduled_posts p on p.id = t.post_id
		inner join social_accounts a on a.id = t.account_id
		where t.status = 'posted'
		  and a.provider <> 'instagram'
		  and p.status = 'posted'
		  and t.published_url is not null and trim(t.published_url) <> ''
		  and (p.updated_at >= $1 or p.scheduled_at >= $1)
		  and (
			t.metrics_last_sync_at is null
			or (
				greatest(p.updated_at, p.scheduled_at) >= $2
				and t.metrics_last_sync_at <= $3
			)
			or (
				greatest(p.updated_at, p.scheduled_at) < $2
				and t.metrics_last_sync_at <= $4
			)
		  )
		order by (t.metrics_last_sync_at is null) desc, p.updated_at desc
		limit $5
	`

	rows, err := s.pool.Query(ctx, query, notBefore.UTC(), recentPostCutoff, recentSyncCutoff, olderSyncCutoff, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.PostedTargetForMetricSync
	for rows.Next() {
		var row domain.PostedTargetForMetricSync
		var publishMetadataJSON []byte
		if err := rows.Scan(
			&row.PostID,
			&row.PublishedURL,
			&publishMetadataJSON,
			&row.Account.ID,
			&row.Account.TeamID,
			&row.Account.Provider,
			&row.Account.AuthType,
			&row.Account.ProviderInstanceID,
			&row.Account.InstanceURL,
			&row.Account.Username,
			&row.Account.RemoteAccountID,
			&row.Account.AvatarURL,
			&row.Account.AccessTokenCiphertext,
			&row.Account.RefreshTokenCiphertext,
			&row.Account.MaxCharsOverride,
			&row.Account.CreatedAt,
		); err != nil {
			return nil, err
		}
		row.PublishMetadata = decodePublishMetadata(publishMetadataJSON)
		out = append(out, row)
	}
	return out, rows.Err()
}

func decodePublishMetadata(raw []byte) map[string]string {
	if len(raw) == 0 {
		return nil
	}
	var meta map[string]string
	if err := json.Unmarshal(raw, &meta); err != nil {
		return nil
	}
	return meta
}

func (s *Store) UpsertPostMetrics(ctx context.Context, postID, accountID string, metrics map[string]int64, recordedAt string) error {
	if len(metrics) == 0 {
		return nil
	}
	utcDay := strings.TrimSpace(recordedAt)
	if utcDay == "" {
		utcDay = time.Now().UTC().Format("2006-01-02")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for name, val := range metrics {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if _, err := tx.Exec(ctx, `
			insert into post_metrics (post_id, account_id, metric, value, updated_at)
			values ($1, $2, $3, $4, now())
			on conflict (post_id, account_id, metric) do update
			set value = excluded.value, updated_at = excluded.updated_at`,
			postID, accountID, name, val,
		); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			insert into post_metrics_history (post_id, account_id, metric, value, recorded_at)
			values ($1, $2, $3, $4, $5::date)
			on conflict (post_id, account_id, metric, recorded_at) do update
			set value = excluded.value`,
			postID, accountID, name, val, utcDay,
		); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) MarkScheduledPostTargetMetricsSynced(ctx context.Context, postID, accountID, utcDay string) error {
	utcDay = strings.TrimSpace(utcDay)
	if utcDay == "" {
		return nil
	}
	_, err := s.pool.Exec(ctx, `
		update scheduled_post_targets
		set metrics_last_sync_date = $3, metrics_last_sync_at = now()
		where post_id = $1 and account_id = $2`,
		postID, accountID, utcDay,
	)
	return err
}
