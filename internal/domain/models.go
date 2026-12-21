package domain

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// ErrNotFound marks a missing record. Stores wrap it (alongside the driver's
// no-rows error) so callers can detect not-found independent of the backend.
var ErrNotFound = errors.New("record not found")

// ErrRSSDailyLimit means no daily capacity remains for a new RSS reservation.
var ErrRSSDailyLimit = errors.New("RSS daily limit reached")

// ErrProviderInstanceInUse is returned when deleting a provider instance that still has social accounts linked.
var ErrProviderInstanceInUse = errors.New("provider instance still has connected social accounts")

// ErrProviderInstanceNotFound is returned when deleting a provider instance that does not exist.
var ErrProviderInstanceNotFound = errors.New("provider instance not found")

// ErrPastScheduledAt rejects scheduling a non-draft post in the past: the
// scheduler publishes such posts immediately, so a request with a past
// timestamp must fail instead of silently turning into an immediate publish.
var ErrPastScheduledAt = errors.New("scheduled_at must be in the future")

// ErrReviewCompleteConflict is returned when an explicit queue review-transition
// (review_complete) targets a post that is no longer a draft — e.g. a composer
// save scheduled it concurrently. The stale action must not overwrite the newer
// state, so the caller gets a 409 conflict.
var ErrReviewCompleteConflict = errors.New("post already left the review queue")

// ErrPushSubscriptionNotFound is returned when a push subscription does not
// exist for the requesting user (or at all).
var ErrPushSubscriptionNotFound = errors.New("push subscription not found")

// ErrVAPIDKeysNotSet is returned when no VAPID key pair has been persisted yet.
var ErrVAPIDKeysNotSet = errors.New("vapid keys not set")

// BootstrapAdminSubject is the fixed users.subject for the bootstrap / API-token administrator.
const BootstrapAdminSubject = "local-admin"

const (
	TemplatePostRoleMain         = "main"
	TemplatePostRoleAnnouncement = "announcement"
)

type TeamRole string

const (
	RoleOwner  TeamRole = "owner"
	RoleEditor TeamRole = "editor"
	RoleViewer TeamRole = "viewer"
)

type AccountAuthType string

const (
	AccountAuthTypeOAuthToken  AccountAuthType = "oauth_token"
	AccountAuthTypeAppPassword AccountAuthType = "app_password"
)

type PostStatus string

const (
	PostStatusPending    PostStatus = "pending"
	PostStatusProcessing PostStatus = "processing"
	PostStatusPosted     PostStatus = "posted"
	PostStatusFailed     PostStatus = "failed"
	PostStatusCancelled  PostStatus = "cancelled"
	PostStatusDraft      PostStatus = "draft"
)

type PostSource string

const (
	PostSourceScheduled  PostSource = "scheduled"
	PostSourceImported   PostSource = "imported"
	PostSourceAutomation PostSource = "automation"
)

type AIJobType string

const (
	AIJobTypeVoiceEngine       AIJobType = "voice_engine"
	AIJobTypeCampaignAutopilot AIJobType = "campaign_autopilot"
	AIJobTypeProactiveTrigger  AIJobType = "proactive_trigger"
	AIJobTypeProfileAnalysis   AIJobType = "profile_analysis"
	AIJobTypeVibePreview       AIJobType = "vibe_preview"
	AIJobTypeProfileAssistant  AIJobType = "profile_assistant"
)

type AIJobStatus string

const (
	AIJobStatusPending    AIJobStatus = "pending"
	AIJobStatusProcessing AIJobStatus = "processing"
	AIJobStatusCompleted  AIJobStatus = "completed"
	AIJobStatusFailed     AIJobStatus = "failed"
)

// Post visibility values aligned with Mastodon API.
const (
	PostVisibilityPublic   = "public"
	PostVisibilityUnlisted = "unlisted"
	PostVisibilityPrivate  = "private"
	PostVisibilityDirect   = "direct"
)

// NormalizePostVisibility returns a supported visibility or public.
func NormalizePostVisibility(v string) string {
	n := strings.ToLower(strings.TrimSpace(v))
	switch n {
	case PostVisibilityPublic, PostVisibilityUnlisted, PostVisibilityPrivate, PostVisibilityDirect:
		return n
	default:
		return PostVisibilityPublic
	}
}

