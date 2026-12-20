export type AppSection =
  | 'dashboard'
  | 'calendar'
  | 'contentCalendar'
  | 'archive'
  | 'analytics'
  | 'mediaLibrary'
  | 'management'
  | 'teams'
  | 'automation'
  | 'reviewQueue'
  | 'accounts'
  | 'composer'
  | 'settings'
  | 'admin'
  | 'aiProfile'
  | 'aiGenerator'
  | 'aiCampaigns'

export type CalendarViewMode = 'month' | 'week' | 'day'

export type TeamRole = 'owner' | 'editor' | 'viewer'

export type GlobalRole = 'admin' | 'member'

export type ProviderName = 'bluesky' | 'friendica' | 'mastodon' | 'pixelfed' | 'instagram'

export type PostStatus = 'scheduled' | 'posted' | 'failed' | 'draft'

export type PostSource = 'scheduled' | 'imported' | 'automation'

export interface ExternalPostMonitorSettings {
  teamId: string
  enabled: boolean
  backfillCompletedAt?: string
  lastSyncAt?: string
}

export type AccountAuthType = 'oauth_token' | 'app_password'

export type AIJobType =
  | 'voice_engine'
  | 'campaign_autopilot'
  | 'proactive_trigger'
  | 'profile_analysis'
  | 'vibe_preview'
  | 'profile_assistant'

export type AIJobStatus = 'pending' | 'processing' | 'completed' | 'failed'

export interface BrandIdentity {
  archetype?: string
  persona?: string
  industry: string
  mainValue: string
  targetAudience: string
}

export interface BrandLanguageDNA {
  sentenceStyle: string
  preferredWords: string[]
  signaturePhrases?: string[]
  humorStyle: string
  antiAiOverride?: boolean
}

export interface BrandReachStrategy {
  hookStyle: string
  ctaFocus: string
}

export interface StyleMetadata {
  tonality?: string
  formattingRules: string[]
  bannedWords: string[]
  maxHashtags: number
  preferredLanguage: string
  identity?: BrandIdentity
  languageDna?: BrandLanguageDNA
  reachStrategy?: BrandReachStrategy
}

export type KnowledgeSourceType = 'text' | 'url' | 'file'

export interface KnowledgeSource {
  id: string
  teamId: string
  type: KnowledgeSourceType
  name: string
  content: string
  sourceUrl?: string
  mediaId?: string
  createdAt: string
  updatedAt: string
}

export type AIOutputFormat = 'post' | 'teaser' | 'poll' | 'thread'

export type AIMoodAdjustment = 'more_expertise' | 'shorter_punchier' | 'remove_marketing_speak'

export interface UserRecord {
  id: string
  name: string
  email: string
  pictureUrl?: string
  globalRole: GlobalRole
  title: string
  /** Whether this account has finished (or skipped) the platform tour. */
  tourDone: boolean
  /** ISO timestamp from the server */
  createdAt: string
}

export interface TeamMemberRecord {
  userId: string
  role: TeamRole
}

export interface AccountRecord {
  id: string
  teamId: string
  name: string
  provider: ProviderName
  instance: string
  providerInstanceId?: string
  username: string
  authType?: AccountAuthType
  /** Profile image URL from the provider when onboarding fetched it */
  avatarUrl?: string
  /** OAuth access token expiry when known (ISO); app-password accounts omit this */
  accessTokenExpiresAt?: string
  /** Last follower/following snapshot from the scheduler */
  accountMetricsSyncedAt?: string
  /** Last post engagement pull for any published target on this account */
  postEngagementSyncedAt?: string
  color: string
  maxChars: number
}

export interface TeamSchedulingPreferences {
  timezone: string
  posting_windows: Array<{ weekday: number; start: string; end: string }>
  default_timeslots: string[]
}

export interface TeamRecord {
  id: string
  name: string
  description: string
  members: TeamMemberRecord[]
  accountIds: string[]
  isAiEnabled: boolean
  schedulingPreferences?: TeamSchedulingPreferences
  brandColor?: string
}

export type Team = TeamRecord

export interface TeamProfile {
  id: string
  teamId: string
  styleMetadata: StyleMetadata
  autoPublishEnabled: boolean
  createdAt: string
  updatedAt: string
}

export interface CampaignFormat {
  knowledgeSourceIds: string[] | null
  id: string
  teamId: string
  name: string
  weekday: number | null
  structure: Record<string, unknown>
  requiredHashtags: string[]
  isActive: boolean
  createdAt: string
  updatedAt: string
}

export interface StyleExample {
  id: string
  teamId: string
  platform: string
  content: string
  notes: string
  createdAt: string
}

export interface AIJob {
  id: string
  teamId: string
  authorUserId: string
  type: AIJobType
  status: AIJobStatus
  payload: Record<string, unknown>
  result: Record<string, unknown> | null
  errorMessage: string | null
  createdAt: string
  updatedAt: string
  completedAt: string | null
}

export interface AIServiceConfig {
  id: string
  teamId: string | null
  provider: string
  model: string
  baseUrl: string
  apiKeySet: boolean
  description: string
  createdAt: string
}

