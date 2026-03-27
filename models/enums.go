// Package models defines the response types for the MLB Stats API.
//
// Types are organized by endpoint group, with shared types that appear
// across multiple endpoints defined in common.go. Enum types shared across
// multiple endpoint groups live in enums.go.
package models

// GameType represents the type of a baseball game.
type GameType string

const (
	GameTypeRegularSeason      GameType = "R"
	GameTypeSpringTraining     GameType = "S"
	GameTypePostseason         GameType = "P"
	GameTypeDivisionSeries     GameType = "D"
	GameTypeLeagueChampionship GameType = "L"
	GameTypeWorldSeries        GameType = "W"
	GameTypeWildCard           GameType = "F"
	GameTypeAllStar            GameType = "A"
)

// StatType represents the type of statistical query to run.
type StatType string

const (
	StatTypeSeason              StatType = "season"
	StatTypeSeasonAdvanced      StatType = "seasonAdvanced"
	StatTypeCareer              StatType = "career"
	StatTypeCareerAdvanced      StatType = "careerAdvanced"
	StatTypeGameLog             StatType = "gameLog"
	StatTypeYearByYear          StatType = "yearByYear"
	StatTypeYearByYearAdvanced  StatType = "yearByYearAdvanced"
	StatTypeByDateRange         StatType = "byDateRange"
	StatTypeByDateRangeAdvanced StatType = "byDateRangeAdvanced"
	StatTypeStatSplits          StatType = "statSplits"
	StatTypeStatSplitsAdvanced  StatType = "statSplitsAdvanced"
	StatTypeVsTeam              StatType = "vsTeam"
	StatTypeVsTeamTotal         StatType = "vsTeamTotal"
	StatTypeVsTeam5Y            StatType = "vsTeam5Y"
	StatTypeSabermetrics        StatType = "sabermetrics"
)

// StatGroup represents the group of statistics (hitting, pitching, or fielding).
type StatGroup string

const (
	StatGroupHitting  StatGroup = "hitting"
	StatGroupPitching StatGroup = "pitching"
	StatGroupFielding StatGroup = "fielding"
)
