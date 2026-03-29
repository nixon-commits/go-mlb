package models

// MetaGameType represents a game type as returned by the GET /gameTypes endpoint.
// The ID field maps to the GameType enum values used throughout the SDK.
type MetaGameType struct {
	// ID is the game type code (e.g., "R", "S", "F").
	ID string `json:"id"`
	// Description is the human-readable name (e.g., "Regular Season").
	Description string `json:"description"`
}

// MetaStatType represents a stat query type as returned by the GET /statTypes endpoint.
type MetaStatType struct {
	// DisplayName is the stat type name (e.g., "season", "career", "gameLog").
	DisplayName string `json:"displayName"`
}

// MetaStatGroup represents a stat group as returned by the GET /statGroups endpoint.
type MetaStatGroup struct {
	// DisplayName is the stat group name (e.g., "hitting", "pitching", "fielding").
	DisplayName string `json:"displayName"`
}

// MetaPosition represents a player position as returned by the GET /positions endpoint.
type MetaPosition struct {
	// ShortName is the short display name (e.g., "Pitcher", "1st Base").
	ShortName string `json:"shortName"`
	// FullName is the full display name (e.g., "Pitcher", "First Base").
	FullName string `json:"fullName"`
	// Abbrev is the standard abbreviation (e.g., "P", "C", "1B").
	Abbrev string `json:"abbrev"`
	// Code is the numeric code as a string (e.g., "1" for Pitcher).
	Code string `json:"code"`
	// Type is the position category (e.g., "Pitcher", "Infielder", "Outfielder").
	Type string `json:"type"`
	// FormalName is the formal name (e.g., "First Baseman").
	FormalName string `json:"formalName"`
	// DisplayName is the display name.
	DisplayName string `json:"displayName"`
	// Pitcher indicates this is a pitching position.
	Pitcher bool `json:"pitcher"`
	// GamePosition indicates this is an on-field game position.
	GamePosition bool `json:"gamePosition"`
	// Fielder indicates this is a fielding position.
	Fielder bool `json:"fielder"`
	// Outfield indicates this is an outfield position.
	Outfield bool `json:"outfield"`
}

// MetaSituationCode represents a situation/split code as returned by the
// GET /situationCodes endpoint.
type MetaSituationCode struct {
	// Code is the situation code (e.g., "h" for home games).
	Code string `json:"code"`
	// SortOrder is the display sort order.
	SortOrder int `json:"sortOrder"`
	// NavigationMenu is the menu category (e.g., "Game", "Count", "Base/Out").
	NavigationMenu string `json:"navigationMenu"`
	// Description is the human-readable description.
	Description string `json:"description"`
	// Team indicates applicability to team stats.
	Team bool `json:"team"`
	// Batting indicates applicability to batting stats.
	Batting bool `json:"batting"`
	// Fielding indicates applicability to fielding stats.
	Fielding bool `json:"fielding"`
	// Pitching indicates applicability to pitching stats.
	Pitching bool `json:"pitching"`
}

// MetaEventType represents an in-game event type as returned by the
// GET /eventTypes endpoint.
type MetaEventType struct {
	// Code is the event code (e.g., "single", "strikeout", "pickoff_1b").
	Code string `json:"code"`
	// Description is the human-readable description.
	Description string `json:"description"`
	// PlateAppearance indicates this is a plate appearance result.
	PlateAppearance bool `json:"plateAppearance"`
	// Hit indicates this is a hit.
	Hit bool `json:"hit"`
	// BaseRunningEvent indicates this is a baserunning event.
	BaseRunningEvent bool `json:"baseRunningEvent"`
}

// MetaRosterType represents a roster type as returned by the GET /rosterTypes endpoint.
type MetaRosterType struct {
	// Description is the roster type description.
	Description string `json:"description"`
	// LookupName is the lookup key (e.g., "40man", "active").
	LookupName string `json:"lookupName"`
	// Parameter is the API parameter value (e.g., "40Man", "active").
	Parameter string `json:"parameter"`
}

