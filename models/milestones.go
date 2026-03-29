package models

// Milestone represents a career statistical milestone record — either pending
// (approaching) or achieved. A single player achievement generates multiple
// records (one per organization level: Sport, League, Team).
type Milestone struct {
	// MilestoneAchievementID is the unique ID for this milestone achievement record.
	MilestoneAchievementID int `json:"milestoneAchievementId"`
	// MilestoneProjectionID is the ID of the projection/tracking record.
	MilestoneProjectionID int `json:"milestoneProjectionId"`
	// ProjectionValue is the target value for the milestone.
	ProjectionValue int `json:"projectionValue"`
	// ProjectionRank is the rank for Top-n milestones (0 for Cumulative).
	ProjectionRank int `json:"projectionRank"`
	// CurrentValue is the player's current stat value.
	CurrentValue int `json:"currentValue"`
	// AchievementValue is the target milestone value.
	AchievementValue int `json:"achievementValue"`
	// AchievementRank is the rank at achievement (0 for Cumulative).
	AchievementRank int `json:"achievementRank"`
	// AchievementDate is the date achieved or date of last update for pending (YYYY-MM-DD).
	AchievementDate string `json:"achievementDate"`
	// IsLastAchievementStatus indicates whether this is the latest/highest
	// milestone in the stat progression.
	IsLastAchievementStatus bool `json:"isLastAchievementStatus"`
	// GameID is the game PK where the milestone was achieved (achieved milestones only).
	GameID *int `json:"gameId,omitempty"`
	// PlayID is the play UUID where the milestone occurred (some achieved milestones only).
	PlayID *string `json:"playId,omitempty"`
	// AtBatNumber is the at-bat number within the game (present when PlayID is present).
	AtBatNumber *int `json:"atBatNumber,omitempty"`
	// PitchNumber is the pitch number within the at-bat (present when PlayID is present).
	PitchNumber *int `json:"pitchNumber,omitempty"`
	// Player is a reference to the player.
	Player PersonReference `json:"player"`
	// Team is a reference to the team context.
	Team TeamReference `json:"team"`
	// OrganizationID is the ID of the organization context (sportId for Sport-level,
	// leagueId for League-level, teamId for Team-level).
	OrganizationID int `json:"organizationId"`
	// AchievementStatus describes whether this milestone is Achieved, Tied, or Pending.
	AchievementStatus MilestoneAchievementStatus `json:"achievementStatus"`
	// MilestoneRule contains the rule details for this milestone.
	MilestoneRule MilestoneRule `json:"milestoneRule"`
	// RuleCount is the number of players who have achieved this specific milestone.
	RuleCount int `json:"ruleCount"`
	// StatDifference is how many more the player needs (pending milestones only).
	StatDifference *int `json:"statDifference,omitempty"`
}

// MilestoneAchievementStatus describes the achievement state of a milestone.
// Note: field names differ from the standalone /achievementStatuses endpoint.
type MilestoneAchievementStatus struct {
	// AchievementStatusID is the status identifier (1401=Achieved, 1402=Tied, 1403=Pending).
	AchievementStatusID int `json:"achievementStatusId"`
	// AchievementStatusCode is the short code: "A" (Achieved), "T" (Tied), "P" (Pending).
	AchievementStatusCode string `json:"achievementStatusCode"`
	// AchievementStatusDesc is the full description (sometimes present).
	AchievementStatusDesc *string `json:"achievementStatusDesc,omitempty"`
	// AchievementStatusText is the display text.
	AchievementStatusText string `json:"achievementStatusText"`
}

// MilestoneRule contains the rule details for a milestone, including the
// target value, organization level, type, duration, and tracked statistic.
type MilestoneRule struct {
	// MilestoneRuleID is the unique rule identifier.
	MilestoneRuleID int `json:"milestoneRuleId"`
	// MilestoneValue is the target stat value for this milestone.
	MilestoneValue int `json:"milestoneValue"`
	// MilestoneRank is for Top-n type milestones (0 for Cumulative).
	MilestoneRank int `json:"milestoneRank"`
	// GameTypeCode is the game type (e.g., "R" for regular season).
	GameTypeCode string `json:"gameTypeCode"`
	// OrgType describes the organization level (Sport, League, or Team).
	OrgType MilestoneOrgType `json:"orgType"`
	// MilestoneType describes the type (Cumulative or Top-n).
	MilestoneType MilestoneTypeRef `json:"milestoneType"`
	// MilestoneDuration describes the duration (Career, Season, Month, or Game).
	MilestoneDuration MilestoneDurationRef `json:"milestoneDuration"`
	// MilestoneStatistic describes the tracked statistic.
	MilestoneStatistic MilestoneStatisticDetail `json:"milestoneStatistic"`
}

// MilestoneOrgType represents the organization level for a milestone rule.
// Note: the response uses "CL" for Team while the query param uses "T".
type MilestoneOrgType struct {
	OrgTypeID   int    `json:"orgTypeId"`
	OrgTypeCode string `json:"orgTypeCode"`
	OrgTypeText string `json:"orgTypeText"`
}

