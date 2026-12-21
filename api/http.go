package api

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"git.f4mily.net/goloom/internal/ai"
	"git.f4mily.net/goloom/internal/aijobs"
	"git.f4mily.net/goloom/internal/auth"
	"git.f4mily.net/goloom/internal/config"
	"git.f4mily.net/goloom/internal/domain"
	"git.f4mily.net/goloom/internal/i18n"
	"git.f4mily.net/goloom/internal/postservice"
	"git.f4mily.net/goloom/internal/postvalidate"
	"git.f4mily.net/goloom/internal/provider"
	"git.f4mily.net/goloom/internal/push"
	"git.f4mily.net/goloom/internal/rss"
	"git.f4mily.net/goloom/internal/security"
	"git.f4mily.net/goloom/internal/sse"
	"git.f4mily.net/goloom/internal/store"
	"git.f4mily.net/goloom/internal/version"
)

type API struct {
	log             *slog.Logger
	store           store.Store
	auth            *auth.Service
	providers       *provider.Registry
	posts           *postservice.Service
	config          config.Config
	metricsSync     metricsSyncRunner
	i18n            *i18n.Catalog
	jobManager      *aijobs.Manager
	hub             *sse.Hub
	push            *push.Sender
	release         releaseStatusProvider
	aiService       *ai.Service
	rssPreviewFetch func(context.Context, string) ([]rss.Item, error)
	threads         *threadCache
}

// releaseStatusProvider supplies the cached update-check state for GET /v1/version.
// It is optional: when nil (update check disabled) the endpoint reports the
// running version with no upstream comparison.
type releaseStatusProvider interface {
	Status() version.ReleaseStatus
}

// SetReleaseChecker wires the update-check source. Kept as a setter so the
// widely-called New signature stays stable.
func (a *API) SetReleaseChecker(r releaseStatusProvider) {
	a.release = r
}

type validationResponse struct {
	MaxChars      int               `json:"max_chars"`
	ContentLength int               `json:"content_length"`
	Valid         bool              `json:"valid"`
	Destinations  []destinationInfo `json:"destinations"`
}

type destinationInfo struct {
	AccountID string `json:"account_id"`
	Provider  string `json:"provider"`
	MaxChars  int    `json:"max_chars"`
	Length    int    `json:"length"`
	Valid     bool   `json:"valid"`
	// RequiresMedia is true when this provider rejects text-only posts (e.g. Pixelfed).
	RequiresMedia bool   `json:"requires_media,omitempty"`
	MediaError    string `json:"media_error,omitempty"`
	// MissingMedia is true when RequiresMedia holds but the destination has no attachment.
	MissingMedia bool `json:"missing_media,omitempty"`
}

// SetAIService replaces the AI service used for chat LLM clients. App wiring
// passes the same service as the job manager so every call shares one observer.
func (a *API) SetAIService(svc *ai.Service) {
	if svc != nil {
		a.aiService = svc
	}
}

func New(logger *slog.Logger, store store.Store, authService *auth.Service, providers *provider.Registry, cfg config.Config, metricsSync metricsSyncRunner, catalog *i18n.Catalog, jobManager *aijobs.Manager, hub *sse.Hub) *API {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	if jobManager == nil {
		jobManager = aijobs.NewManager(store, nil)
		jobManager.SetLogger(logger)
	}
	if hub == nil {
		hub = sse.NewHub()
	}

	api := &API{
		log:         logger,
		store:       store,
		auth:        authService,
		providers:   providers,
		posts:       postservice.New(store, providers),
		config:      cfg,
		metricsSync: metricsSync,
		i18n:        catalog,
		jobManager:  jobManager,
		hub:         hub,
		aiService:   ai.NewService(cfg.AIAllowedPrivateHosts...),
		threads:     newThreadCache(),
		push: push.New(store, push.Config{
			Subject:    cfg.VAPIDSubject,
			PublicKey:  cfg.VAPIDPublicKey,
			PrivateKey: cfg.VAPIDPrivateKey,
			Logger:     logger,
		}),
	}
	// AI jobs execute in-process; the API applies their completion side effects.
	jobManager.SetCompleter(api)
	return api
}

