package models

// HighLowStatType describes an available stat type for high/low queries.
// Returned by GET /api/v1/highLow/types as a bare JSON array.
type HighLowStatType struct {
	// Name is the internal snake_case name (e.g., "at_bats", "home_runs").
	Name string `json:"name"`
	// LookupParam is the value to pass as sortStat (e.g., "atBats", "homeRuns").
	LookupParam string `json:"lookupParam"`
	// IsCounting indicates whether this is a counting stat.
	IsCounting bool `json:"isCounting"`
	// Label is the human-readable display label (e.g., "At bats", "Home runs").
	Label string `json:"label"`
	// StatGroups lists which stat groups this type applies to (hitting, pitching, etc.).
	StatGroups []StatDisplayType `json:"statGroups"`
	// OrgTypes lists organization types this stat applies to (e.g., "PLAYER", "TEAM").
	OrgTypes []string `json:"orgTypes"`
	// HighLowTypes lists which highLowType path values support this stat.
	// An empty array means the stat is broken/unsupported.
	HighLowTypes []string `json:"highLowTypes"`
	// StreakLevels lists streak levels. Always empty in current data.
	StreakLevels []string `json:"streakLevels"`
}

// HighLowResponse is the top-level response wrapper for the high/low endpoint.
type HighLowResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// HighLowResults contains the ranked result groups.
	HighLowResults []HighLowResult `json:"highLowResults"`
}

// HighLowResult represents one result group in a high/low query. The API
// returns separate groups by stat group, season, sortStat, and combinedStats.
type HighLowResult struct {
	// Group identifies the stat group (e.g., hitting, pitching).
	Group StatDisplayType `json:"group"`
	// TotalSplits is the total number of ranked entries, not just those returned.
	TotalSplits int `json:"totalSplits"`
	// Exemptions is reserved by the API but always empty.
	Exemptions []HighLowSplit `json:"exemptions"`
	// Splits contains the ranked entries, limited by the limit parameter.
	Splits []HighLowSplit `json:"splits"`
	// SplitsTiedWithOffset contains entries tied at the offset boundary.
	SplitsTiedWithOffset []HighLowSplit `json:"splitsTiedWithOffset"`
	// SplitsTiedWithLimit contains entries tied with the last returned split
	// but excluded by the limit. Important for transparency about ties.
	SplitsTiedWithLimit []HighLowSplit `json:"splitsTiedWithLimit"`
	// Season is the season this result covers.
	Season string `json:"season"`
	// GameType describes the game type filter applied.
	GameType *HighLowGameType `json:"gameType,omitempty"`
	// SortStat is the full stat type definition used for ranking.
	SortStat *HighLowStatType `json:"sortStat,omitempty"`
	// CombinedStats is true for combined game totals (team type only),
	// false for individual entity stats.
	CombinedStats bool `json:"combinedStats"`
}

// HighLowGameType represents a game type in high/low results.
type HighLowGameType struct {
	// ID is the game type code (e.g., "R" for Regular Season).
	ID string `json:"id"`
	// Description is the human-readable label (e.g., "Regular Season").
	Description string `json:"description"`
}

// HighLowSplit represents a single ranked entry in a high/low result.
// Fields are populated based on the highLowType (player, team, game):
//   - Player type: Player, Team, Opponent are populated.
//   - Team type (combinedStats=false): Team, Opponent are populated.
//   - Team type (combinedStats=true): HomeTeam, AwayTeam are populated.
//   - Game type: HomeTeam, AwayTeam are populated.
type HighLowSplit struct {
	// Season is the season year as a string.
	Season string `json:"season"`
	// Stat holds the stat value(s), keyed by stat name (e.g., {"hits": 6}).
	// Values may be int, float64, or string depending on the stat.
	Stat map[string]any `json:"stat"`
	// Rank is the position in the results. Ties share the same rank.
	Rank *int `json:"rank,omitempty"`
	// Date is the game date (YYYY-MM-DD).
	Date *string `json:"date,omitempty"`
	// GameType is the game type code (e.g., "R"). Present on player-type splits.
	GameType *string `json:"gameType,omitempty"`
	// IsHome indicates whether the entity's team was the home team.
	IsHome *bool `json:"isHome,omitempty"`
	// GameInnings is the number of innings in the game.
	GameInnings *int `json:"gameInnings,omitempty"`

	// Player is populated for player-type high/low queries.
	Player *HighLowPerson `json:"player,omitempty"`
	// Team is populated for player-type and team-type (non-combined) queries.
	Team *TeamReference `json:"team,omitempty"`
	// Opponent is the opposing team. Populated for player and team (non-combined) queries.
	Opponent *TeamReference `json:"opponent,omitempty"`
	// HomeTeam is populated for combined-stats (team type) and game-type queries.
	HomeTeam *TeamReference `json:"homeTeam,omitempty"`
	// AwayTeam is populated for combined-stats (team type) and game-type queries.
	AwayTeam *TeamReference `json:"awayTeam,omitempty"`

	// Game contains game metadata for this split.
	Game *HighLowGame `json:"game,omitempty"`
}

// HighLowPerson represents a player in a high/low split entry.
type HighLowPerson struct {
	ID        int    `json:"id"`
	FullName  string `json:"fullName"`
	Link      string `json:"link"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

// HighLowGame represents game metadata in a high/low split entry.
type HighLowGame struct {
	GamePk     int             `json:"gamePk"`
	Link       string          `json:"link"`
	Content    *HighLowContent `json:"content,omitempty"`
	GameNumber *int            `json:"gameNumber,omitempty"`
	DayNight   *string         `json:"dayNight,omitempty"`
}

// HighLowContent holds a content link for a high/low game reference.
type HighLowContent struct {
	Link string `json:"link"`
}