// MetaStandingsType represents a standings type as returned by the
// GET /standingsTypes endpoint.
type MetaStandingsType struct {
	// Name is the standings type name.
	Name string `json:"name"`
	// Description is the human-readable description.
	Description string `json:"description"`
}

// MetaLeagueLeaderType represents a league leader category as returned by the
// GET /leagueLeaderTypes endpoint.
type MetaLeagueLeaderType struct {
	// DisplayName is the leader category name (e.g., "homeRuns", "earnedRunAverage").
	DisplayName string `json:"displayName"`
}

// MetaBaseballStat represents a baseball statistic as returned by the
// GET /baseballStats endpoint.
type MetaBaseballStat struct {
	// Name is the stat name (e.g., "homeRuns", "era").
	Name string `json:"name"`
	// LookupParam is the short parameter code (e.g., "hr", "era").
	LookupParam string `json:"lookupParam"`
	// IsCounting indicates whether this is a counting stat (vs. rate/average).
	IsCounting bool `json:"isCounting"`
	// Label is the display label.
	Label string `json:"label"`
	// StatGroups lists which stat groups this belongs to.
	StatGroups []StatDisplayType `json:"statGroups"`
	// OrgTypes lists applicable organization types.
	OrgTypes []StatDisplayType `json:"orgTypes"`
	// HighLowTypes lists applicable high/low query types.
	HighLowTypes []StatDisplayType `json:"highLowTypes"`
	// StreakLevels lists applicable streak query levels.
	StreakLevels []StatDisplayType `json:"streakLevels"`
}

// MetaMetric represents a Statcast/tracking metric as returned by the
// GET /metrics endpoint.
type MetaMetric struct {
	// Name is the metric name (e.g., "launchSpeed", "releaseSpinRate").
	Name string `json:"name"`
	// MetricID is the numeric metric identifier.
	MetricID int `json:"metricId"`
}

// MetaPitchCode represents a pitch result code as returned by the
// GET /pitchCodes endpoint.
type MetaPitchCode struct {
	// Code is the single-letter code (e.g., "C" for called strike).
	Code string `json:"code"`
	// Description is the full description (e.g., "Strike - Called").
	Description string `json:"description"`
	// SwingStatus indicates a swing was involved.
	SwingStatus bool `json:"swingStatus"`
	// SwingMissStatus indicates a swing-and-miss.
	SwingMissStatus bool `json:"swingMissStatus"`
	// SwingContactStatus indicates a swing with contact.
	SwingContactStatus bool `json:"swingContactStatus"`
	// SortOrder is the display sort order.
	SortOrder int `json:"sortOrder"`
	// StrikeStatus indicates this counts as a strike.
	StrikeStatus bool `json:"strikeStatus"`
	// BallStatus indicates this counts as a ball.
	BallStatus bool `json:"ballStatus"`
	// PitchStatus indicates this counts as a pitch.
	PitchStatus bool `json:"pitchStatus"`
	// PitchResultText is the short result text.
	PitchResultText string `json:"pitchResultText"`
	// BuntAttemptStatus indicates a bunt attempt.
	BuntAttemptStatus bool `json:"buntAttemptStatus"`
	// ContactStatus indicates contact was made.
	ContactStatus bool `json:"contactStatus"`
}

// MetaRunnerDetailType represents a baserunning detail stat type as returned
// by the GET /runnerDetailTypes endpoint.
type MetaRunnerDetailType struct {
	// StatName is the stat name (e.g., "r_stolen_base", "r_force_out").
	StatName string `json:"statName"`
}