// NormalizeAccountContentOverride keeps only overrides for accounts targeted by this post.
func NormalizeAccountContentOverride(over map[string]string, targetAccounts []string) map[string]string {
	if len(over) == 0 {
		return nil
	}
	targets := make(map[string]struct{})
	for _, id := range targetAccounts {
		targets[id] = struct{}{}
	}
	out := make(map[string]string)
	for accountID, content := range over {
		content = strings.TrimSpace(content)
		if content == "" {
			continue
		}
		if _, ok := targets[accountID]; !ok {
			continue
		}
		out[accountID] = content
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// NormalizeMediaIDs trims and drops empty platform media IDs.
func NormalizeMediaIDs(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id != "" {
			out = append(out, id)
		}
	}
	return out
}

// NormalizeMediaExcludeByAccount trims keys/values and keeps only exclusions for attachments on this post.
func NormalizeMediaExcludeByAccount(ex map[string][]string, mediaIDs []string) map[string][]string {
	if len(ex) == 0 {
		return nil
	}
	allowed := make(map[string]struct{})
	for _, id := range NormalizeMediaIDs(mediaIDs) {
		allowed[id] = struct{}{}
	}
	out := make(map[string][]string)
	for accountID, xs := range ex {
		accountID = strings.TrimSpace(accountID)
		if accountID == "" {
			continue
		}
		var filtered []string
		for _, mid := range xs {
			mid = strings.TrimSpace(mid)
			if mid == "" {
				continue
			}
			if len(allowed) > 0 {
				if _, ok := allowed[mid]; !ok {
					continue
				}
			}
			filtered = append(filtered, mid)
		}
		filtered = NormalizeMediaIDs(filtered)
		if len(filtered) > 0 {
			out[accountID] = filtered
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// FilterMediaIDsForAccount returns attachments this destination publishes after exclusions.
func FilterMediaIDsForAccount(all []string, excludeByAccount map[string][]string, accountID string) []string {
	all = NormalizeMediaIDs(all)
	if len(all) == 0 || excludeByAccount == nil {
		return append([]string(nil), all...)
	}
	xs := excludeByAccount[strings.TrimSpace(accountID)]
	if len(xs) == 0 {
		return append([]string(nil), all...)
	}
	drop := make(map[string]struct{})
	for _, id := range xs {
		id = strings.TrimSpace(id)
		if id != "" {
			drop[id] = struct{}{}
		}
	}
	out := make([]string, 0, len(all))
	for _, id := range all {
		if _, omit := drop[id]; !omit {
			out = append(out, id)
		}
	}
	return out
}

type User struct {
	ID         string    `json:"id"`
	Email      string    `json:"email"`
	Name       string    `json:"name"`
	PictureURL string    `json:"picture_url"`
	Subject    string    `json:"subject"`
	IsAdmin    bool      `json:"is_admin"`
	TourDone   bool      `json:"tour_done"`
	CreatedAt  time.Time `json:"created_at"`
}

type Team struct {
	ID              string                    `json:"id"`
	Name            string                    `json:"name"`
	Description     string                    `json:"description"`
	IsAIEnabled     bool                      `json:"is_ai_enabled"`
	SchedulingPrefs TeamSchedulingPreferences `json:"scheduling_preferences"`
	BrandColor      string                    `json:"brand_color"`
	CreatedAt       time.Time                 `json:"created_at"`
}

type BrandIdentity struct {
	Archetype      string `json:"archetype,omitempty"`
	Persona        string `json:"persona,omitempty"`
	Industry       string `json:"industry"`
	MainValue      string `json:"main_value"`
	TargetAudience string `json:"target_audience"`
}

type BrandLanguageDNA struct {
	SentenceStyle    string   `json:"sentence_style"`
	PreferredWords   []string `json:"preferred_words"`
	SignaturePhrases []string `json:"signature_phrases,omitempty"`
	HumorStyle       string   `json:"humor_style"`
	AntiAIOverride   bool     `json:"anti_ai_override,omitempty"`
}

type BrandReachStrategy struct {
	HookStyle string `json:"hook_style"`
	CTAFocus  string `json:"cta_focus"`
}

type StyleMetadata struct {
	Tonality          string              `json:"tonality"`
	FormattingRules   []string            `json:"formatting_rules"`
	BannedWords       []string            `json:"banned_words"`
	MaxHashtags       int                 `json:"max_hashtags"`
	PreferredLanguage string              `json:"preferred_language"`
	Identity          *BrandIdentity      `json:"identity,omitempty"`
	LanguageDNA       *BrandLanguageDNA   `json:"language_dna,omitempty"`
	ReachStrategy     *BrandReachStrategy `json:"reach_strategy,omitempty"`
}

type KnowledgeSourceType string

const (
	KnowledgeSourceText KnowledgeSourceType = "text"
	KnowledgeSourceURL  KnowledgeSourceType = "url"
	KnowledgeSourceFile KnowledgeSourceType = "file"
)

type KnowledgeSource struct {
	ID        string              `json:"id"`
	TeamID    string              `json:"team_id"`
	Type      KnowledgeSourceType `json:"type"`
	Name      string              `json:"name"`
	Content   string              `json:"content"`
	SourceURL string              `json:"source_url,omitempty"`
	MediaID   string              `json:"media_id,omitempty"`
	CreatedAt time.Time           `json:"created_at"`
	UpdatedAt time.Time           `json:"updated_at"`
}

type TeamProfile struct {
	ID                 string        `json:"id"`
	TeamID             string        `json:"team_id"`
	StyleMetadata      StyleMetadata `json:"style_metadata"`
	AutoPublishEnabled bool          `json:"auto_publish_enabled"`
	CreatedAt          time.Time     `json:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at"`
}

type CampaignFormat struct {
	// Nil inherits team knowledge; empty explicitly disables additional knowledge.
	KnowledgeSourceIDs []string        `json:"knowledge_source_ids"`
	ID                 string          `json:"id"`
	TeamID             string          `json:"team_id"`
	Name               string          `json:"name"`
	Weekday            *int            `json:"weekday,omitempty"`
	Structure          json.RawMessage `json:"structure"`
	RequiredHashtags   []string        `json:"required_hashtags"`
	IsActive           bool            `json:"is_active"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

type StyleExample struct {
	ID        string    `json:"id"`
	TeamID    string    `json:"team_id"`
	Platform  string    `json:"platform"`
	Content   string    `json:"content"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
}

const (
	AIJobOriginUser       = "user"
	AIJobOriginAutomation = "automation"
	AIJobOriginPreview    = "preview"
)

type AIJob struct {
	Origin       string          `json:"-"`
	ID           string          `json:"id"`
	TeamID       string          `json:"team_id"`
	AuthorUserID string          `json:"author_user_id"`
	Type         AIJobType       `json:"type"`
	Status       AIJobStatus     `json:"status"`
	Payload      json.RawMessage `json:"payload"`
	Result       json.RawMessage `json:"result"`
	ErrorMessage string          `json:"error_message,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	CompletedAt  *time.Time      `json:"completed_at,omitempty"`
}

// AIServiceConfig stores the per-team LLM provider configuration. The API key
// is encrypted at rest and never serialized in API responses; APIKeySet tells
// clients whether a key is present.
type AIServiceConfig struct {
	ID          string    `json:"id"`
	TeamID      *string   `json:"team_id,omitempty"`
	Provider    string    `json:"provider"`
	Model       string    `json:"model"`
	BaseURL     string    `json:"base_url"`
	Description string    `json:"description"`
	APIKey      string    `json:"-"`
	APIKeySet   bool      `json:"api_key_set"`
	CreatedAt   time.Time `json:"created_at"`
}

type RSSInitialSyncMode string

const (
	RSSInitialSyncBaseline      RSSInitialSyncMode = "baseline"
	RSSInitialSyncPublishLatest RSSInitialSyncMode = "publish_latest"
)

func NormalizeRSSInitialSyncMode(raw string) RSSInitialSyncMode {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case string(RSSInitialSyncPublishLatest):
		return RSSInitialSyncPublishLatest
	default:
		return RSSInitialSyncBaseline
	}
}

type AutomationOutputMode string

const (
	AutomationOutputDraft      AutomationOutputMode = "draft"
	AutomationOutputScheduled  AutomationOutputMode = "scheduled"
	AutomationOutputPublishNow AutomationOutputMode = "publish_now"
)

const DefaultRSSContentTemplate = "{title}\n\n{link}"
const DefaultRSSTitleTemplate = "{title}"

// IsExplicitDraft distinguishes draft mode from legacy missing output modes.
func (mode AutomationOutputMode) IsExplicitDraft() bool {
	return strings.EqualFold(strings.TrimSpace(string(mode)), string(AutomationOutputDraft))
}

func NormalizeAutomationOutputMode(raw string) AutomationOutputMode {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case string(AutomationOutputScheduled):
		return AutomationOutputScheduled
	case string(AutomationOutputPublishNow):
		return AutomationOutputPublishNow
	default:
		return AutomationOutputDraft
	}
}

type RSSFeedConfig struct {
	// Nil inherits team knowledge; empty explicitly disables additional knowledge.
	KnowledgeSourceIDs       []string             `json:"knowledge_source_ids"`
	ExhaustedItemsCount      int                  `json:"exhausted_items_count"`
	ID                       string               `json:"id"`
	TeamID                   string               `json:"team_id"`
	FeedURL                  string               `json:"feed_url"`
	Name                     string               `json:"name"`
	IsActive                 bool                 `json:"is_active"`
	AiEnhanceEnabled         bool                 `json:"ai_enhance_enabled"`
	ArticleEnrichmentEnabled bool                 `json:"article_enrichment_enabled"`
	ContentTemplate          string               `json:"content_template"`
	TitleTemplate            string               `json:"title_template"`
	TitleHint                string               `json:"title_hint"`
	OutputMode               AutomationOutputMode `json:"output_mode"`
	MaxPostsPerDay           int                  `json:"max_posts_per_day"`
	CounterNext              int                  `json:"counter_next"`
	PromptHint               string               `json:"prompt_hint"`
	EditorialGoal            string               `json:"editorial_goal"`
	DesiredLength            string               `json:"desired_length"`
	TargetAccountIDs         []string             `json:"target_account_ids"`
	Tonality                 string               `json:"tonality"`
	InitialSyncMode          RSSInitialSyncMode   `json:"initial_sync_mode"`
	LastFetchedAt            *time.Time           `json:"last_fetched_at,omitempty"`
	CreatedAt                time.Time            `json:"created_at"`
}

func NormalizeRSSEditorialGoal(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "teaser", "summary":
		return strings.TrimSpace(strings.ToLower(value))
	default:
		return "auto"
	}
}

func NormalizeRSSDesiredLength(value string) string {
	switch strings.TrimSpace(strings.ToLower(value)) {
	case "short", "detailed":
		return strings.TrimSpace(strings.ToLower(value))
	default:
		return "auto"
	}
}

func (f RSSFeedConfig) NormalizedContentTemplate() string {
	if strings.TrimSpace(f.ContentTemplate) == "" {
		return DefaultRSSContentTemplate
	}
	return f.ContentTemplate
}

func (f RSSFeedConfig) NormalizedTitleTemplate() string {
	if strings.TrimSpace(f.TitleTemplate) == "" {
		return DefaultRSSTitleTemplate
	}
	return f.TitleTemplate
}

func (f RSSFeedConfig) NormalizedMaxPostsPerDay() int {
	if f.MaxPostsPerDay <= 0 {
		return 10
	}
	return f.MaxPostsPerDay
}

type ProactiveTriggerSettings struct {
	ID                      string    `json:"id"`
	TeamID                  string    `json:"team_id"`
	ContentGapThresholdDays int       `json:"content_gap_threshold_days"`
	AutoFillEnabled         bool      `json:"auto_fill_enabled"`
	MaxTriggersPerDay       int       `json:"max_triggers_per_day"`
	CronSchedule            string    `json:"cron_schedule"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

// ExternalPostMonitorSettings controls automatic import of posts published outside goloom.
type ExternalPostMonitorSettings struct {
	ID                  string     `json:"id,omitempty"`
	TeamID              string     `json:"team_id"`
	Enabled             bool       `json:"enabled"`
	BackfillCompletedAt *time.Time `json:"backfill_completed_at,omitempty"`
	LastSyncAt          *time.Time `json:"last_sync_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at,omitempty"`
	UpdatedAt           time.Time  `json:"updated_at,omitempty"`
}

// UpsertExternalPostMonitorInput is the PUT body for external post monitor settings.
type UpsertExternalPostMonitorInput struct {
	Enabled bool `json:"enabled"`
}

// ImportedPostInput carries provider post data for CreateImportedPost.
type ImportedPostInput struct {
	AccountID       string
	RemotePostID    string
	Content         string
	PublishedAt     time.Time
	PublishedURL    string
	PublishMetadata map[string]string
}

type AIAccountSummary struct {
	ID       string `json:"id"`
	Provider string `json:"provider"`
	Username string `json:"username"`
	MaxChars int    `json:"max_chars"`
}

type AIContext struct {
	Team             Team                   `json:"team"`
	Profile          *TeamProfile           `json:"profile,omitempty"`
	CampaignFormats  []CampaignFormat       `json:"campaign_formats"`
	StyleExamples    []StyleExample         `json:"style_examples"`
	KnowledgeSources []KnowledgeSource      `json:"knowledge_sources"`
	RecentPosts      []ScheduledPost        `json:"recent_posts"`
	Accounts         []AIAccountSummary     `json:"accounts,omitempty"`
	UpcomingPosts    []ScheduledPost        `json:"upcoming_posts,omitempty"`
	EngagementHours  []EngagementHourBucket `json:"engagement_hours,omitempty"`
	TopHashtags      []HashtagPerformance   `json:"top_hashtags,omitempty"`
}

const AIContextRecentPostsLimit = 50
const AIContextUpcomingPostsLimit = 50

type AIChatMessageRole string

const (
	AIChatMessageRoleUser      AIChatMessageRole = "user"
	AIChatMessageRoleAssistant AIChatMessageRole = "assistant"
	AIChatMessageRoleSystem    AIChatMessageRole = "system"
	AIChatMessageRoleTool      AIChatMessageRole = "tool"
)

type AIChatMentionType string

const (
	AIChatMentionTypeCampaign  AIChatMentionType = "campaign"
	AIChatMentionTypeRecurring AIChatMentionType = "recurring"
	AIChatMentionTypeRSS       AIChatMentionType = "rss"
	AIChatMentionTypeAccount   AIChatMentionType = "account"
)

type AIChatMention struct {
	Type AIChatMentionType `json:"type"`
	ID   string            `json:"id"`
	Name string            `json:"name"`
}

// AIChatToolResult is a compact record of one tool outcome of an earlier turn
// (tool name plus a short summary such as "post_id=…"). The client keeps it on
// the assistant message it belongs to and sends it back so the model still
// knows what already exists; the server caps its size.
type AIChatToolResult struct {
	Tool    string `json:"tool"`
	Summary string `json:"summary"`
}

type AIChatMessage struct {
	Role        AIChatMessageRole  `json:"role"`
	Content     string             `json:"content"`
	Mentions    []AIChatMention    `json:"mentions,omitempty"`
	ToolResults []AIChatToolResult `json:"tool_results,omitempty"`
}

type AIChatRequest struct {
	Messages []AIChatMessage `json:"messages"`
	// ViewContext is an opaque snapshot of what the user is currently looking at
	// in the app (active section, focused entity, visible data). The assistant
	// reads it via the get_current_view tool and a one-line summary in its prompt
	// so it can help with what's on screen.
	ViewContext json.RawMessage `json:"view_context,omitempty"`
}

// MaxCharsForProvider returns the default character limit for a provider, honoring per-account overrides.
func MaxCharsForProvider(provider string, override *int) int {
	if override != nil && *override > 0 {
		return *override
	}
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "instagram":
		return 2200
	case "bluesky":
		return 300
	case "friendica":
		return 5000
	case "mastodon":
		return 500
	default:
		return 500
	}
}

type TeamInvitation struct {
	ID              string    `json:"id"`
	TeamID          string    `json:"team_id"`
	Email           string    `json:"email"`
	Role            TeamRole  `json:"role"`
	ExpiresAt       time.Time `json:"expires_at"`
	CreatedByUserID string    `json:"created_by_user_id"`
	CreatedAt       time.Time `json:"created_at"`
}

type CreateTeamInvitationInput struct {
	Email string   `json:"email"`
	Role  TeamRole `json:"role"`
}

type AcceptTeamInvitationInput struct {
	Token string `json:"token"`
}

type MigrateAccountInput struct {
	TargetTeamID string `json:"target_team_id"`
}

type TeamMembership struct {
	UserID    string    `json:"user_id"`
	TeamID    string    `json:"team_id"`
	Role      TeamRole  `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// PushSubscription is a standards-based Web Push subscription registered for a
// single authenticated user on a single device. Enabled is the per-device
// master switch: when false, no notification is delivered to this device.
type PushSubscription struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Endpoint  string    `json:"endpoint"`
	P256dh    string    `json:"p256dh"`
	Auth      string    `json:"auth"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TeamNotificationPref is the per-user opt-in for review notifications of one
// team. Only teams where the user holds the owner or editor role are eligible;
// a missing row is treated as "enabled by default".
type TeamNotificationPref struct {
	UserID    string    `json:"user_id"`
	TeamID    string    `json:"team_id"`
	TeamName  string    `json:"team_name,omitempty"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// VAPIDKeys is the persisted application-server key pair (RFC 8292) used to
// authorize Web Push deliveries. It is stored as a single row so a server
// restart does not invalidate previously registered device subscriptions.
type VAPIDKeys struct {
	PublicKey  string    `json:"public_key"`
	PrivateKey string    `json:"private_key"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SocialAccount struct {
	ID                     string          `json:"id"`
	TeamID                 string          `json:"team_id"`
	Name                   string          `json:"name"`
	Provider               string          `json:"provider"`
	AuthType               AccountAuthType `json:"auth_type"`
	ProviderInstanceID     string          `json:"provider_instance_id,omitempty"`
	InstanceURL            string          `json:"instance_url"`
	Username               string          `json:"username"`
	RemoteAccountID        string          `json:"remote_account_id"`
	AvatarURL              string          `json:"avatar_url,omitempty"`
	AccessTokenCiphertext  string          `json:"-"`
	RefreshTokenCiphertext string          `json:"-"`
	MaxCharsOverride       *int            `json:"max_chars_override,omitempty"`
	AccessTokenExpiresAt   *time.Time      `json:"access_token_expires_at,omitempty"`
	AccountMetricsSyncedAt *time.Time      `json:"account_metrics_synced_at,omitempty"`
	PostEngagementSyncedAt *time.Time      `json:"post_engagement_synced_at,omitempty"`
	CreatedAt              time.Time       `json:"created_at"`
}

type ScheduledPost struct {
	ID                    string              `json:"id"`
	TeamID                string              `json:"team_id"`
	AuthorUserID          string              `json:"author_user_id"`
	Title                 string              `json:"title"`
	Content               string              `json:"content"`
	ScheduledAt           time.Time           `json:"scheduled_at"`
	Status                PostStatus          `json:"status"`
	Source                PostSource          `json:"source"`
	AttemptCount          int                 `json:"attempt_count"`
	LastError             string              `json:"last_error,omitempty"`
	CreatedAt             time.Time           `json:"created_at"`
	UpdatedAt             time.Time           `json:"updated_at"`
	TargetAccounts        []string            `json:"target_accounts"`
	PublishedLinks        map[string]string   `json:"published_links,omitempty"`
	Visibility            string              `json:"visibility,omitempty"`
	MediaIDs              []string            `json:"media_ids,omitempty"`
	MediaExcludeByAccount map[string][]string `json:"media_exclude_by_account,omitempty"`
	PostTemplateID        *string             `json:"post_template_id,omitempty"`
	TemplateCounter       *int                `json:"template_counter,omitempty"`
	TemplateOccurrenceAt  *time.Time          `json:"template_occurrence_at,omitempty"`
	TemplatePostRole      string              `json:"template_post_role,omitempty"`
	RSSFeedID             *string             `json:"rss_feed_id,omitempty"`
	AIJobID               *string             `json:"ai_job_id,omitempty"`
	AIFallbackReason      *string             `json:"ai_fallback_reason,omitempty"`
}

// PostTemplate drives recurring scheduled posts (stored in post_templates).
type PostTemplate struct {
	ID                           string               `json:"id"`
	TeamID                       string               `json:"team_id"`
	AuthorUserID                 string               `json:"author_user_id"`
	Title                        string               `json:"title"`
	Content                      string               `json:"content"`
	RecurrenceJSON               string               `json:"recurrence_json"`
	Visibility                   string               `json:"visibility"`
	MediaIDs                     []string             `json:"media_ids,omitempty"`
	MediaExcludeByAccount        map[string][]string  `json:"media_exclude_by_account,omitempty"`
	TargetAccountIDs             []string             `json:"target_account_ids"`
	Enabled                      bool                 `json:"enabled"`
	AiEnhanceEnabled             bool                 `json:"ai_enhance_enabled"`
	AiEnhanceAnnouncement        bool                 `json:"ai_enhance_announcement,omitempty"`
	OutputMode                   AutomationOutputMode `json:"output_mode"`
	PromptHint                   string               `json:"prompt_hint"`
	TitleHint                    string               `json:"title_hint"`
	Tonality                     string               `json:"tonality"`
	MaterializeHorizonDays       int                  `json:"materialize_horizon_days,omitempty"`
	NextMaterializeAt            *time.Time           `json:"next_materialize_at,omitempty"`
	CounterNext                  int                  `json:"counter_next"`
	AnnouncementEnabled          bool                 `json:"announcement_enabled"`
	AnnouncementTitle            string               `json:"announcement_title,omitempty"`
	AnnouncementContent          string               `json:"announcement_content,omitempty"`
	AnnouncementDaysBefore       int                  `json:"announcement_days_before,omitempty"`
	AnnouncementCounterNext      int                  `json:"announcement_counter_next,omitempty"`
	AnnouncementTargetAccountIDs []string             `json:"announcement_target_account_ids,omitempty"`
	CreatedAt                    time.Time            `json:"created_at"`
	UpdatedAt                    time.Time            `json:"updated_at"`
}

// PostTemplateLinkedPost is a scheduled post created from a recurring template.
type PostTemplateLinkedPost struct {
	ID                   string     `json:"id"`
	Status               PostStatus `json:"status"`
	TemplateOccurrenceAt time.Time  `json:"template_occurrence_at"`
	TemplatePostRole     string     `json:"template_post_role"`
	TemplateCounter      *int       `json:"template_counter,omitempty"`
}

// PostTemplateRegenerateResult summarizes a template regenerate run.
type PostTemplateRegenerateResult struct {
	DeletedPosts           int `json:"deleted_posts"`
	RegeneratedOccurrences int `json:"regenerated_occurrences"`
}

type CreatePostTemplateInput struct {
	Title                        string               `json:"title"`
	Content                      string               `json:"content"`
	RecurrenceJSON               string               `json:"recurrence_json"`
	Visibility                   string               `json:"visibility,omitempty"`
	MediaIDs                     []string             `json:"media_ids,omitempty"`
	MediaExcludeByAccount        map[string][]string  `json:"media_exclude_by_account,omitempty"`
	TargetAccountIDs             []string             `json:"target_account_ids"`
	Enabled                      *bool                `json:"enabled,omitempty"`
	AiEnhanceEnabled             *bool                `json:"ai_enhance_enabled,omitempty"`
	AiEnhanceAnnouncement        *bool                `json:"ai_enhance_announcement,omitempty"`
	OutputMode                   AutomationOutputMode `json:"output_mode,omitempty"`
	PromptHint                   string               `json:"prompt_hint,omitempty"`
	TitleHint                    string               `json:"title_hint,omitempty"`
	Tonality                     string               `json:"tonality,omitempty"`
	MaterializeHorizonDays       *int                 `json:"materialize_horizon_days,omitempty"`
	AnnouncesTemplateID          *string              `json:"announces_template_id,omitempty"` // deprecated: ignored on write
	AnnouncementEnabled          *bool                `json:"announcement_enabled,omitempty"`
	AnnouncementTitle            string               `json:"announcement_title,omitempty"`
	AnnouncementContent          string               `json:"announcement_content,omitempty"`
	AnnouncementDaysBefore       *int                 `json:"announcement_days_before,omitempty"`
	AnnouncementCounterNext      *int                 `json:"announcement_counter_next,omitempty"`
	AnnouncementTargetAccountIDs []string             `json:"announcement_target_account_ids,omitempty"`
	CounterNext                  *int                 `json:"counter_next,omitempty"`
}

type UpdatePostTemplateInput struct {
	Title                        *string               `json:"title,omitempty"`
	Content                      *string               `json:"content,omitempty"`
	RecurrenceJSON               *string               `json:"recurrence_json,omitempty"`
	Visibility                   *string               `json:"visibility,omitempty"`
	MediaIDs                     *[]string             `json:"media_ids,omitempty"`
	MediaExcludeByAccount        map[string][]string   `json:"media_exclude_by_account,omitempty"`
	TargetAccountIDs             *[]string             `json:"target_account_ids,omitempty"`
	Enabled                      *bool                 `json:"enabled,omitempty"`
	AiEnhanceEnabled             *bool                 `json:"ai_enhance_enabled,omitempty"`
	AiEnhanceAnnouncement        *bool                 `json:"ai_enhance_announcement,omitempty"`
	OutputMode                   *AutomationOutputMode `json:"output_mode,omitempty"`
	PromptHint                   *string               `json:"prompt_hint,omitempty"`
	TitleHint                    *string               `json:"title_hint,omitempty"`
	Tonality                     *string               `json:"tonality,omitempty"`
	MaterializeHorizonDays       *int                  `json:"materialize_horizon_days,omitempty"`
	AnnouncementEnabled          *bool                 `json:"announcement_enabled,omitempty"`
	AnnouncementTitle            *string               `json:"announcement_title,omitempty"`
	AnnouncementContent          *string               `json:"announcement_content,omitempty"`
	AnnouncementDaysBefore       *int                  `json:"announcement_days_before,omitempty"`
	AnnouncementCounterNext      *int                  `json:"announcement_counter_next,omitempty"`
	AnnouncementTargetAccountIDs *[]string             `json:"announcement_target_account_ids,omitempty"`
	CounterNext                  *int                  `json:"counter_next,omitempty"`
}

// ResolveAutomationPostTitle prefers an AI-generated title when present.
func ResolveAutomationPostTitle(templateTitle, aiTitle string) string {
	if t := strings.TrimSpace(aiTitle); t != "" {
		return t
	}
	return strings.TrimSpace(templateTitle)
}

// generatedTitleMaxRunes caps the length of a title derived from content.
const generatedTitleMaxRunes = 80

// GenerateTitleFromContent derives a short, human-readable title from post
// content: the first non-empty line, trimmed and capped. It is the single place
// a title is synthesised, used as the fallback for automation that has no
// explicit title (interactive callers require one instead). Returns "" only for
// empty content.
func GenerateTitleFromContent(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		runes := []rune(line)
		if len(runes) > generatedTitleMaxRunes {
			return strings.TrimRight(string(runes[:generatedTitleMaxRunes]), " ") + "…"
		}
		return line
	}
	return ""
}

// ResolvedPostInsert holds the persistence-ready scalar fields derived from a
// CreatePostInput that both store backends need identically (author, status,
// source and the optional template/feed references). Centralizing the resolution
// keeps the two stores from drifting; each only differs in SQL and time encoding.
type ResolvedPostInsert struct {
	AuthorID             string
	Status               PostStatus
	Source               PostSource
	TemplateID           *string
	TemplateCounter      *int
	TemplateOccurrenceAt *time.Time
	TemplateRole         string
	RSSFeedID            *string
}

// ResolvePostInsert computes the shared insert fields for a new scheduled post.
// A post is Draft when requested, otherwise Pending. The author defaults to the
// acting principal unless an explicit AuthorUserID is set (automation).
func ResolvePostInsert(principal AuthenticatedPrincipal, in CreatePostInput) ResolvedPostInsert {
	r := ResolvedPostInsert{
		AuthorID:     principal.User.ID,
		Status:       PostStatusPending,
		Source:       in.Source,
		TemplateRole: strings.TrimSpace(in.TemplatePostRole),
	}
	if in.Draft {
		r.Status = PostStatusDraft
	}
	if in.AuthorUserID != nil && strings.TrimSpace(*in.AuthorUserID) != "" {
		id := strings.TrimSpace(*in.AuthorUserID)
		r.AuthorID = id
	}
	if strings.TrimSpace(string(r.Source)) == "" {
		r.Source = PostSourceScheduled
	}
	if in.PostTemplateID != nil {
		if id := strings.TrimSpace(*in.PostTemplateID); id != "" {
			r.TemplateID = &id
		}
	}
	if in.TemplateCounter != nil {
		r.TemplateCounter = in.TemplateCounter
	}
	if in.TemplateOccurrenceAt != nil && !in.TemplateOccurrenceAt.IsZero() {
		t := in.TemplateOccurrenceAt.UTC()
		r.TemplateOccurrenceAt = &t
	}
	if in.RSSFeedID != nil {
		if id := strings.TrimSpace(*in.RSSFeedID); id != "" {
			r.RSSFeedID = &id
		}
	}
	return r
}

// EnsureTitle fills an empty title from the content, so a post is never stored
// with a placeholder derived downstream (e.g. the UI showing the first characters
// of the body). Automation paths call this; interactive paths require a title via
// Validate instead.
func (in *CreatePostInput) EnsureTitle() {
	if strings.TrimSpace(in.Title) == "" {
		in.Title = GenerateTitleFromContent(in.Content)
	}
}

// ExpandPostTemplateTitle renders dynamic variables in a recurring template title.
func ExpandPostTemplateTitle(title string, scheduledAt time.Time, counter int, mainEventAt *time.Time, mainCounter *int) string {
	counterVal := counter
	return strings.TrimSpace(ExpandDynamicVariables(title, scheduledAt, &counterVal, mainEventAt, mainCounter))
}

// EngagementHourBucket aggregates engagement score by UTC hour-of-day for posted content.
type EngagementHourBucket struct {
	HourUTC int   `json:"hour"`
	Score   int64 `json:"score"`
}

// EngagementHeatmapBucket aggregates engagement score by UTC weekday (0=Sunday) and hour-of-day.
type EngagementHeatmapBucket struct {
	WeekdayUTC int   `json:"weekday"`
	HourUTC    int   `json:"hour"`
	Score      int64 `json:"score"`
}

// HashtagPerformance aggregates engagement for one normalized hashtag across
// posted content. Uses counts distinct posts; Score is the smoothed ranking
// value total/(uses+k) that keeps single viral posts from dominating.
type HashtagPerformance struct {
	Tag             string  `json:"tag"`
	Display         string  `json:"display"`
	Uses            int64   `json:"uses"`
	TotalEngagement int64   `json:"total_engagement"`
	AvgEngagement   float64 `json:"avg_engagement"`
	Score           float64 `json:"score"`
}

// HashtagScoreSmoothing is k in score = total_engagement / (uses + k).
const HashtagScoreSmoothing = 3

// HashtagInsights summarizes hashtag usage across a team's posted content
// within a time window. Engagement averages compare posts that used at least
// one hashtag against posts without any.
type HashtagInsights struct {
	PostsTotal               int64   `json:"posts_total"`
	PostsWithTags            int64   `json:"posts_with_tags"`
	DistinctTags             int64   `json:"distinct_tags"`
	TotalTagUses             int64   `json:"total_tag_uses"`
	AvgTagsPerPost           float64 `json:"avg_tags_per_post"`
	AvgEngagementWithTags    float64 `json:"avg_engagement_with_tags"`
	AvgEngagementWithoutTags float64 `json:"avg_engagement_without_tags"`
}

// BuildHashtagInsights derives the per-post averages from raw aggregation sums.
func BuildHashtagInsights(postsTotal, postsWithTags, distinctTags, totalTagUses, engagementWithTags, engagementWithoutTags int64) HashtagInsights {
	insights := HashtagInsights{
		PostsTotal:    postsTotal,
		PostsWithTags: postsWithTags,
		DistinctTags:  distinctTags,
		TotalTagUses:  totalTagUses,
	}
	if postsTotal > 0 {
		insights.AvgTagsPerPost = float64(totalTagUses) / float64(postsTotal)
	}
	if postsWithTags > 0 {
		insights.AvgEngagementWithTags = float64(engagementWithTags) / float64(postsWithTags)
	}
	if without := postsTotal - postsWithTags; without > 0 {
		insights.AvgEngagementWithoutTags = float64(engagementWithoutTags) / float64(without)
	}
	return insights
}

// FinalizeScores derives AvgEngagement and the smoothed Score from the
// aggregated Uses/TotalEngagement values.
func (h *HashtagPerformance) FinalizeScores() {
	if h.Uses > 0 {
		h.AvgEngagement = float64(h.TotalEngagement) / float64(h.Uses)
	}
	h.Score = float64(h.TotalEngagement) / float64(h.Uses+HashtagScoreSmoothing)
}

type ScheduledPostTarget struct {
	PostID       string     `json:"post_id"`
	AccountID    string     `json:"account_id"`
	Status       PostStatus `json:"status"`
	LastError    string     `json:"last_error,omitempty"`
	PublishedURL string     `json:"published_url,omitempty"`
}

// PublishedTarget is the publication result of one post/account target.
type PublishedTarget struct {
	PublishedURL    string
	RemotePostID    string
	PublishMetadata map[string]string
}

// PostMetric stores aggregated engagement for one post, account, and metric name.
type PostMetric struct {
	PostID    string    `json:"post_id"`
	AccountID string    `json:"account_id"`
	Metric    string    `json:"metric"`
	Value     int64     `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PostVersion holds per-account content override for a scheduled post.
type PostVersion struct {
	PostID    string `json:"post_id"`
	AccountID string `json:"account_id"`
	Content   string `json:"content"`
}

// PostedTargetForMetricSync is a posted target row with the linked social account for metric polling.
type PostedTargetForMetricSync struct {
	PostID          string
	PublishedURL    string
	PublishMetadata map[string]string
	Account         SocialAccount
}

// AdminSyncStatus summarizes metrics sync scheduler state for the admin dashboard.
type AdminSyncStatus struct {
	PostMetricsSyncInterval     string `json:"post_metrics_sync_interval"`
	AccountMetricsSyncInterval  string `json:"account_metrics_sync_interval"`
	AccountHealthInterval       string `json:"account_health_interval"`
	PostedTargetsPendingSync    int    `json:"posted_targets_pending_sync"`
	PostedTargetsNeverSynced    int    `json:"posted_targets_never_synced"`
	PostedTargetsWithMetrics    int    `json:"posted_targets_with_metrics"`
	AccountsWithFollowerMetrics int    `json:"accounts_with_follower_metrics"`
}

// PostEngagementSummary ranks a posted scheduled post by summed metrics.
type PostEngagementSummary struct {
	PostID string `json:"post_id"`
	Title  string `json:"title"`
	Score  int64  `json:"score"`
}

// TeamAnalyticsSummary aggregates stored metrics for posted content in a team.
type TeamAnalyticsSummary struct {
	MetricsTotal map[string]int64        `json:"metrics_total"`
	TopPosts     []PostEngagementSummary `json:"top_posts"`
}

// TeamMetricDelta combines live post_metrics totals with day-over-day change from post_metrics_history.
type TeamMetricDelta struct {
	Metric         string   `json:"metric"`
	Total          int64    `json:"total"`
	DeltaVsPrevDay int64    `json:"delta_vs_prev_day"`
	DeltaPercent   *float64 `json:"delta_percent,omitempty"`
}

// TeamAnalyticsReport is returned by GET /v1/teams/{teamID}/analytics/summary.
type TeamAnalyticsReport struct {
	Metrics  []TeamMetricDelta       `json:"metrics"`
	TopPosts []PostEngagementSummary `json:"top_posts"`
}

// PostAnalyticsListRow is one posted row for GET /v1/teams/{teamID}/analytics/posts.
type PostAnalyticsListRow struct {
	PostID      string    `json:"post_id"`
	Title       string    `json:"title"`
	ScheduledAt time.Time `json:"scheduled_at"`
	Score       int64     `json:"score"`
}

type MediaItem struct {
	ID        string    `json:"id"`
	TeamID    string    `json:"team_id"`
	Sha256    string    `json:"sha256"`
	Filename  string    `json:"filename"`
	MimeType  string    `json:"mime_type"`
	SizeBytes int64     `json:"size_bytes"`
	Width     *int      `json:"width,omitempty"`
	Height    *int      `json:"height,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type MediaProviderMapping struct {
	MediaID   string     `json:"media_id"`
	AccountID string     `json:"account_id"`
	RemoteID  string     `json:"remote_id"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// MetricHistoryPoint is one day in GET /v1/teams/{teamID}/analytics/chart time series.
type MetricHistoryPoint struct {
	Date  string `json:"date"`
	Value int64  `json:"value"`
}

type AccountMetricHistoryPoint struct {
	Date      string `json:"date"`
	Followers int64  `json:"followers"`
	Following int64  `json:"following"`
	Posts     int64  `json:"posts"`
}

// WebSessionAPITokenName is the reserved api_tokens.name for browser session bearer tokens.
const WebSessionAPITokenName = "__web_session"

// APITokenExpired reports whether a token is past its expires_at (tokens without expiry never expire).
func APITokenExpired(expiresAt *time.Time, now time.Time) bool {
	if expiresAt == nil {
		return false
	}
	return !expiresAt.After(now)
}

type APIToken struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	Name        string     `json:"name"`
	Description string     `json:"description,omitempty"`
	TokenHash   string     `json:"-"`
	TeamID      *string    `json:"team_id,omitempty"`
	Scopes      []string   `json:"scopes,omitempty"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type AuthenticatedPrincipal struct {
	User           User       `json:"user"`
	Kind           string     `json:"kind"`
	Scopes         []string   `json:"scopes,omitempty"`
	TokenTeamID    *string    `json:"token_team_id,omitempty"`
	TokenExpiresAt *time.Time `json:"token_expires_at,omitempty"`
	// TokenID/TokenName identify the API key used for the request. Set only for
	// Kind=="api_token" (a tool/automation); nil for human browser sessions.
	TokenID   *string `json:"token_id,omitempty"`
	TokenName *string `json:"token_name,omitempty"`
}

type CreateAccountInput struct {
	Provider           string `json:"provider"`
	ProviderInstanceID string `json:"provider_instance_id"`
	InstanceURL        string `json:"instance_url"`
	Username           string `json:"username"`
	Identifier         string `json:"identifier"`
	RemoteAccountID    string `json:"remote_account_id"`
	AccessToken        string `json:"access_token"`
	RefreshToken       string `json:"refresh_token"`
	AppPassword        string `json:"app_password"`
}

type UpdateAccountInput struct {
	Name             *string `json:"name,omitempty"`
	MaxCharsOverride *int    `json:"max_chars_override,omitempty"`
	AccessToken      *string `json:"access_token,omitempty"`
	RefreshToken     *string `json:"refresh_token,omitempty"`
}

type ConnectedAccount struct {
	Provider             string
	AuthType             AccountAuthType
	ProviderInstanceID   string
	InstanceURL          string
	Username             string
	RemoteAccountID      string
	AvatarURL            string
	AccessToken          string
	RefreshToken         string
	AccessTokenExpiresAt *time.Time
}

type ProviderInstance struct {
	ID                     string    `json:"id"`
	Provider               string    `json:"provider"`
	Name                   string    `json:"name"`
	InstanceURL            string    `json:"instance_url"`
	ClientID               string    `json:"client_id"`
	ClientSecretCiphertext string    `json:"-"`
	HasClientSecret        bool      `json:"has_client_secret"`
	Scopes                 []string  `json:"scopes"`
	AuthorizationEndpoint  string    `json:"authorization_endpoint,omitempty"`
	TokenEndpoint          string    `json:"token_endpoint,omitempty"`
	CreatedByUserID        string    `json:"created_by_user_id"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

type CreateProviderInstanceInput struct {
	Provider              string   `json:"provider"`
	Name                  string   `json:"name"`
	InstanceURL           string   `json:"instance_url"`
	ClientID              string   `json:"client_id"`
	ClientSecret          string   `json:"client_secret"`
	Scopes                []string `json:"scopes"`
	AuthorizationEndpoint string   `json:"authorization_endpoint"`
	TokenEndpoint         string   `json:"token_endpoint"`
}

type PreparedProviderInstance struct {
	Provider              string
	Name                  string
	InstanceURL           string
	ClientID              string
	ClientSecret          string
	Scopes                []string
	AuthorizationEndpoint string
	TokenEndpoint         string
}

type CreateTeamInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateTeamInput struct {
	Name                  string                     `json:"name"`
	Description           string                     `json:"description"`
	SchedulingPreferences *TeamSchedulingPreferences `json:"scheduling_preferences,omitempty"`
	IsAIEnabled           *bool                      `json:"is_ai_enabled,omitempty"`
	// BrandColor is the team accent color as "#rrggbb"; empty string resets to the default accent.
	BrandColor *string `json:"brand_color,omitempty"`
}

// AdminMetrics aggregates global counts for the admin dashboard.
// AccountOAuthTokenExpiry carries token-expiry fields for background health checks.
type AccountOAuthTokenExpiry struct {
	ID                   string    `json:"id"`
	TeamID               string    `json:"team_id"`
	Provider             string    `json:"provider"`
	Username             string    `json:"username"`
	AccessTokenExpiresAt time.Time `json:"access_token_expires_at"`
}

type AdminMetrics struct {
	UsersCount             int   `json:"users_count"`
	TeamsCount             int   `json:"teams_count"`
	ProviderInstancesCount int   `json:"provider_instances_count"`
	PostsPending           int64 `json:"posts_pending"`
	PostsDraft             int64 `json:"posts_draft"`
	PostsProcessing        int64 `json:"posts_processing"`
	PostsPosted            int64 `json:"posts_posted"`
	PostsFailed            int64 `json:"posts_failed"`
	PostsCancelled         int64 `json:"posts_cancelled"`
}

// PublishFailureTarget is one account-level failure within a failed post.
type PublishFailureTarget struct {
	AccountID    string `json:"account_id"`
	AccountName  string `json:"account_name"`
	Provider     string `json:"provider"`
	Status       string `json:"status"`
	LastError    string `json:"last_error,omitempty"`
	PublishedURL string `json:"published_url,omitempty"`
}

// PublishFailure is a failed (and not yet acknowledged) scheduled post with its
// per-account results, surfaced to admins so they can inspect and resolve it.
type PublishFailure struct {
	PostID       string                 `json:"post_id"`
	TeamID       string                 `json:"team_id"`
	TeamName     string                 `json:"team_name"`
	Title        string                 `json:"title"`
	ScheduledAt  time.Time              `json:"scheduled_at"`
	AttemptCount int                    `json:"attempt_count"`
	LastError    string                 `json:"last_error,omitempty"`
	UpdatedAt    time.Time              `json:"updated_at"`
	Targets      []PublishFailureTarget `json:"targets"`
}

type AddTeamMemberInput struct {
	UserID string   `json:"user_id"`
	Role   TeamRole `json:"role"`
}

type UpdateUserInput struct {
	IsAdmin bool `json:"is_admin"`
}

type CreatePostInput struct {
	Title                 string              `json:"title"`
	Content               string              `json:"content"`
	ScheduledAt           time.Time           `json:"scheduled_at"`
	TargetAccounts        []string            `json:"target_accounts"`
	Visibility            string              `json:"visibility,omitempty"`
	MediaIDs              []string            `json:"media_ids,omitempty"`
	MediaExcludeByAccount map[string][]string `json:"media_exclude_by_account,omitempty"`
	Draft                 bool                `json:"draft,omitempty"`
	// PublishNow is a request hint (never persisted): schedule immediately at
	// the current time and clear draft, bypassing the past-time guard.
	PublishNow bool `json:"publish_now,omitempty"`
	// AccountContentOverride allows per-account overrides for text validation and storage.
	AccountContentOverride map[string]string `json:"account_content_override,omitempty"`
	// UseVersions allows per-account content overrides to bypass global character limit validation.
	UseVersions bool `json:"use_versions,omitempty"`
	// Internal-only (workers): optional author override and template lineage for dynamic variables.
	AuthorUserID         *string    `json:"-"`
	PostTemplateID       *string    `json:"-"`
	TemplateCounter      *int       `json:"-"`
	TemplateOccurrenceAt *time.Time `json:"-"`
	TemplatePostRole     string     `json:"-"`
	Source               PostSource `json:"-"`
	RSSFeedID            *string    `json:"-"`
	RSSItemKey           string     `json:"-"`
	AIJobID              *string    `json:"-"`
	AIFallbackReason     *string    `json:"-"`
}

func (in CreatePostInput) EffectiveContent(accountID string) string {
	if over, ok := in.AccountContentOverride[accountID]; ok && strings.TrimSpace(over) != "" {
		return over
	}
	return in.Content
}

// Normalize canonicalises a post input in one place so every create/update path
// (REST, MCP, automation) produces identically-shaped data: trimmed title and
// content, a supported visibility, deduplicated media, exclusions scoped to the
// attached media, per-account overrides limited to the targeted accounts, and
// the derived UseVersions flag.
//
// Note: dropping override keys that do not match a target is a normalization,
// not a validation — callers that want to reject a misdirected override (so it
// is never silently lost) must check the raw input before calling Normalize.
func (in *CreatePostInput) Normalize() {
	in.Title = strings.TrimSpace(in.Title)
	in.Content = strings.TrimSpace(in.Content)
	in.Visibility = NormalizePostVisibility(in.Visibility)
	in.MediaIDs = NormalizeMediaIDs(in.MediaIDs)
	in.MediaExcludeByAccount = NormalizeMediaExcludeByAccount(in.MediaExcludeByAccount, in.MediaIDs)
	in.AccountContentOverride = NormalizeAccountContentOverride(in.AccountContentOverride, in.TargetAccounts)
	in.UseVersions = len(in.AccountContentOverride) > 0
}

// Validate is the single source of truth for post-shape invariants, shared by
// every interactive create/update path (REST and MCP). A title is always
// required so a post is never stored with a placeholder derived from its body;
// automation paths that legitimately have no human title generate one before
// persisting and bypass this check (see ResolveAutomationPostTitle). Drafts may
// still omit content and targets — they are filled in before scheduling.
func (in CreatePostInput) Validate() error {
	if strings.TrimSpace(in.Title) == "" {
		return errors.New("title is required")
	}
	if in.Draft {
		return nil
	}
	if strings.TrimSpace(in.Content) == "" {
		return errors.New("content is required")
	}
	if len(in.TargetAccounts) == 0 {
		return errors.New("target_accounts is required")
	}
	return nil
}

func (m StyleMetadata) HasLegacyFields() bool {
	return strings.TrimSpace(m.Tonality) != "" ||
		len(m.FormattingRules) > 0 ||
		len(m.BannedWords) > 0 ||
		m.MaxHashtags > 0 ||
		strings.TrimSpace(m.PreferredLanguage) != ""
}

func (m StyleMetadata) HasBrandDimensions() bool {
	if m.Identity != nil {
		if strings.TrimSpace(m.Identity.Archetype) != "" ||
			strings.TrimSpace(m.Identity.Persona) != "" ||
			strings.TrimSpace(m.Identity.Industry) != "" ||
			strings.TrimSpace(m.Identity.MainValue) != "" ||
			strings.TrimSpace(m.Identity.TargetAudience) != "" {
			return true
		}
	}
	if m.LanguageDNA != nil {
		if strings.TrimSpace(m.LanguageDNA.SentenceStyle) != "" ||
			len(m.LanguageDNA.PreferredWords) > 0 ||
			len(m.LanguageDNA.SignaturePhrases) > 0 ||
			strings.TrimSpace(m.LanguageDNA.HumorStyle) != "" {
			return true
		}
	}
	if m.ReachStrategy != nil {
		if strings.TrimSpace(m.ReachStrategy.HookStyle) != "" ||
			strings.TrimSpace(m.ReachStrategy.CTAFocus) != "" {
			return true
		}
	}
	return false
}

func (in TeamProfile) Validate() error {
	if strings.TrimSpace(in.TeamID) == "" {
		return errors.New("team_id is required")
	}
	if !in.StyleMetadata.HasLegacyFields() && !in.StyleMetadata.HasBrandDimensions() {
		return errors.New("style_metadata is required")
	}
	return nil
}

func (in KnowledgeSource) Validate() error {
	if strings.TrimSpace(in.TeamID) == "" {
		return errors.New("team_id is required")
	}
	if strings.TrimSpace(in.Name) == "" {
		return errors.New("name is required")
	}
	switch in.Type {
	case KnowledgeSourceText, KnowledgeSourceURL, KnowledgeSourceFile:
	default:
		return errors.New("invalid knowledge source type")
	}
	if strings.TrimSpace(in.Content) == "" && in.Type != KnowledgeSourceURL {
		return errors.New("content is required")
	}
	if in.Type == KnowledgeSourceURL && strings.TrimSpace(in.SourceURL) == "" {
		return errors.New("source_url is required for url knowledge sources")
	}
	return nil
}

func (in CampaignFormat) Validate() error {
	if strings.TrimSpace(in.TeamID) == "" {
		return errors.New("team_id is required")
	}
	if strings.TrimSpace(in.Name) == "" {
		return errors.New("name is required")
	}
	if len(in.Structure) == 0 {
		return errors.New("structure is required")
	}
	return nil
}

func (in StyleExample) Validate() error {
	if strings.TrimSpace(in.TeamID) == "" {
		return errors.New("team_id is required")
	}
	if strings.TrimSpace(in.Platform) == "" {
		return errors.New("platform is required")
	}
	if strings.TrimSpace(in.Content) == "" {
		return errors.New("content is required")
	}
	return nil
}

// ResolvePostStatusOnUpdate returns the post row status after an update from CreatePostInput.
func ResolvePostStatusOnUpdate(was PostStatus, source PostSource, in CreatePostInput) PostStatus {
	if source == PostSourceImported {
		return PostStatusPosted
	}
	// If the post was already posted, processing or cancelled, do not change status back to pending/draft.
	if was == PostStatusPosted || was == PostStatusProcessing || was == PostStatusCancelled {
		return was
	}

	// Safety check: if the scheduled date is in the future,
	// and it's not explicitly a draft, ensure it's pending (or stays as it was if valid).
	// This prevents accidentally marking future posts as "posted" via API.
	if !in.Draft && in.ScheduledAt.After(time.Now()) {
		return PostStatusPending
	}

	if in.Draft {
		return PostStatusDraft
	}
	if was == PostStatusDraft {
		return PostStatusPending
	}
	return was
}

// LogEntry is a persisted log record captured from the structured logger.
type LogEntry struct {
	ID         string            `json:"id"`
	Level      string            `json:"level"`
	Message    string            `json:"message"`
	Attributes map[string]string `json:"attributes"`
	SourceFile string            `json:"source_file,omitempty"`
	SourceLine int               `json:"source_line,omitempty"`
	// Component is derived from SourceFile (ai, mcp, automation, …) so the admin
	// log view can group/filter by the area of the codebase that emitted it.
	Component  string     `json:"component,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
}

// LogFilter specifies pagination and filtering for listing log entries.
type LogFilter struct {
	Level     string
	Search    string
	Component string // one of LogComponents(); empty = all
	Archived  *bool  // nil = all, true = archived, false = unarchived
	Before    *time.Time
	After     *time.Time
	Limit     int
	Offset    int
}

// Audit actor kinds distinguish browser users, API-token callers and background systems.
const (
	AuditActorHuman  = "oidc"
	AuditActorToken  = "api_token"
	AuditActorSystem = "system"
)

// AuditEvent is a team-scoped record of a user/tool action, so a team can trace
// who (member or API key) caused a change. Actor name/email are denormalized
// snapshots so entries remain readable after a user is removed.
type AuditEvent struct {
	ID          string            `json:"id"`
	TeamID      string            `json:"team_id"`
	ActorUserID string            `json:"actor_user_id"`
	ActorName   string            `json:"actor_name"`
	ActorEmail  string            `json:"actor_email"`
	ActorKind   string            `json:"actor_kind"` // AuditActorHuman | AuditActorToken | AuditActorSystem
	TokenID     *string           `json:"token_id,omitempty"`
	TokenName   *string           `json:"token_name,omitempty"`
	Action      string            `json:"action"`      // e.g. "post.create"
	TargetType  string            `json:"target_type"` // e.g. "post"
	TargetID    *string           `json:"target_id,omitempty"`
	Summary     string            `json:"summary,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
}

// AuditFilter specifies pagination and filtering for listing audit events.
type AuditFilter struct {
	TeamID      string
	ActorUserID string
	Action      string
	Before      *time.Time
	After       *time.Time
	Limit       int
	Offset      int
}