func (a *API) Handler(limiter *security.Limiter, allowedOrigins []string) http.Handler {
	mux := http.NewServeMux()
	if a.providers != nil && a.providers.InstagramMedia != nil {
		mux.Handle("GET /v1/instagram/photo", a.providers.InstagramMedia)
	}
	mux.HandleFunc("GET /healthz", a.handleHealth)
	mux.HandleFunc("GET /v1/version", a.handleVersion)
	mux.HandleFunc("GET /v1/discovery", a.handleDiscovery)
	mux.HandleFunc("GET /v1/providers", a.handleProviders)
	mux.HandleFunc("GET /v1/auth/status", a.handleAuthStatus)
	mux.HandleFunc("POST /v1/auth/oidc/start", a.handleStartOIDCLogin)
	mux.HandleFunc("GET /v1/oauth/oidc/callback", a.handleOIDCLoginCallback)
	mux.HandleFunc("POST /v1/auth/session/token", a.handleCreateSessionFromToken)
	mux.Handle("POST /v1/auth/logout", a.requireAuth(http.HandlerFunc(a.handleLogout)))
	mux.HandleFunc("GET /v1/oauth/mastodon/callback", a.handleMastodonOAuthCallback)
	mux.HandleFunc("GET /v1/oauth/instagram/callback", a.handleInstagramOAuthCallback)

	mux.Handle("GET /v1/me", a.requireAuth(http.HandlerFunc(a.handleMe)))
	mux.Handle("PUT /v1/me/tour", a.requireAuth(http.HandlerFunc(a.handleSetTourDone)))
	mux.Handle("GET /v1/me/api-tokens", a.requireAuth(http.HandlerFunc(a.handleListMyAPITokens)))
	mux.Handle("POST /v1/me/api-tokens", a.requireAuth(a.auditedHandler(a.handleCreateMyAPIToken)))
	mux.Handle("DELETE /v1/me/api-tokens/{tokenID}", a.requireAuth(a.auditedHandler(a.handleRevokeMyAPIToken)))
	mux.Handle("GET /v1/me/push/vapid-key", a.requireAuth(http.HandlerFunc(a.handleGetMyVAPIDPublicKey)))
	mux.Handle("GET /v1/me/push-subscriptions", a.requireAuth(http.HandlerFunc(a.handleListMyPushSubscriptions)))
	mux.Handle("POST /v1/me/push-subscriptions", a.requireAuth(http.HandlerFunc(a.handleCreateMyPushSubscription)))
	mux.Handle("PATCH /v1/me/push-subscriptions/{subID}", a.requireAuth(http.HandlerFunc(a.handleUpdateMyPushSubscription)))
	mux.Handle("DELETE /v1/me/push-subscriptions/{subID}", a.requireAuth(http.HandlerFunc(a.handleDeleteMyPushSubscription)))
	mux.Handle("POST /v1/me/push-subscriptions/{subID}/test", a.requireAuth(http.HandlerFunc(a.handleSendMyPushTest)))
	mux.Handle("GET /v1/me/team-notification-prefs", a.requireAuth(http.HandlerFunc(a.handleListMyTeamNotificationPrefs)))
	mux.Handle("PATCH /v1/me/team-notification-prefs/{teamID}", a.requireAuth(http.HandlerFunc(a.handleSetMyTeamNotificationPref)))
	mux.Handle("GET /v1/me/review-counts", a.requireAuth(http.HandlerFunc(a.handleMyReviewCounts)))
	mux.Handle("GET /v1/users", a.requireAuth(http.HandlerFunc(a.handleListUsers)))
	mux.Handle("GET /v1/teams", a.requireAuth(http.HandlerFunc(a.handleListTeams)))
	mux.Handle("POST /v1/teams", a.requireAuth(a.auditedHandler(a.handleCreateTeam)))
	mux.Handle("PATCH /v1/teams/{teamID}", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleOwner)(a.auditedHandler(a.handleUpdateTeam))))
	mux.Handle("GET /v1/admin/users", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleListUsers))))
	mux.Handle("PATCH /v1/admin/users/{userID}", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleUpdateUser))))
	mux.Handle("GET /v1/admin/runtime-config", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleRuntimeConfig))))
	mux.Handle("GET /v1/admin/metrics", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleAdminMetrics))))
	mux.Handle("GET /v1/admin/publish-failures", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleAdminListPublishFailures))))
	mux.Handle("POST /v1/admin/publish-failures/{postID}/acknowledge", a.requireAuth(a.auth.RequireAdmin(a.auditedHandler(a.handleAdminAcknowledgePublishFailure))))
	mux.Handle("POST /v1/admin/publish-failures/{postID}/retry", a.requireAuth(a.auth.RequireAdmin(a.auditedHandler(a.handleAdminRetryPublishFailure))))
	mux.Handle("GET /v1/admin/sync-status", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleAdminSyncStatus))))
	mux.Handle("POST /v1/admin/sync-metrics", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleAdminSyncMetrics))))
	mux.Handle("POST /v1/admin/sync-external-posts", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleAdminSyncExternalPosts))))
	mux.Handle("POST /v1/admin/sync-rss-feeds", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleAdminSyncRSSFeeds))))
	mux.Handle("POST /v1/admin/e2e/automation-draft", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleAdminSeedAutomationDraft))))
	mux.Handle("POST /v1/admin/e2e/account", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleAdminSeedE2EAccount))))
	mux.Handle("POST /v1/admin/e2e/demo-seed", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleAdminSeedDemoData))))
	mux.Handle("POST /v1/admin/repair-future-posted", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleAdminRepairFuturePosted))))
	mux.Handle("GET /v1/admin/logs", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleListLogEntries))))
	mux.Handle("POST /v1/admin/logs/{id}/archive", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleArchiveLogEntry))))
	mux.Handle("POST /v1/admin/logs/{id}/unarchive", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleUnarchiveLogEntry))))
	mux.Handle("DELETE /v1/admin/logs/{id}", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleDeleteLogEntry))))
	mux.Handle("POST /v1/admin/logs/prune", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handlePruneLogEntries))))
	mux.Handle("GET /v1/provider-instances", a.requireAuth(http.HandlerFunc(a.handleListProviderInstances)))
	mux.Handle("GET /v1/provider-instances/{instanceID}", a.requireAuth(http.HandlerFunc(a.handleGetProviderInstance)))
	mux.Handle("GET /v1/admin/provider-instances", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleListProviderInstances))))
	mux.Handle("POST /v1/admin/provider-instances", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleCreateProviderInstance))))
	mux.Handle("PUT /v1/admin/provider-instances/{instanceID}", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleUpdateProviderInstance))))
	mux.Handle("DELETE /v1/admin/provider-instances/{instanceID}", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleDeleteProviderInstance))))
	mux.Handle("GET /v1/admin/provider-instances/{instanceID}/health", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleProviderInstanceHealth))))
	mux.Handle("GET /v1/teams/{teamID}/members", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleListTeamMembers))))
	mux.Handle("POST /v1/teams/{teamID}/members", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleOwner)(a.auditedHandler(a.handleAddTeamMember))))
	mux.Handle("DELETE /v1/teams/{teamID}/members/{userID}", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleOwner)(a.auditedHandler(a.handleRemoveTeamMember))))
	mux.Handle("GET /v1/teams/{teamID}/audit-log", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleListTeamAuditLog)))))
	mux.Handle("POST /v1/teams/{teamID}/invitations", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleOwner)(a.auditedHandler(a.handleCreateTeamInvitation))))
	mux.Handle("GET /v1/teams/{teamID}/invitations", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleOwner)(http.HandlerFunc(a.handleListTeamInvitations))))
	mux.Handle("DELETE /v1/teams/{teamID}/invitations/{invitationID}", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleOwner)(a.auditedHandler(a.handleDeleteTeamInvitation))))
	mux.Handle("POST /v1/invitations/accept", a.requireAuth(a.auditedHandler(a.handleAcceptTeamInvitation)))
	mux.Handle("GET /v1/teams/{teamID}/accounts", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleListAccounts)))))
	mux.Handle("POST /v1/teams/{teamID}/accounts/oauth/mastodon/start", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleStartMastodonOAuth))))
	mux.Handle("POST /v1/teams/{teamID}/accounts/oauth/instagram/start", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleStartInstagramOAuth))))
	mux.Handle("POST /v1/teams/{teamID}/accounts", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleCreateAccount))))
	mux.Handle("GET /v1/teams/{teamID}/media", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleTeamMediaList)))))
	mux.Handle("POST /v1/teams/{teamID}/media", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleTeamMediaUploadToLibrary))))
	mux.Handle("PATCH /v1/teams/{teamID}/media/{mediaID}", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleTeamMediaRename))))
	mux.Handle("DELETE /v1/teams/{teamID}/media/{mediaID}", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleTeamMediaDelete))))
	mux.Handle("GET /v1/teams/{teamID}/media/{mediaID}/preview", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleTeamMediaPreview))))
	mux.Handle("POST /v1/teams/{teamID}/accounts/{accountID}/migrate", a.requireAuth(a.auditedHandler(a.handleMigrateAccount)))
	mux.Handle("PATCH /v1/teams/{teamID}/accounts/{accountID}", a.requireAuth(a.auditedHandler(a.handleUpdateAccount)))
	mux.Handle("DELETE /v1/teams/{teamID}/accounts/{accountID}", a.requireAuth(http.HandlerFunc(a.handleDeleteAccount)))
	mux.Handle("GET /v1/teams/{teamID}/posts", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleListPosts)))))
	mux.Handle("GET /v1/teams/{teamID}/review-queue", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleListReviewQueue)))))
	mux.Handle("POST /v1/teams/{teamID}/posts", a.requireAuth(a.auditedHandler(a.handleCreatePost)))
	mux.Handle("POST /v1/teams/{teamID}/posts/validate", a.requireAuth(http.HandlerFunc(a.handleValidatePost)))
	mux.Handle("GET /v1/teams/{teamID}/posts/{postID}", a.requireAuth(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleGetPost))))
	mux.Handle("PATCH /v1/teams/{teamID}/posts/{postID}", a.requireAuth(a.auditedHandler(a.handleUpdatePost)))
	mux.Handle("DELETE /v1/teams/{teamID}/posts/{postID}", a.requireAuth(a.auditedHandler(a.handleDeletePost)))
	mux.Handle("POST /v1/teams/{teamID}/posts/{postID}/cancel", a.requireAuth(a.auditedHandler(a.handleCancelPost)))
	mux.Handle("GET /v1/teams/{teamID}/analytics/summary", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleTeamAnalyticsSummary)))))
	mux.Handle("GET /v1/teams/{teamID}/analytics/posts", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleTeamAnalyticsPosts)))))
	mux.Handle("GET /v1/teams/{teamID}/analytics/chart", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleTeamAnalyticsChart)))))
	mux.Handle("GET /v1/teams/{teamID}/analytics/account/{accountID}/growth", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleTeamAccountGrowth)))))
	mux.Handle("GET /v1/teams/{teamID}/analytics", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleTeamAnalytics)))))
	mux.Handle("GET /v1/teams/{teamID}/posts/{postID}/analytics", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handlePostAnalytics)))))
	mux.Handle("GET /v1/teams/{teamID}/posts/{postID}/targets/{accountID}/thread", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handlePostThread)))))
	mux.Handle("GET /v1/teams/{teamID}/posts/{postID}/versions", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleListPostVersions))))
	mux.Handle("GET /v1/teams/{teamID}/versions", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleListAllTeamPostVersions))))
	mux.Handle("PATCH /v1/teams/{teamID}/posts/{postID}/versions", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handlePatchPostVersions))))
	mux.Handle("GET /v1/teams/{teamID}/analytics/engagement-hours", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleTeamEngagementHourHistogram)))))
	mux.Handle("GET /v1/teams/{teamID}/analytics/engagement-heatmap", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleTeamEngagementHeatmap)))))
	mux.Handle("GET /v1/teams/{teamID}/analytics/hashtags", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(auth.RequireTokenScope(auth.ScopeRead)(http.HandlerFunc(a.handleTeamHashtagAnalytics)))))
	mux.Handle("GET /v1/teams/{teamID}/external-post-monitor", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleGetExternalPostMonitor))))
	mux.Handle("PUT /v1/teams/{teamID}/external-post-monitor", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleOwner)(a.auditedHandler(a.handleUpsertExternalPostMonitor))))
	mux.Handle("POST /v1/teams/{teamID}/import-old-posts", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleImportOldPosts))))
	mux.Handle("GET /v1/teams/{teamID}/post-templates", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleListPostTemplates))))
	mux.Handle("GET /v1/teams/{teamID}/post-templates/{templateID}/linked-posts", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleListPostTemplateLinkedPosts))))
	mux.Handle("POST /v1/teams/{teamID}/post-templates", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleCreatePostTemplate))))
	mux.Handle("PATCH /v1/teams/{teamID}/post-templates/{templateID}", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleUpdatePostTemplate))))
	mux.Handle("DELETE /v1/teams/{teamID}/post-templates/{templateID}", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleDeletePostTemplate))))
	mux.Handle("POST /v1/teams/{teamID}/post-templates/{templateID}/skip", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleSkipPostTemplateOccurrence))))
	mux.Handle("POST /v1/teams/{teamID}/post-templates/{templateID}/regenerate", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleRegeneratePostTemplate))))
	mux.Handle("POST /v1/teams/{teamID}/post-templates/{templateID}/ai-preview", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleRecurringAIPreview)))))
	mux.Handle("PUT /v1/teams/{teamID}/profile", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleUpsertTeamProfile)))))
	mux.Handle("GET /v1/teams/{teamID}/profile", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleGetTeamProfile)))))
	mux.Handle("DELETE /v1/teams/{teamID}/profile", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleDeleteTeamProfile)))))
	mux.Handle("POST /v1/teams/{teamID}/campaign-formats", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleCreateCampaignFormat)))))
	mux.Handle("GET /v1/teams/{teamID}/campaign-formats", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleListCampaignFormats)))))
	mux.Handle("GET /v1/teams/{teamID}/campaign-formats/{formatID}", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleGetCampaignFormat)))))
	mux.Handle("PATCH /v1/teams/{teamID}/campaign-formats/{formatID}", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleUpdateCampaignFormat)))))
	mux.Handle("DELETE /v1/teams/{teamID}/campaign-formats/{formatID}", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleDeleteCampaignFormat)))))
	mux.Handle("POST /v1/teams/{teamID}/style-examples", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleCreateStyleExample)))))
	mux.Handle("GET /v1/teams/{teamID}/style-examples", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleListStyleExamples)))))
	mux.Handle("DELETE /v1/teams/{teamID}/style-examples/{exampleID}", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleDeleteStyleExample)))))
	mux.Handle("POST /v1/teams/{teamID}/knowledge-sources", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleCreateKnowledgeSource)))))
	mux.Handle("GET /v1/teams/{teamID}/knowledge-sources", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleListKnowledgeSources)))))
	mux.Handle("PATCH /v1/teams/{teamID}/knowledge-sources/{sourceID}", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleUpdateKnowledgeSource)))))
	mux.Handle("DELETE /v1/teams/{teamID}/knowledge-sources/{sourceID}", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleDeleteKnowledgeSource)))))
	mux.Handle("POST /v1/teams/{teamID}/ai/prompt-preview", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleAIPromptPreview)))))
	mux.Handle("GET /v1/teams/{teamID}/proactive-settings", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleGetProactiveSettings)))))
	mux.Handle("PUT /v1/teams/{teamID}/proactive-settings", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleUpsertProactiveSettings)))))
	mux.Handle("POST /v1/teams/{teamID}/rss-feeds", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleCreateRSSFeed))))
	mux.Handle("GET /v1/teams/{teamID}/rss-feeds", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleListRSSFeeds))))
	mux.Handle("GET /v1/teams/{teamID}/rss-feeds/{feedID}/preview-items", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleListRSSPreviewItems)))))
	mux.Handle("POST /v1/teams/{teamID}/rss-feeds/{feedID}/ai-preview", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleRSSAIPreview)))))
	mux.Handle("PATCH /v1/teams/{teamID}/rss-feeds/{feedID}", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleUpdateRSSFeed))))
	mux.Handle("DELETE /v1/teams/{teamID}/rss-feeds/{feedID}", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleDeleteRSSFeed))))
	mux.Handle("GET /v1/teams/{teamID}/ai-service-config", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleGetAIServiceConfig))))
	mux.Handle("PUT /v1/teams/{teamID}/ai-service-config", a.requireAuth(a.auth.RequireTeamRole("teamID", domain.RoleOwner)(http.HandlerFunc(a.handleUpsertAIServiceConfig))))
	mux.Handle("GET /v1/teams/{teamID}/ai-context", a.requireAuth(a.auth.RequireAIEnabled("teamID")(auth.RequireTokenScope(auth.ScopeRead)(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleGetAIContext))))))
	mux.Handle("POST /v1/teams/{teamID}/posts/draft", a.requireAuth(a.auth.RequireAIEnabled("teamID")(auth.RequireTokenScope(auth.ScopeWriteDraft)(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleCreateAIDraft))))))
	mux.Handle("POST /v1/teams/{teamID}/ai-trigger", a.requireAuth(a.auth.RequireAIEnabled("teamID")(auth.RequireTokenScope(auth.ScopeWriteDraft)(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleAITrigger))))))
	mux.Handle("POST /v1/teams/{teamID}/ai/chat", a.requireAuth(a.auth.RequireAIEnabled("teamID")(auth.RequireTokenScope(auth.ScopeRead)(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleAIChat))))))
	mux.Handle("POST /v1/teams/{teamID}/ai/confirm-action", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleAIConfirmAction)))))
	mux.Handle("GET /v1/teams/{teamID}/ai-jobs", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleListAIJobs)))))
	mux.Handle("GET /v1/teams/{teamID}/ai-jobs/{jobID}", a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleGetAIJob)))))
	mux.Handle("POST /v1/teams/{teamID}/ai-jobs/{jobID}/cancel", a.requireAuth(a.auth.RequireAIEnabled("teamID")(auth.RequireTokenScope(auth.ScopeWriteDraft)(a.auth.RequireTeamRole("teamID", domain.RoleEditor, domain.RoleOwner)(a.auditedHandler(a.handleCancelAIJob))))))
	mux.Handle("GET /v1/teams/{teamID}/ai-jobs/stream", a.auth.AcceptQueryToken("token")(a.requireAuth(a.auth.RequireAIEnabled("teamID")(a.auth.RequireTeamRole("teamID", domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)(http.HandlerFunc(a.handleAIJobStream))))))
	mux.Handle("GET /v1/admin/ai-enabled-teams", a.requireAuth(a.auth.RequireAdmin(http.HandlerFunc(a.handleAdminListAIEnabledTeams))))

	chain := security.CORSMiddleware(allowedOrigins)(limiter.Middleware(mux))
	if a.log != nil {
		chain = httpDebugRequestLogger(a.log, chain)
	}
	return chain
}