// MetaLanguage represents a supported language as returned by the
// GET /languages endpoint.
type MetaLanguage struct {
	// LanguageID is the numeric language identifier.
	LanguageID int `json:"languageId"`
	// LanguageCode is the ISO language code (e.g., "en", "es", "ja").
	LanguageCode string `json:"languageCode"`
	// Name is the language name.
	Name string `json:"name"`
	// Locale is the full locale string (e.g., "en_US", "es_ES").
	Locale string `json:"locale"`
}

// MetaPlatform represents a supported platform as returned by the
// GET /platforms endpoint.
type MetaPlatform struct {
	// PlatformCode is the platform code (e.g., "web", "ios").
	PlatformCode string `json:"platformCode"`
	// PlatformDescription is the human-readable description.
	PlatformDescription string `json:"platformDescription"`
}

// MetaJobType represents a job type as returned by the GET /jobTypes endpoint.
type MetaJobType struct {
	// Code is the job code (e.g., "UMPR").
	Code string `json:"code"`
	// Job is the job title (e.g., "Umpire").
	Job string `json:"job"`
	// SortOrder is the sort position.
	SortOrder int `json:"sortOrder"`
}

// MetaGameStatus represents a game status as returned by the
// GET /gameStatus endpoint.
type MetaGameStatus struct {
	// AbstractGameState is the high-level state ("Preview", "Live", "Final").
	AbstractGameState string `json:"abstractGameState"`
	// CodedGameState is the single-letter code.
	CodedGameState string `json:"codedGameState"`
	// DetailedState is the detailed description (e.g., "Scheduled", "In Progress").
	DetailedState string `json:"detailedState"`
	// StatusCode is the status code.
	StatusCode string `json:"statusCode"`
	// AbstractGameCode is the abstract code ("P", "L", "F").
	AbstractGameCode string `json:"abstractGameCode"`
}

// MetaFreeGameType represents a free game promotion type as returned by the
// GET /freeGameTypes endpoint.
type MetaFreeGameType struct {
	// FreeGameTypeCode is the type code.
	FreeGameTypeCode string `json:"freeGameTypeCode"`
	// FreeGameTypeText is the short text description.
	FreeGameTypeText string `json:"freeGameTypeText"`
	// FreeGameTypeDesc is the full description.
	FreeGameTypeDesc string `json:"freeGameTypeDesc"`
	// FreeGameTypeID is the numeric identifier.
	FreeGameTypeID int `json:"freeGameTypeId"`
}

// MetaViolationType represents a rule violation type as returned by the
// GET /violationTypes endpoint.
type MetaViolationType struct {
	// ViolationTypeDesc is the violation description.
	ViolationTypeDesc string `json:"violationTypeDesc"`
	// ViolationTypeCode is the violation code (e.g., "defensive_shift").
	ViolationTypeCode string `json:"violationTypeCode"`
	// EventType is the parent event type.
	EventType string `json:"eventType"`
	// EventTypeCode is the parent event type code.
	EventTypeCode string `json:"eventTypeCode"`
	// ParentID is the parent violation ID, if any.
	ParentID *int `json:"parentId,omitempty"`
	// ViolatorCode identifies who is violated (e.g., "DEF" for defense).
	ViolatorCode string `json:"violatorCode"`
}

// MetaFielderDetailType represents a fielding detail stat type as returned by
// the GET /fielderDetailTypes endpoint.
type MetaFielderDetailType struct {
	// StatName is the stat name (e.g., "f_assist").
	StatName string `json:"statName"`
	// Code is the short code (e.g., "A").
	Code string `json:"code"`
	// Names lists alternative names (e.g., ["assist"]).
	Names []string `json:"names"`
	// Chance indicates this counts as a fielding chance.
	Chance bool `json:"chance"`
	// Error indicates this counts as an error.
	Error bool `json:"error"`
}

// MetaLogicalEvent represents a logical event code for game feeds as returned
// by the GET /logicalEvents endpoint.
type MetaLogicalEvent struct {
	// Code is the event code (e.g., "sceneStateUpdate").
	Code string `json:"code"`
}
