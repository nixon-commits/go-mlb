package models

// Season represents the date boundaries and metadata for a single baseball
// season. Fields vary by sport level and era — most date fields are optional
// because historical and minor-league seasons lack them.
type Season struct {
	// SeasonID is the season year as a string (e.g., "2024").
	SeasonID string `json:"seasonId"`
	// HasWildcard indicates whether the season includes wild card playoff spots.
	// First true for MLB in 1994.
	HasWildcard bool `json:"hasWildcard"`
	// PreSeasonStartDate is the start of the pre-season period (typically Jan 1
	// for modern seasons). Always present for MLB.
	PreSeasonStartDate *string `json:"preSeasonStartDate,omitempty"`
	// PreSeasonEndDate is the end of the pre-season period. Present from 2006
	// for MLB.
	PreSeasonEndDate *string `json:"preSeasonEndDate,omitempty"`
	// SeasonStartDate is the start of the overall season (includes spring
	// training if applicable).
	SeasonStartDate *string `json:"seasonStartDate,omitempty"`
	// SpringStartDate is the start of spring training. Present from 2006 for MLB.
	SpringStartDate *string `json:"springStartDate,omitempty"`
	// SpringEndDate is the end of spring training. Present from 2006 for MLB.
	SpringEndDate *string `json:"springEndDate,omitempty"`
	// RegularSeasonStartDate is Opening Day.
	RegularSeasonStartDate *string `json:"regularSeasonStartDate,omitempty"`
	// LastDate1stHalf is the last day of the first half. Present from 1933 for MLB.
	LastDate1stHalf *string `json:"lastDate1stHalf,omitempty"`
	// AllStarDate is the date of the All-Star Game. Present from 1933 for MLB.
	AllStarDate *string `json:"allStarDate,omitempty"`
	// FirstDate2ndHalf is the first day of the second half. Present from 1933
	// for MLB.
	FirstDate2ndHalf *string `json:"firstDate2ndHalf,omitempty"`
	// RegularSeasonEndDate is the last day of the regular season.
	RegularSeasonEndDate *string `json:"regularSeasonEndDate,omitempty"`
	// PostSeasonStartDate is the start of the postseason. Present from 1903 for
	// MLB.
	PostSeasonStartDate *string `json:"postSeasonStartDate,omitempty"`
	// PostSeasonEndDate is the end of the postseason. Present from 1903 for MLB.
	PostSeasonEndDate *string `json:"postSeasonEndDate,omitempty"`
	// SeasonEndDate is the end of the entire season (postseason end or regular
	// season end).
	SeasonEndDate *string `json:"seasonEndDate,omitempty"`
	// OffseasonStartDate is the start of the offseason. Note the lowercase 's'
	// in "season" — this matches the API's inconsistent casing.
	OffseasonStartDate *string `json:"offseasonStartDate,omitempty"`
	// OffSeasonEndDate is the end of the offseason. Note the uppercase 'S' in
	// "Season" — this matches the API's inconsistent casing.
	OffSeasonEndDate *string `json:"offSeasonEndDate,omitempty"`
	// SeasonLevelGamedayType is a single-character code indicating the data
	// quality level available at the season level (e.g., "P" for Premium/Statcast).
	SeasonLevelGamedayType *string `json:"seasonLevelGamedayType,omitempty"`
	// GameLevelGamedayType is a single-character code indicating the data
	// quality level available at the game level.
	GameLevelGamedayType *string `json:"gameLevelGamedayType,omitempty"`
	// QualifierPlateAppearances is the PA per team game threshold for the
	// batting title (3.1 for MLB). Omitted when queried via divisionId only.
	QualifierPlateAppearances *float64 `json:"qualifierPlateAppearances,omitempty"`
	// QualifierOutsPitched is the outs pitched per team game threshold for the
	// ERA title (3.0 for MLB). Omitted when queried via divisionId only.
	QualifierOutsPitched *float64 `json:"qualifierOutsPitched,omitempty"`
}

// SeasonsResponse is the top-level response wrapper for season endpoints.
type SeasonsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Seasons contains the list of seasons returned by the API.
	Seasons []Season `json:"seasons"`
}