// httpDebugRequestLogger logs each request at Debug when enabled (skip noisy health checks).
func httpDebugRequestLogger(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		if !log.Enabled(r.Context(), slog.LevelDebug) {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Debug("http request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
			"remote_addr", r.RemoteAddr,
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (a *API) handleHealth(w http.ResponseWriter, _ *http.Request) {
	auth.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": version.String()})
}

// handleVersion reports the running version plus, when the update check is
// enabled, the newest upstream release and whether an upgrade is available.
func (a *API) handleVersion(w http.ResponseWriter, _ *http.Request) {
	status := version.ReleaseStatus{Current: version.String()}
	if a.release != nil {
		status = a.release.Status()
	}
	auth.WriteJSON(w, http.StatusOK, status)
}

func (a *API) handleProviders(w http.ResponseWriter, _ *http.Request) {
	auth.WriteJSON(w, http.StatusOK, map[string]any{"providers": sliceOrEmpty(a.providers.Supported())})
}

func (a *API) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	users, err := a.store.ListUsers(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	hasAdminUsers := false
	for _, user := range users {
		if user.IsAdmin {
			hasAdminUsers = true
			break
		}
	}

	initialSetup := len(users) == 0
	bootstrapRecovery := a.config.BootstrapEnabled && strings.TrimSpace(a.config.BootstrapAdminToken) != ""

	auth.WriteJSON(w, http.StatusOK, map[string]any{
		"bootstrap_enabled":          bootstrapRecovery,
		"bootstrap_recovery_enabled": bootstrapRecovery,
		"initial_setup_required":     initialSetup,
		"oidc_enabled":               a.config.OIDCIssuerURL != "" && a.config.OIDCClientID != "",
		"oidc_oauth_enabled":         a.auth.OIDCOAuthReady(),
		"has_users":                  len(users) > 0,
		"has_admin_users":            hasAdminUsers,
		"app_env":                    a.config.AppEnv,
	})
}

func (a *API) handleMe(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	auth.WriteJSON(w, http.StatusOK, principal)
}

// handleSetTourDone persists the guided-tour flag on the authenticated user so
// it follows the account across browsers and devices.
func (a *API) handleSetTourDone(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	var input struct {
		Done bool `json:"done"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	user, err := a.store.SetUserTourDone(r.Context(), principal.User.ID, input.Done)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	auth.WriteJSON(w, http.StatusOK, user)
}

func (a *API) handleListTeams(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	teams, err := a.store.ListTeamsForUser(r.Context(), principal.User.ID, principal.User.IsAdmin)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"items": sliceOrEmpty(teams)})
}

func (a *API) handleCreateTeam(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	var input domain.CreateTeamInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	if input.Name == "" {
		a.writeError(w, r, "name_required", http.StatusBadRequest)
		return
	}

	team, err := a.store.CreateTeam(r.Context(), principal.User.ID, input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.recordAudit(r, team.ID, "team.create", "team", &team.ID, "Created team")
	auth.WriteJSON(w, http.StatusCreated, team)
}

func (a *API) handleUpdateTeam(w http.ResponseWriter, r *http.Request) {
	team, err := a.store.GetTeamByID(r.Context(), r.PathValue("teamID"))
	if err != nil {
		a.writeError(w, r, "team_not_found", http.StatusNotFound)
		return
	}
	var input domain.UpdateTeamInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}
	if input.BrandColor != nil && !isValidBrandColor(*input.BrandColor) {
		a.writeError(w, r, "invalid_brand_color", http.StatusBadRequest)
		return
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	if input.Name == "" {
		input.Name = team.Name
	}
	if input.Description == "" {
		input.Description = team.Description
	}
	if input.Name == "" {
		a.writeError(w, r, "name_required", http.StatusBadRequest)
		return
	}

	updated, err := a.store.UpdateTeam(r.Context(), team.ID, input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if auditChanged(team, updated) {
		a.recordAudit(r, team.ID, "team.update", "team", &team.ID, "Updated team settings")
	}
	auth.WriteJSON(w, http.StatusOK, updated)
}

// isValidBrandColor accepts "#rrggbb" or empty (reset to default accent).
func isValidBrandColor(value string) bool {
	if value == "" {
		return true
	}
	if len(value) != 7 || value[0] != '#' {
		return false
	}
	for _, c := range value[1:] {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

func (a *API) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := a.store.ListUsers(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"items": sliceOrEmpty(users)})
}

func (a *API) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	var input domain.UpdateUserInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}

	user, err := a.store.SetUserAdmin(r.Context(), r.PathValue("userID"), input.IsAdmin)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	auth.WriteJSON(w, http.StatusOK, user)
}

func (a *API) handleRuntimeConfig(w http.ResponseWriter, _ *http.Request) {
	auth.WriteJSON(w, http.StatusOK, map[string]any{
		"general": map[string]any{
			"http_addr":  a.config.HTTPAddr,
			"app_env":    a.config.AppEnv,
			"log_level":  a.config.SlogLevel().String(),
			"log_format": a.config.LogFormatName(),
		},
		"security": map[string]any{
			"allowed_origins":                     a.config.AllowedOrigins,
			"rate_limit_per_minute":               a.config.RateLimitPerMinute,
			"rate_limit_authenticated_per_minute": a.config.RateLimitAuthenticatedPerMinute,
			"encryption_configured":               a.config.EncryptionKey != "",
		},
		"scheduler": map[string]any{
			"poll_interval":           a.config.SchedulerPollInterval.String(),
			"metrics_sync_interval":   a.config.SchedulerMetricsSyncInterval.String(),
			"account_health_interval": a.config.SchedulerAccountHealthInterval.String(),
			"workers":                 a.config.SchedulerWorkers,
		},
		"oidc": map[string]any{
			"enabled":    a.config.OIDCIssuerURL != "" && a.config.OIDCClientID != "",
			"issuer_url": a.config.OIDCIssuerURL,
			"client_id":  a.config.OIDCClientID,
			"has_secret": a.config.OIDCClientSecret != "",
		},
	})
}

func (a *API) handleListProviderInstances(w http.ResponseWriter, r *http.Request) {
	providerName := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("provider")))
	if providerName != "" {
		if _, ok := a.providers.Get(providerName); !ok {
			a.writeError(w, r, "unsupported_provider", http.StatusBadRequest)
			return
		}
	}

	items, err := a.store.ListProviderInstances(r.Context(), providerName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"items": sliceOrEmpty(items)})
}

func (a *API) handleGetProviderInstance(w http.ResponseWriter, r *http.Request) {
	instance, err := a.store.GetProviderInstanceByID(r.Context(), r.PathValue("instanceID"))
	if err != nil {
		a.writeError(w, r, "provider_instance_not_found", http.StatusNotFound)
		return
	}
	auth.WriteJSON(w, http.StatusOK, instance)
}

// handleProviderInstanceHealth runs an on-demand reachability probe so admins can see
// whether a registered instance is currently up.
func (a *API) handleProviderInstanceHealth(w http.ResponseWriter, r *http.Request) {
	instance, err := a.store.GetProviderInstanceByID(r.Context(), r.PathValue("instanceID"))
	if err != nil {
		a.writeError(w, r, "provider_instance_not_found", http.StatusNotFound)
		return
	}
	health := provider.CheckInstanceHealth(a.providerContext(r.Context()), instance.Provider, instance.InstanceURL)
	auth.WriteJSON(w, http.StatusOK, health)
}

func (a *API) handleCreateProviderInstance(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	var input domain.CreateProviderInstanceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}

	prepared, err := a.prepareProviderInstance(r, input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	instance, err := a.store.CreateProviderInstance(r.Context(), principal.User.ID, prepared)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	auth.WriteJSON(w, http.StatusCreated, instance)
}

func (a *API) handleUpdateProviderInstance(w http.ResponseWriter, r *http.Request) {
	existing, err := a.store.GetProviderInstanceByID(r.Context(), r.PathValue("instanceID"))
	if err != nil {
		a.writeError(w, r, "provider_instance_not_found", http.StatusNotFound)
		return
	}

	var input domain.CreateProviderInstanceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(input.Provider) == "" {
		input.Provider = existing.Provider
	}
	if strings.TrimSpace(input.Name) == "" {
		input.Name = existing.Name
	}
	if strings.TrimSpace(input.InstanceURL) == "" {
		input.InstanceURL = existing.InstanceURL
	}
	if strings.TrimSpace(input.ClientID) == "" {
		input.ClientID = existing.ClientID
	}
	if len(input.Scopes) == 0 {
		input.Scopes = existing.Scopes
	}
	if strings.TrimSpace(input.AuthorizationEndpoint) == "" {
		input.AuthorizationEndpoint = existing.AuthorizationEndpoint
	}
	if strings.TrimSpace(input.TokenEndpoint) == "" {
		input.TokenEndpoint = existing.TokenEndpoint
	}
	if strings.TrimSpace(input.ClientSecret) == "" && existing.HasClientSecret {
		clientSecret, err := a.store.DecryptProviderInstanceClientSecret(existing)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		input.ClientSecret = clientSecret
	}

	prepared, err := a.prepareProviderInstance(r, input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	instance, err := a.store.UpdateProviderInstance(r.Context(), existing.ID, prepared)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	auth.WriteJSON(w, http.StatusOK, instance)
}

func (a *API) handleDeleteProviderInstance(w http.ResponseWriter, r *http.Request) {
	if err := a.store.DeleteProviderInstance(r.Context(), r.PathValue("instanceID")); err != nil {
		switch {
		case errors.Is(err, domain.ErrProviderInstanceInUse):
			http.Error(w, err.Error(), http.StatusConflict)
		case errors.Is(err, domain.ErrProviderInstanceNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) handleListAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := a.store.ListTeamAccounts(r.Context(), r.PathValue("teamID"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := a.store.FillAccountSyncTimestamps(r.Context(), accounts); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"items": sliceOrEmpty(accounts)})
}

func (a *API) handleListTeamMembers(w http.ResponseWriter, r *http.Request) {
	items, err := a.store.ListTeamMembers(r.Context(), r.PathValue("teamID"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"items": sliceOrEmpty(items)})
}

func (a *API) handleAddTeamMember(w http.ResponseWriter, r *http.Request) {
	var input domain.AddTeamMemberInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}
	if input.UserID == "" {
		a.writeError(w, r, "user_id_required", http.StatusBadRequest)
		return
	}
	if !slices.Contains([]domain.TeamRole{domain.RoleOwner, domain.RoleEditor, domain.RoleViewer}, input.Role) {
		a.writeError(w, r, "role_invalid", http.StatusBadRequest)
		return
	}

	if _, err := a.store.GetTeamByID(r.Context(), r.PathValue("teamID")); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	members, err := a.store.ListTeamMembers(r.Context(), r.PathValue("teamID"))
	if err != nil {
		a.writeStoreError(w, r, err, "audit mutation")
		return
	}
	var previousRole domain.TeamRole
	for _, member := range members {
		if member.UserID == input.UserID {
			previousRole = member.Role
			break
		}
	}
	membership, err := a.store.AddTeamMember(r.Context(), r.PathValue("teamID"), input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	memberID := input.UserID
	if previousRole != input.Role {
		action := "member.add"
		if previousRole != "" {
			action = "member.role_change"
		}
		a.recordAudit(r, r.PathValue("teamID"), action, "member", &memberID, "Changed team membership", map[string]string{"role_before": string(previousRole), "role_after": string(input.Role)})
	}
	auth.WriteJSON(w, http.StatusCreated, membership)
}

func (a *API) handleRemoveTeamMember(w http.ResponseWriter, r *http.Request) {
	if _, err := a.store.GetTeamByID(r.Context(), r.PathValue("teamID")); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	members, err := a.store.ListTeamMembers(r.Context(), r.PathValue("teamID"))
	if err != nil {
		a.writeError(w, r, "internal_error", http.StatusInternalServerError)
		return
	}
	found := false
	for _, member := range members {
		if member.UserID == r.PathValue("userID") {
			found = true
			break
		}
	}
	if !found {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := a.store.RemoveTeamMember(r.Context(), r.PathValue("teamID"), r.PathValue("userID")); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	memberID := r.PathValue("userID")
	a.recordAudit(r, r.PathValue("teamID"), "member.remove", "member", &memberID, "Removed member")
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) handleCreateAccount(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateAccountInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}

	input.Provider = strings.ToLower(strings.TrimSpace(input.Provider))
	providerInstance, err := a.resolveProviderInstance(r, input.ProviderInstanceID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if input.Provider == "" && providerInstance != nil {
		input.Provider = providerInstance.Provider
	}
	if input.Provider == "" {
		a.writeError(w, r, "provider_required", http.StatusBadRequest)
		return
	}
	if providerInstance != nil && providerInstance.Provider != input.Provider {
		a.writeError(w, r, "provider_instance_id_mismatch", http.StatusBadRequest)
		return
	}

	providerImpl, ok := a.providers.Get(input.Provider)
	if !ok {
		a.writeError(w, r, "unsupported_provider", http.StatusBadRequest)
		return
	}

	connectedAccount, err := providerImpl.ConnectAccount(a.providerContext(r.Context()), input, providerInstance)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var account domain.SocialAccount
	err = a.auditMutation(r, func(r *http.Request) error {
		var err error
		account, err = a.store.CreateAccount(r.Context(), r.PathValue("teamID"), connectedAccount)
		if err != nil {
			return err
		}
		a.recordAudit(r, r.PathValue("teamID"), "account.connect", "account", &account.ID, "Connected account")
		return nil
	})
	if err != nil {
		a.writeError(w, r, "internal_error", http.StatusInternalServerError)
		return
	}
	a.syncAccountMetricsNow(r.Context(), account, connectedAccount)
	auth.WriteJSON(w, http.StatusCreated, account)
}

func (a *API) handleUpdateAccount(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	teamID := r.PathValue("teamID")
	accountID := r.PathValue("accountID")

	acc, err := a.store.GetAccountByID(r.Context(), accountID)
	if err != nil {
		a.writeError(w, r, "not_found", http.StatusNotFound)
		return
	}
	if acc.TeamID != teamID {
		a.writeError(w, r, "not_found", http.StatusNotFound)
		return
	}
	allowed, err := a.auth.PrincipalHasTeamAccess(r.Context(), principal, acc.TeamID, domain.RoleEditor, domain.RoleOwner)
	if err != nil || !allowed {
		a.writeError(w, r, "forbidden", http.StatusForbidden)
		return
	}

	var input domain.UpdateAccountInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}

	if acc.Provider == "instagram" && (input.AccessToken != nil || input.RefreshToken != nil) {
		http.Error(w, "Use Instagram Login to reconnect this account", http.StatusBadRequest)
		return
	}
	updated, err := a.store.UpdateAccount(r.Context(), teamID, accountID, input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if auditChanged(acc, updated) {
		a.recordAudit(r, teamID, "account.update", "account", &accountID, "Updated account")
	}
	auth.WriteJSON(w, http.StatusOK, updated)
}

func (a *API) handleDeleteAccount(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	acc, err := a.store.GetAccountByID(r.Context(), r.PathValue("accountID"))
	if err != nil {
		a.writeError(w, r, "not_found", http.StatusNotFound)
		return
	}
	allowed, err := a.auth.PrincipalHasTeamAccess(r.Context(), principal, acc.TeamID, domain.RoleEditor, domain.RoleOwner)
	if err != nil || !allowed {
		a.writeError(w, r, "forbidden", http.StatusForbidden)
		return
	}
	// Best-effort: revoke the OAuth authorization on the remote instance before we
	// forget the token locally. Never blocks disconnecting the account.
	a.revokeProviderToken(r.Context(), acc)
	err = a.auditMutation(r, func(r *http.Request) error {
		if err := a.store.DeleteSocialAccount(r.Context(), acc.ID); err != nil {
			return err
		}
		a.recordAudit(r, acc.TeamID, "account.disconnect", "account", &acc.ID, "Disconnected account")
		return nil
	})
	if err != nil {
		a.writeError(w, r, "internal_error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// revokeProviderToken best-effort revokes an account's OAuth token at the provider so
// the authorization is torn down remotely, not just forgotten locally. Any failure is
// logged and swallowed: it must never block account deletion.
func (a *API) revokeProviderToken(ctx context.Context, acc domain.SocialAccount) {
	if acc.AuthType != domain.AccountAuthTypeOAuthToken || strings.TrimSpace(acc.ProviderInstanceID) == "" {
		return
	}
	providerImpl, ok := a.providers.Get(acc.Provider)
	if !ok {
		return
	}
	revoker, ok := providerImpl.(provider.OAuthTokenRevoker)
	if !ok {
		return
	}
	logFailure := func(err error) {
		if a.log != nil {
			a.log.Warn("provider token revoke failed", "account_id", acc.ID, "provider", acc.Provider, "error", err)
		}
	}
	instance, err := a.store.GetProviderInstanceByID(ctx, acc.ProviderInstanceID)
	if err != nil {
		logFailure(err)
		return
	}
	clientSecret, err := a.store.DecryptProviderInstanceClientSecret(instance)
	if err != nil {
		logFailure(err)
		return
	}
	token, err := a.store.DecryptAccessToken(acc)
	if err != nil {
		logFailure(err)
		return
	}
	if strings.TrimSpace(token) == "" {
		return
	}
	if err := revoker.RevokeAccessToken(a.providerContext(ctx), instance, clientSecret, token); err != nil {
		logFailure(err)
	}
}

func (a *API) handleListPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := a.store.ListTeamPosts(r.Context(), r.PathValue("teamID"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := a.attachPublishedLinks(r, posts); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"items": sliceOrEmpty(posts)})
}

func (a *API) handleGetPost(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	post, err := a.store.GetScheduledPostByID(r.Context(), r.PathValue("postID"))
	if err != nil {
		a.writeError(w, r, "not_found", http.StatusNotFound)
		return
	}
	allowed, err := a.auth.PrincipalHasTeamAccess(r.Context(), principal, post.TeamID, domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)
	if err != nil || !allowed {
		a.writeError(w, r, "forbidden", http.StatusForbidden)
		return
	}
	posts := []domain.ScheduledPost{post}
	if err := a.attachPublishedLinks(r, posts); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	auth.WriteJSON(w, http.StatusOK, posts[0])
}

// postWriteScope/postDeleteScope map a post's status onto the token scope a
// mutation requires: drafts use the :draft variant, everything else :schedule.
func postWriteScope(status domain.PostStatus) string {
	if status == domain.PostStatusDraft {
		return auth.ScopeWriteDraft
	}
	return auth.ScopeWriteSchedule
}

// postPrepareError maps a postservice.Prepare failure an API caller must see as
// a structured, localized error. Returns true when it wrote the response.
func (a *API) postPrepareError(w http.ResponseWriter, r *http.Request, err error) bool {
	if errors.Is(err, domain.ErrPastScheduledAt) {
		a.writeError(w, r, "past_scheduled_at", http.StatusUnprocessableEntity)
		return true
	}
	return false
}

func postDeleteScope(status domain.PostStatus) string {
	if status == domain.PostStatusDraft {
		return auth.ScopeDeleteDraft
	}
	return auth.ScopeDeleteSchedule
}

func (a *API) handleCreatePost(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	var input domain.CreatePostInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}

	if input.PublishNow {
		input.ScheduledAt = time.Now().UTC()
		input.Draft = false
	} else if input.ScheduledAt.IsZero() {
		input.ScheduledAt = time.Now().UTC()
	}

	// A draft needs write:draft; anything that schedules needs write:schedule.
	writeScope := auth.ScopeWriteSchedule
	if input.Draft {
		writeScope = auth.ScopeWriteDraft
	}
	if !auth.PrincipalAllows(principal, writeScope) {
		a.writeError(w, r, "scope_required", http.StatusForbidden)
		return
	}

	pathTeamID := strings.TrimSpace(r.PathValue("teamID"))
	prepared, err := a.posts.Prepare(r.Context(), pathTeamID, input, postservice.Options{CheckLimits: !input.Draft, RequireTeam: true, RejectPastScheduledAt: !input.PublishNow})
	if err != nil {
		if a.postPrepareError(w, r, err) {
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !prepared.Validation.Valid {
		auth.WriteJSON(w, http.StatusUnprocessableEntity, toValidationResponse(prepared.Validation))
		return
	}
	effectiveTeam := prepared.EffectiveTeam

	allowed, err := a.auth.PrincipalHasTeamAccess(r.Context(), principal, effectiveTeam, domain.RoleEditor, domain.RoleOwner)
	if err != nil || !allowed {
		a.writeError(w, r, "forbidden", http.StatusForbidden)
		return
	}

	post, err := a.store.CreateScheduledPost(r.Context(), effectiveTeam, principal, prepared.Input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	a.recordAudit(r, effectiveTeam, "post.create", "post", &post.ID, "Created post")
	auth.WriteJSON(w, http.StatusCreated, post)
}

func (a *API) handleUpdatePost(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	existing, err := a.store.GetScheduledPostByID(r.Context(), r.PathValue("postID"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if existing.Source == domain.PostSourceImported {
		a.writeError(w, r, "imported_post_read_only", http.StatusForbidden)
		return
	}
	allowed, err := a.auth.PrincipalHasTeamAccess(r.Context(), principal, existing.TeamID, domain.RoleEditor, domain.RoleOwner)
	if err != nil || !allowed {
		a.writeError(w, r, "forbidden", http.StatusForbidden)
		return
	}

	var patch domain.UpdatePostPatch
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}

	// The review-transition signal is exclusive: it must carry no content shape
	// changes — the queue action only moves the review item out of the draft
	// state, and the store guarantees (via the fast-path contract) that stored
	// content is never replayed.
	reviewComplete := patch.ReviewComplete.Set && patch.ReviewComplete.Value
	if reviewComplete && (patch.Title.Set || patch.Content.Set || patch.Visibility.Set ||
		patch.MediaIDs.Set || patch.MediaExcludeByAccount.Set || patch.TargetAccounts.Set ||
		patch.AccountContentOverride.Set) {
		a.writeError(w, r, "review_complete_exclusive", http.StatusBadRequest)
		return
	}
	// review_complete always promotes draft → pending; Draft=true contradicts
	// that and must never be allowed to keep the target-draft scope low, or a
	// crafted patch could let a write:draft token promote a draft.
	if reviewComplete && patch.Draft.Set && patch.Draft.Value {
		a.writeError(w, r, "review_complete_draft_conflict", http.StatusBadRequest)
		return
	}
	// review_complete must map to exactly one explicit action: either raw
	// publish_now:true, or draft:false together with an explicitly supplied
	// scheduled_at. Missing/incomplete/contradictory action fields are rejected
	// before Prepare, so no implicit timestamp — e.g. the draft's possibly-past
	// scheduled_at — can slip into an immediate publish without the explicit
	// publish-now marker.
	if reviewComplete {
		hasPublishNow := patch.PublishNow.Set && patch.PublishNow.Value
		hasSchedule := patch.ScheduledAt.Set && patch.Draft.Set && !patch.Draft.Value
		switch {
		case !hasPublishNow && !hasSchedule:
			a.writeError(w, r, "review_complete_action_required", http.StatusBadRequest)
			return
		case hasPublishNow && patch.ScheduledAt.Set:
			// publish_now is the only action in this request — an explicit
			// scheduled_at alongside it is contradictory.
			a.writeError(w, r, "review_complete_conflicting_action", http.StatusBadRequest)
			return
		}
	}

	// Publish-now is a request hint: schedule at the current time and clear
	// draft. It must never resurrect a terminal post into an immediate publish.
	publishNow := patch.PublishNow.Set && patch.PublishNow.Value
	if publishNow {
		if existing.Status == domain.PostStatusPosted || existing.Status == domain.PostStatusProcessing || existing.Status == domain.PostStatusCancelled {
			a.writeError(w, r, "already_published", http.StatusConflict)
			return
		}
		patch.ScheduledAt = domain.PatchField[time.Time]{Value: time.Now().UTC(), Set: true}
		patch.Draft = domain.PatchField[bool]{Value: false, Set: true}
	}

	// Scope must cover the patch's TARGET draft state, not just the current one:
	// a write:draft-only token must not promote a draft (publish_now or
	// explicit un-draft), and write:schedule stays required once the post leaves
	// the draft queue. review_complete unconditionally promotes (draft → pending)
	// regardless of the patched Draft flag, so it always requires write:schedule.
	targetDraft := existing.Status == domain.PostStatusDraft
	if patch.Draft.Set {
		targetDraft = patch.Draft.Value
	}
	required := postWriteScope(existing.Status)
	if !targetDraft || reviewComplete {
		required = auth.ScopeWriteSchedule
	}
	if !auth.PrincipalAllows(principal, required) {
		a.writeError(w, r, "scope_required", http.StatusForbidden)
		return
	}

	versions, err := a.store.ListPostVersionsForTeamPost(r.Context(), existing.TeamID, existing.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	merged, _ := domain.ApplyPostPatch(existing, versions, patch)
	// ApplyPostPatch normalizes overrides to the target set; restore the raw
	// patch overrides so the pipeline can reject a misdirected key.
	if patch.AccountContentOverride.Set {
		merged.AccountContentOverride = patch.AccountContentOverride.Value
	}
	// Targets must belong to the post's own team; the pipeline validates the
	// patched post exactly as creation does.
	prepared, err := a.posts.Prepare(r.Context(), existing.TeamID, merged, postservice.Options{CheckLimits: !merged.Draft, RequireTeam: true, RejectPastScheduledAt: !publishNow})
	if err != nil {
		if a.postPrepareError(w, r, err) {
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if !prepared.Validation.Valid {
		auth.WriteJSON(w, http.StatusUnprocessableEntity, toValidationResponse(prepared.Validation))
		return
	}

	post, err := a.store.PatchScheduledPost(r.Context(), existing.TeamID, r.PathValue("postID"), patch)
	if err != nil {
		if errors.Is(err, domain.ErrReviewCompleteConflict) {
			a.writeError(w, r, "review_conflict", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	versionsChanged := false
	if patch.AccountContentOverride.Set {
		after, err := a.store.ListPostVersionsForTeamPost(r.Context(), existing.TeamID, existing.ID)
		if err != nil {
			a.writeError(w, r, "internal_error", http.StatusInternalServerError)
			return
		}
		versionsChanged = auditVersionsChanged(versions, after)
	}
	if auditChanged(existing, post) || versionsChanged {
		a.recordAudit(r, existing.TeamID, "post.update", "post", &post.ID, "Updated post")
	}
	auth.WriteJSON(w, http.StatusOK, post)
}

func (a *API) handleDeletePost(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	post, err := a.store.GetScheduledPostByID(r.Context(), r.PathValue("postID"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if !auth.PrincipalAllows(principal, postDeleteScope(post.Status)) {
		a.writeError(w, r, "scope_required", http.StatusForbidden)
		return
	}
	allowed, err := a.auth.PrincipalHasTeamAccess(r.Context(), principal, post.TeamID, domain.RoleEditor, domain.RoleOwner)
	if err != nil || !allowed {
		a.writeError(w, r, "forbidden", http.StatusForbidden)
		return
	}
	a.skipRecurringOccurrenceForDeletedPost(r, post.TeamID, r.PathValue("postID"))
	if err := a.store.DeleteScheduledPost(r.Context(), post.TeamID, r.PathValue("postID")); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	postID := r.PathValue("postID")
	a.recordAudit(r, post.TeamID, "post.delete", "post", &postID, "Deleted post")
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) skipRecurringOccurrenceForDeletedPost(r *http.Request, teamID, postID string) {
	tplID, occAt, role, err := a.store.GetScheduledPostTemplateLink(r.Context(), teamID, postID)
	if err != nil || tplID == "" || occAt == nil {
		return
	}
	switch role {
	case domain.TemplatePostRoleAnnouncement:
		_ = a.store.AddPostTemplateAnnouncementSkip(r.Context(), teamID, tplID, *occAt)
	default:
		_ = a.store.AddPostTemplateSkip(r.Context(), teamID, tplID, *occAt)
	}
}

func (a *API) handleCancelPost(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	post, err := a.store.GetScheduledPostByID(r.Context(), r.PathValue("postID"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if !auth.PrincipalAllows(principal, postWriteScope(post.Status)) {
		a.writeError(w, r, "scope_required", http.StatusForbidden)
		return
	}
	allowed, err := a.auth.PrincipalHasTeamAccess(r.Context(), principal, post.TeamID, domain.RoleEditor, domain.RoleOwner)
	if err != nil || !allowed {
		a.writeError(w, r, "forbidden", http.StatusForbidden)
		return
	}
	if post.Status == domain.PostStatusCancelled {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if err := a.store.CancelScheduledPost(r.Context(), post.TeamID, r.PathValue("postID")); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	postID := r.PathValue("postID")
	a.recordAudit(r, post.TeamID, "post.cancel", "post", &postID, "Cancelled post")
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) handleValidatePost(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	var input domain.CreatePostInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}

	pathTeamID := strings.TrimSpace(r.PathValue("teamID"))
	prepared, err := a.posts.Prepare(r.Context(), pathTeamID, input, postservice.Options{CheckLimits: !input.Draft})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	allowed, err := a.auth.PrincipalHasTeamAccess(r.Context(), principal, prepared.EffectiveTeam, domain.RoleViewer, domain.RoleEditor, domain.RoleOwner)
	if err != nil || !allowed {
		a.writeError(w, r, "forbidden", http.StatusForbidden)
		return
	}
	auth.WriteJSON(w, http.StatusOK, toValidationResponse(prepared.Validation))
}

// toValidationResponse maps the shared postvalidate result onto the REST DTO.
func toValidationResponse(res postvalidate.Result) validationResponse {
	destinations := make([]destinationInfo, 0, len(res.Destinations))
	for _, d := range res.Destinations {
		destinations = append(destinations, destinationInfo{
			AccountID:     d.AccountID,
			Provider:      d.Provider,
			MaxChars:      d.MaxChars,
			Length:        d.Length,
			Valid:         d.Valid,
			RequiresMedia: d.RequiresMedia,
			MissingMedia:  d.MissingMedia,
			MediaError:    d.MediaError,
		})
	}
	return validationResponse{
		MaxChars:      res.MaxChars,
		ContentLength: res.ContentLength,
		Valid:         res.Valid,
		Destinations:  destinations,
	}
}

func (a *API) handleMigrateAccount(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	var input domain.MigrateAccountInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(input.TargetTeamID) == "" {
		a.writeError(w, r, "target_team_id_required", http.StatusBadRequest)
		return
	}
	accountID := r.PathValue("accountID")
	source, err := a.store.GetAccountByID(r.Context(), accountID)
	if err != nil {
		a.writeError(w, r, "not_found", http.StatusNotFound)
		return
	}
	if source.TeamID != r.PathValue("teamID") {
		a.writeError(w, r, "not_found", http.StatusNotFound)
		return
	}
	for _, teamID := range []string{source.TeamID, input.TargetTeamID} {
		allowed, err := a.auth.PrincipalHasTeamAccess(r.Context(), principal, teamID, domain.RoleOwner)
		if err != nil || !allowed {
			a.writeError(w, r, "forbidden", http.StatusForbidden)
			return
		}
	}
	if err := a.store.MigrateAccountToTeam(r.Context(), principal.User.ID, accountID, input.TargetTeamID, principal.User.IsAdmin); err != nil {
		msg := err.Error()
		if strings.Contains(msg, "forbidden") {
			http.Error(w, msg, http.StatusForbidden)
			return
		}
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	acc, err := a.store.GetAccountByID(r.Context(), accountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if source.TeamID != acc.TeamID {
		correlation := uuid.NewString()
		metadata := map[string]string{"correlation_id": correlation, "source_team_id": source.TeamID, "destination_team_id": acc.TeamID}
		a.recordAudit(r, source.TeamID, "account.migrate_out", "account", &accountID, "Moved account to another team", metadata)
		a.recordAudit(r, acc.TeamID, "account.migrate_in", "account", &accountID, "Moved account from another team", metadata)
	}
	auth.WriteJSON(w, http.StatusOK, acc)
}

func (a *API) handleCreateTeamInvitation(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	var input domain.CreateTeamInvitationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}
	inv, token, err := a.store.CreateTeamInvitation(r.Context(), r.PathValue("teamID"), principal.User.ID, input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	a.recordAudit(r, inv.TeamID, "invitation.create", "invitation", &inv.ID, "Created team invitation")
	auth.WriteJSON(w, http.StatusCreated, map[string]any{
		"invitation": inv,
		"token":      token,
	})
}

func (a *API) handleListTeamInvitations(w http.ResponseWriter, r *http.Request) {
	invitations, err := a.store.ListTeamInvitations(r.Context(), r.PathValue("teamID"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if invitations == nil {
		invitations = []domain.TeamInvitation{}
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"items": invitations})
}

func (a *API) handleDeleteTeamInvitation(w http.ResponseWriter, r *http.Request) {
	teamID := r.PathValue("teamID")
	invitationID := r.PathValue("invitationID")
	if err := a.store.DeleteTeamInvitation(r.Context(), teamID, invitationID); err != nil {
		a.writeError(w, r, "invitation_not_found", http.StatusNotFound)
		return
	}
	a.recordAudit(r, teamID, "invitation.revoke", "invitation", &invitationID, "Revoked invitation")
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) handleAcceptTeamInvitation(w http.ResponseWriter, r *http.Request) {
	principal, err := a.auth.CurrentPrincipal(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	var input domain.AcceptTeamInvitationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		a.writeError(w, r, "invalid_json_body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(input.Token) == "" {
		a.writeError(w, r, "token_required", http.StatusBadRequest)
		return
	}
	email := strings.TrimSpace(strings.ToLower(principal.User.Email))
	membership, err := a.store.AcceptTeamInvitation(r.Context(), principal.User.ID, email, input.Token)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	a.recordAudit(r, membership.TeamID, "invitation.accept", "member", &membership.UserID, "Accepted team invitation", map[string]string{"role_after": string(membership.Role)})
	auth.WriteJSON(w, http.StatusOK, membership)
}

func (a *API) attachPublishedLinks(r *http.Request, posts []domain.ScheduledPost) error {
	if len(posts) == 0 {
		return nil
	}
	postIDs := make([]string, 0, len(posts))
	for _, post := range posts {
		postIDs = append(postIDs, post.ID)
	}
	links, err := a.store.LoadPublishedLinksByPostIDs(r.Context(), postIDs)
	if err != nil {
		return err
	}
	for idx := range posts {
		posts[idx].PublishedLinks = links[posts[idx].ID]
	}
	return nil
}

func (a *API) resolveProviderInstance(r *http.Request, instanceID string) (*domain.ProviderInstance, error) {
	if strings.TrimSpace(instanceID) == "" {
		return nil, nil
	}
	instance, err := a.store.GetProviderInstanceByID(r.Context(), strings.TrimSpace(instanceID))
	if err != nil {
		return nil, errors.New("provider_instance_id is invalid")
	}
	return &instance, nil
}

func (a *API) prepareProviderInstance(r *http.Request, input domain.CreateProviderInstanceInput) (domain.PreparedProviderInstance, error) {
	input.Provider = strings.ToLower(strings.TrimSpace(input.Provider))
	if input.Provider == "" {
		return domain.PreparedProviderInstance{}, errors.New("provider is required")
	}

	providerImpl, ok := a.providers.Get(input.Provider)
	if !ok {
		return domain.PreparedProviderInstance{}, errors.New("unsupported provider")
	}
	return providerImpl.PrepareProviderInstance(a.providerContext(r.Context()), input)
}

func (a *API) providerContext(ctx context.Context) context.Context {
	return provider.WithOutboundInstancePolicy(ctx, provider.OutboundPolicy{
		AllowPrivateLAN: a.config.AllowPrivateProviderInstanceURLs,
	})
}

func (a *API) syncAccountMetricsNow(ctx context.Context, account domain.SocialAccount, connected domain.ConnectedAccount) {
	providerImpl, ok := a.providers.Get(account.Provider)
	if !ok {
		return
	}
	metrics, err := providerImpl.GetAccountMetrics(ctx, account, provider.PublishAuth{
		AccessToken:  connected.AccessToken,
		RefreshToken: connected.RefreshToken,
	})
	if err != nil {
		if a.log != nil {
			a.log.Debug("initial account metrics sync failed", "account_id", account.ID, "provider", account.Provider, "error", err)
		}
		return
	}
	snapshot := make(map[string]int64, len(metrics))
	for _, metric := range metrics {
		name := strings.TrimSpace(metric.Name)
		if name == "" {
			continue
		}
		snapshot[name] = metric.Value
	}
	if err := a.store.UpsertAccountMetrics(ctx, account.ID, snapshot, time.Now().UTC()); err != nil && a.log != nil {
		a.log.Debug("initial account metrics upsert failed", "account_id", account.ID, "provider", account.Provider, "error", err)
	}
}

func sliceOrEmpty[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}