// MilestoneTypeRef is a milestone type reference embedded in a rule.
type MilestoneTypeRef struct {
	MilestoneTypeID   int    `json:"milestoneTypeId"`
	MilestoneTypeCode string `json:"milestoneTypeCode"`
	MilestoneTypeText string `json:"milestoneTypeText"`
}

// MilestoneDurationRef is a milestone duration reference embedded in a rule.
type MilestoneDurationRef struct {
	MilestoneDurationID   int    `json:"milestoneDurationId"`
	MilestoneDurationCode string `json:"milestoneDurationCode"`
	MilestoneDurationText string `json:"milestoneDurationText"`
}

// MilestoneStatisticDetail describes a tracked statistic in a milestone rule.
type MilestoneStatisticDetail struct {
	// StatisticID is the unique statistic identifier.
	StatisticID int `json:"statisticId"`
	// StatisticText is the internal stat name (e.g., "b_home_run").
	StatisticText string `json:"statisticText"`
	// StatisticDesc is the human-readable description (e.g., "Home Runs").
	StatisticDesc string `json:"statisticDesc"`
	// Category is the stat category: "BATTER", "PITCHER", or "RUNNER".
	Category string `json:"category"`
	// IsStatcastStatus indicates if this is a Statcast-derived stat.
	IsStatcastStatus bool `json:"isStatcastStatus"`
	// IsStandardStatus indicates if this is a standard stat.
	IsStandardStatus bool `json:"isStandardStatus"`
	// StatAbbr is the abbreviated stat name (e.g., "homeRuns"). Not present on all stats.
	StatAbbr *string `json:"statAbbr,omitempty"`
	// StatEnum contains extended stat metadata. Not present on all stats.
	StatEnum *MilestoneStatEnum `json:"statEnum,omitempty"`
}

// MilestoneStatEnum contains extended metadata for a milestone statistic.
type MilestoneStatEnum struct {
	Name         string            `json:"name"`
	LookupParam  *string           `json:"lookupParam,omitempty"`
	IsCounting   bool              `json:"isCounting"`
	Label        *string           `json:"label,omitempty"`
	StatGroups   []StatDisplayType `json:"statGroups,omitempty"`
	OrgTypes     []any             `json:"orgTypes,omitempty"`
	HighLowTypes []any             `json:"highLowTypes,omitempty"`
	StreakLevels []any             `json:"streakLevels,omitempty"`
}

// MilestonesResponse is the top-level response wrapper for the milestones endpoint.
type MilestonesResponse struct {
	Copyright  *string     `json:"copyright,omitempty"`
	Milestones []Milestone `json:"milestones"`
}

// --- Enum endpoint types (bare array responses) ---

// MilestoneType represents a milestone type from the /milestoneTypes endpoint.
type MilestoneType struct {
	MilestoneTypeID   int    `json:"milestoneTypeId"`
	MilestoneTypeCode string `json:"milestoneTypeCode"`
	MilestoneTypeText string `json:"milestoneTypeText"`
}

// MilestoneStatistic represents a tracked statistic from the /milestoneStatistics endpoint.
type MilestoneStatistic struct {
	StatisticID      int                `json:"statisticId"`
	StatisticText    string             `json:"statisticText"`
	StatisticDesc    string             `json:"statisticDesc"`
	Category         string             `json:"category"`
	IsStatcastStatus bool               `json:"isStatcastStatus"`
	IsStandardStatus bool               `json:"isStandardStatus"`
	StatAbbr         *string            `json:"statAbbr,omitempty"`
	StatEnum         *MilestoneStatEnum `json:"statEnum,omitempty"`
}

// MilestoneDuration represents a milestone duration from the /milestoneDurations endpoint.
type MilestoneDuration struct {
	MilestoneDurationID   int    `json:"milestoneDurationId"`
	MilestoneDurationCode string `json:"milestoneDurationCode"`
	MilestoneDurationText string `json:"milestoneDurationText"`
}

// AchievementStatus represents an achievement status from the /achievementStatuses
// endpoint. Note: this endpoint uses "achievementType*" field names, which differ
// from the "achievementStatus*" field names embedded in milestone response objects.
type AchievementStatus struct {
	AchievementTypeID   int    `json:"achievementTypeId"`
	AchievementTypeCode string `json:"achievementTypeCode"`
	AchievementTypeDesc string `json:"achievementTypeDesc"`
	AchievementTypeText string `json:"achievementTypeText"`
}

// MilestoneLookupsResponse is the response from the /milestoneLookups endpoint,
// which returns all four enum types in a single response.
type MilestoneLookupsResponse struct {
	AchievementStatuses []AchievementStatus  `json:"achievementStatuses"`
	MilestoneTypes      []MilestoneType      `json:"milestoneTypes"`
	MilestoneStatistics []MilestoneStatistic `json:"milestoneStatistics"`
	MilestoneDurations  []MilestoneDuration  `json:"milestoneDurations"`
}
