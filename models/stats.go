package models

// LeagueStatsResponse is the response from the /stats endpoint, containing one
// StatContainer per stat type/group combination requested.
type LeagueStatsResponse struct {
	// Stats contains one entry per stat type/group combination. For example,
	// requesting stats=season,sabermetrics&group=hitting,pitching returns 4 entries.
	Stats []StatContainer `json:"stats"`
}

// StatContainer wraps a set of stat splits for a given type and group.
type StatContainer struct {
	// Type identifies the stat type (e.g., "season", "career", "sabermetrics").
	Type StatDisplayType `json:"type"`
	// Group identifies the stat group (e.g., "hitting", "pitching", "fielding").
	Group StatDisplayType `json:"group"`
	// TotalSplits is the total number of qualifying players/entries.
	TotalSplits int `json:"totalSplits"`
	// Exemptions is present in every response but always empty in practice.
	Exemptions []any `json:"exemptions"`
	// Splits contains the stat records, one per qualifying player.
	Splits []LeagueStatSplit `json:"splits"`
	// SplitsTiedWithOffset lists players tied at the pagination offset boundary.
	SplitsTiedWithOffset []LeagueStatSplit `json:"splitsTiedWithOffset"`
	// SplitsTiedWithLimit lists players tied at the pagination limit boundary.
	SplitsTiedWithLimit []LeagueStatSplit `json:"splitsTiedWithLimit"`
	// PlayerPool is the player pool used (e.g., "QUALIFIED", "ALL", "ROOKIES").
	PlayerPool *string `json:"playerPool,omitempty"`
}

// LeagueStatSplit represents a single player's stats within a league-wide
// stat query. The Stat field uses map[string]any because the fields vary
// significantly by stat group (hitting ~34 fields, pitching ~62, fielding ~16)
// and type (season vs advanced vs sabermetrics).
type LeagueStatSplit struct {
	// Season is the season year (e.g., "2025"). Absent for career stat types.
	Season *string `json:"season,omitempty"`
	// Stat contains the raw stat fields as a flexible key-value map.
	Stat map[string]any `json:"stat,omitempty"`
	// Team is the player's team. Absent for projected stat types.
	Team *TeamReference `json:"team,omitempty"`
	// Player is the player this split belongs to.
	Player PersonReference `json:"player"`
	// League is the league context. Absent for projected stat types.
	League *LeagueReference `json:"league,omitempty"`
	// Sport is the sport context.
	Sport *SportReference `json:"sport,omitempty"`
	// NumTeams is the number of teams the player played for in this split.
	NumTeams *int `json:"numTeams,omitempty"`
	// Rank is the player's rank within the result set.
	Rank *int `json:"rank,omitempty"`
	// Position is the player's fielding position.
	Position *Position `json:"position,omitempty"`
	// GameType is the game type for this split (present on outsAboveAverage).
	GameType *AttendanceGameType `json:"gameType,omitempty"`
}

// LeadersResponse is the response from the /stats/leaders endpoint.
type LeadersResponse struct {
	// LeagueLeaders contains one entry per leader category/stat group combination.
	LeagueLeaders []LeaderCategory `json:"leagueLeaders"`
}

// LeaderCategory represents a leaderboard for a single statistical category
// within a stat group.
type LeaderCategory struct {
	// LeaderCategory is the category name (e.g., "homeRuns", "battingAverage").
	LeaderCategory string `json:"leaderCategory"`
	// Season is the season year. Absent when season was not specified in the request.
	Season *string `json:"season,omitempty"`
	// GameType is the game type filter (e.g., {id: "R", description: "Regular Season"}).
	GameType *LeaderGameType `json:"gameType,omitempty"`
	// Leaders contains the ranked leader entries.
	Leaders []LeaderEntry `json:"leaders"`
	// StatGroup is the stat group for this leaderboard (e.g., "hitting", "pitching").
	StatGroup string `json:"statGroup"`
	// TotalSplits is the total number of qualifying players.
	TotalSplits int `json:"totalSplits"`
}

// LeaderGameType represents the game type in leader responses. Uses "id" and
// "description" keys (same pattern as AttendanceGameType).
type LeaderGameType struct {
	// ID is the game type identifier (e.g., "R", "P", "W").
	ID string `json:"id"`
	// Description is the human-readable name (e.g., "Regular Season").
	Description string `json:"description"`
}

// LeaderEntry represents a single player on a leaderboard.
type LeaderEntry struct {
	// Rank is the ranking position. Tied players share the same rank.
	Rank int `json:"rank"`
	// Value is the stat value as a string. Even counting stats are strings
	// (e.g., "60" for home runs, ".331" for batting average).
	Value string `json:"value"`
	// Team is the player's team.
	Team TeamReference `json:"team"`
	// League is the league context.
	League LeagueReference `json:"league"`
	// Person is the player.
	Person PersonReference `json:"person"`
	// Sport is the sport context.
	Sport SportReference `json:"sport"`
	// Season is the season year.
	Season *string `json:"season,omitempty"`
	// NumTeams is the number of teams the player played for.
	NumTeams int `json:"numTeams"`
}

// StreakTypesResponse is the response from the /streaks/types endpoint,
// describing the parameter options for streak queries.
type StreakTypesResponse struct {
	// StreakLevel lists valid streak level values (e.g., "SEASON", "GAME").
	StreakLevel []string `json:"streakLevel"`
	// StreakSpan lists valid streak span values (e.g., "CAREER", "SEASON").
	StreakSpan []string `json:"streakSpan"`
	// StreakOrg lists valid streak org values (e.g., "PLAYER", "TEAM").
	StreakOrg []string `json:"streakOrg"`
	// StreakStat lists the available streak statistics with their metadata.
	StreakStat []StreakStatType `json:"streakStat"`
}

// StreakStatType describes a single streak statistic and its applicable
// contexts (org types, streak levels, stat groups).
type StreakStatType struct {
	// Name is the internal name (e.g., "at_bats").
	Name string `json:"name"`
	// LookupParam is the API parameter name (e.g., "atBats").
	LookupParam string `json:"lookupParam"`
	// IsCounting indicates whether this is a counting stat.
	IsCounting bool `json:"isCounting"`
	// Label is the human-readable label (e.g., "At Bats").
	Label string `json:"label"`
	// StatGroups lists the stat groups this streak stat belongs to.
	StatGroups []StatDisplayType `json:"statGroups"`
	// OrgTypes lists valid org types for this stat (e.g., ["PLAYER"]).
	OrgTypes []string `json:"orgTypes"`
	// HighLowTypes lists valid high/low types (often empty).
	HighLowTypes []string `json:"highLowTypes"`
	// StreakLevels lists valid streak levels for this stat.
	StreakLevels []string `json:"streakLevels"`
}