export type RSSEditorialGoal = 'auto' | 'teaser' | 'summary'
export type RSSDesiredLength = 'auto' | 'short' | 'detailed'

export type RSSInitialSyncMode = 'baseline' | 'publish_latest'

export type AutomationOutputMode = 'draft' | 'scheduled' | 'publish_now'

export interface RSSFeedConfig {
  knowledgeSourceIds: string[] | null
  id: string
  teamId: string
  feedUrl: string
  name: string
  isActive: boolean
  aiEnhanceEnabled: boolean
  articleEnrichmentEnabled: boolean
  contentTemplate: string
  titleTemplate: string
  titleHint: string
  outputMode: AutomationOutputMode
  maxPostsPerDay: number
  counterNext?: number
  exhaustedItemsCount?: number
  promptHint: string
  editorialGoal: RSSEditorialGoal
  desiredLength: RSSDesiredLength
  targetAccountIds: string[]
  tonality: string
  initialSyncMode: RSSInitialSyncMode
  lastFetchedAt: string | null
  createdAt: string
}

export interface ProactiveTriggerSettings {
  id: string
  teamId: string
  contentGapThresholdDays: number
  autoFillEnabled: boolean
  maxTriggersPerDay: number
  cronSchedule: string
  createdAt: string
  updatedAt: string
}

export interface AIContext {
  team: Team
  profile: TeamProfile | null
  campaignFormats: CampaignFormat[]
  styleExamples: StyleExample[]
  recentPosts: ScheduledPost[]
}

export interface AITriggerRequest {
  type: AIJobType
  params: Record<string, unknown>
}

export interface AITriggerResponse {
  jobId: string
  status: AIJobStatus
}

export interface AIInsight {
  label: string
  value: string
}

export interface ReviewQueueItem extends PostRecord {
  isOverdue: boolean
  rssFeedName?: string
}

export interface PostRecord {
  id: string
  teamId: string
  title: string
  content: string
  scheduledAt: string
  durationMinutes: number
  targetAccountIds: string[]
  status: PostStatus
  source?: PostSource
  aiFallbackReason?: string
  aiJobId?: string
  publishedLinks?: Record<string, string>
  /** Platform media attachment IDs (Mastodon media IDs, Bluesky-encoded payloads, etc.) */
  mediaIds?: string[]
  /** Per destination: media library IDs excluded from that publish */
  mediaExcludeByAccount?: Record<string, string[]>
}

export type ScheduledPost = PostRecord

/** Normalized engagement row for UI (maps from BackendPostMetric). */
export interface PostMetricRecord {
  postId: string
  accountId: string
  metric: string
  value: number
  updatedAt: string
}

/** Per-account draft override for a post (maps from BackendPostVersion). */
export interface PostVersionRecord {
  postId: string
  accountId: string
  content: string
}

/** Workspace analytics snapshot (maps from BackendTeamAnalytics). */
export interface TeamAnalyticsRecord {
  metricsTotal: Record<string, number>
  topPosts: Array<{ postId: string; title: string; score: number }>
}

export interface ProviderInstanceRecord {
  id: string
  provider: ProviderName
  name: string
  instanceUrl: string
  clientId: string
  hasClientSecret: boolean
  scopes: string[]
  authorizationEndpoint: string
  tokenEndpoint: string
}

export interface ProviderSetting {
  enabled: boolean
  defaultMaxChars: number
  mediaUploads: boolean
}

export interface SettingsState {
  ui: {
    colorScheme: 'system' | 'dark' | 'light'
    /** BCP 47 language code (en, de, …). */
    language?: string
  }
  general: {
    apiBaseUrl: string
    bearerToken: string
    timezone: string
    defaultCalendarView: CalendarViewMode
    slotMinutes: number
  }
  oidc: {
    issuerUrl: string
    clientId: string
    redirectUrl: string
    enableOIDC: boolean
    enforcePKCE: boolean
  }
  security: {
    rateLimitPerMinute: number
    corsOrigins: string
    sanitizeInput: boolean
    encryptProviderTokens: boolean
    allowAPITokens: boolean
  }
  scheduler: {
    pollIntervalSeconds: number
    workerCount: number
    retryLimit: number
    retryStrategy: string
  }
  providers: Record<ProviderName, ProviderSetting>
}

export interface RuntimeConfigRecord {
  general: {
    httpAddr: string
  }
  security: {
    allowedOrigins: string[]
    rateLimitPerMinute: number
    rateLimitAuthenticatedPerMinute: number
    encryptionConfigured: boolean
  }
  scheduler: {
    pollInterval: string
    metricsSyncInterval?: string
    accountHealthInterval?: string
    workers: number
  }
  oidc: {
    enabled: boolean
    issuerUrl: string
    clientId: string
    hasSecret: boolean
  }
}

export interface AuthStatusRecord {
  bootstrapEnabled: boolean
  bootstrapRecoveryEnabled: boolean
  initialSetupRequired: boolean
  oidcEnabled: boolean
  oidcOAuthEnabled: boolean
  hasUsers: boolean
  hasAdminUsers: boolean
  appEnv: string
}

export interface SystemMetric {
  label: string
  value: string
  tone?: 'default' | 'success' | 'warning'
}
