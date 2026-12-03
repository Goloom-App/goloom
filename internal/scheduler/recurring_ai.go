package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"git.f4mily.net/goloom/internal/aijobs"
	"git.f4mily.net/goloom/internal/domain"
)

const (
	recurringPostKindMain         = "main"
	recurringPostKindAnnouncement = "announcement"
)

func (s *Service) shouldEnhanceRecurringWithAI(ctx context.Context, tmpl domain.PostTemplate) bool {
	if !tmpl.AiEnhanceEnabled || s.jobManager == nil {
		return false
	}
	team, err := s.store.GetTeamByID(ctx, tmpl.TeamID)
	if err != nil || !team.IsAIEnabled {
		return false
	}
	return true
}

func (s *Service) shouldEnhanceRecurringAnnouncementWithAI(ctx context.Context, tmpl domain.PostTemplate) bool {
	if !tmpl.AnnouncementEnabled || !tmpl.AiEnhanceEnabled || !tmpl.AiEnhanceAnnouncement || s.jobManager == nil {
		return false
	}
	if strings.TrimSpace(tmpl.AnnouncementContent) == "" {
		return false
	}
	team, err := s.store.GetTeamByID(ctx, tmpl.TeamID)
	if err != nil || !team.IsAIEnabled {
		return false
	}
	return true
}

func expandedAnnouncementReference(tmpl domain.PostTemplate, mainEventAt time.Time) (content, title string) {
	if !tmpl.AnnouncementEnabled || strings.TrimSpace(tmpl.AnnouncementContent) == "" {
		return "", ""
	}
	daysBefore := tmpl.AnnouncementDaysBefore
	if daysBefore <= 0 {
		daysBefore = 2
	}
	announceAt := mainEventAt.Add(-time.Duration(daysBefore) * 24 * time.Hour)
	counterVal := tmpl.AnnouncementCounterNext
	if counterVal < 1 {
		counterVal = 1
	}
	mainCounterVal := tmpl.CounterNext
	if mainCounterVal < 1 {
		mainCounterVal = 1
	}
	content = domain.ExpandDynamicVariables(tmpl.AnnouncementContent, announceAt, &counterVal, &mainEventAt, &mainCounterVal)
	title = domain.ExpandPostTemplateTitle(tmpl.AnnouncementTitle, announceAt, counterVal, &mainEventAt, &mainCounterVal)
	return content, title
}

func (s *Service) submitRecurringAIEnhancement(
	ctx context.Context,
	tmpl domain.PostTemplate,
	expandedContent string,
	expandedTitle string,
	scheduledAt time.Time,
	draft bool,
	occurrenceAt time.Time,
) error {
	annRefContent, annRefTitle := expandedAnnouncementReference(tmpl, occurrenceAt)
	return s.submitRecurringAIJob(ctx, recurringAIJobInput{
		tmpl:            tmpl,
		postKind:        recurringPostKindMain,
		expandedContent: expandedContent,
		expandedTitle:   expandedTitle,
		scheduledAt:     scheduledAt,
		draft:           draft,
		targetAccounts:  tmpl.TargetAccountIDs,
		templateCounter: tmpl.CounterNext,
		occurrenceAt:    occurrenceAt,
		annRefContent:   annRefContent,
		annRefTitle:     annRefTitle,
		mainEventAt:     &occurrenceAt,
	})
}

func (s *Service) submitRecurringAnnouncementAIEnhancement(
	ctx context.Context,
	tmpl domain.PostTemplate,
	expandedContent string,
	expandedTitle string,
	scheduledAt time.Time,
	mainEventAt time.Time,
) error {
	targets := tmpl.AnnouncementTargetAccountIDs
	if len(targets) == 0 {
		targets = tmpl.TargetAccountIDs
	}
	return s.submitRecurringAIJob(ctx, recurringAIJobInput{
		tmpl:            tmpl,
		postKind:        recurringPostKindAnnouncement,
		expandedContent: expandedContent,
		expandedTitle:   expandedTitle,
		scheduledAt:     scheduledAt,
		draft:           tmpl.OutputMode.IsExplicitDraft(),
		targetAccounts:  targets,
		templateCounter: tmpl.AnnouncementCounterNext,
		occurrenceAt:    mainEventAt,
		mainEventAt:     &mainEventAt,
	})
}

type recurringAIJobInput struct {
	tmpl            domain.PostTemplate
	postKind        string
	expandedContent string
	expandedTitle   string
	scheduledAt     time.Time
	draft           bool
	targetAccounts  []string
	templateCounter int
	annRefContent   string
	annRefTitle     string
	occurrenceAt    time.Time
	mainEventAt     *time.Time
}

func (s *Service) submitRecurringAIJob(ctx context.Context, in recurringAIJobInput) error {
	outputMode := domain.NormalizeAutomationOutputMode(string(in.tmpl.OutputMode))
	params := map[string]any{
		"source_content":      in.expandedContent,
		"prompt_hint":         strings.TrimSpace(in.tmpl.PromptHint),
		"title_hint":          strings.TrimSpace(in.tmpl.TitleHint),
		"target_account_ids":  in.targetAccounts,
		"schedule":            false,
		"recurring_post_kind": in.postKind,
		"post_scheduled_at":   in.scheduledAt.UTC().Format(time.RFC3339),
	}
	if in.postKind == recurringPostKindAnnouncement {
		daysBefore := in.tmpl.AnnouncementDaysBefore
		if daysBefore <= 0 {
			daysBefore = 2
		}
		params["days_before_main_event"] = daysBefore
	}
	if in.annRefContent != "" {
		params["announcement_reference_content"] = in.annRefContent
		if in.annRefTitle != "" {
			params["announcement_reference_title"] = in.annRefTitle
		}
	}
	if in.mainEventAt != nil {
		params["main_event_at"] = in.mainEventAt.UTC().Format(time.RFC3339)
	}
	params["recurring_automation"] = map[string]any{
		"template_id":              in.tmpl.ID,
		"post_kind":                in.postKind,
		"output_mode":              string(outputMode),
		"scheduled_at":             in.scheduledAt.UTC().Format(time.RFC3339),
		"template_occurrence_at":   in.occurrenceAt.UTC().Format(time.RFC3339),
		"draft":                    in.draft,
		"post_title":               in.expandedTitle,
		"fallback_content":         in.expandedContent,
		"template_counter":         in.templateCounter,
		"visibility":               in.tmpl.Visibility,
		"media_ids":                in.tmpl.MediaIDs,
		"media_exclude_by_account": in.tmpl.MediaExcludeByAccount,
	}
	paramsRaw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(struct {
		Params json.RawMessage `json:"params"`
	}{Params: paramsRaw})
	if err != nil {
		return err
	}

	job, err := s.jobManager.SubmitJob(ctx, domain.AIJob{
		Origin:       domain.AIJobOriginAutomation,
		TeamID:       in.tmpl.TeamID,
		AuthorUserID: in.tmpl.AuthorUserID,
		Type:         domain.AIJobTypeVoiceEngine,
		Payload:      payload,
	})
	if err != nil {
		if errors.Is(err, aijobs.ErrAIServiceNotConfigured) {
			return err
		}
		return fmt.Errorf("submit recurring ai job: %w", err)
	}
	if job.Status == domain.AIJobStatusFailed {
		return fmt.Errorf("recurring ai job dispatch failed")
	}
	s.logger.InfoContext(ctx, "recurring materialize: ai enhancement queued",
		"template_id", in.tmpl.ID, "job_id", job.ID, "post_kind", in.postKind)
	return nil
}
