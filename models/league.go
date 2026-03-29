package models

// League represents a baseball league tracked by the MLB Stats API, including
// MLB leagues (AL, NL), spring training leagues, minor leagues, and historical
// leagues like the Negro Leagues.
type League struct {
	// ID is the unique league identifier (e.g., 103 for AL, 104 for NL).
	ID int `json:"id"`
	// Name is the full league name (e.g., "American League").
	Name string `json:"name"`
	// Link is the API path for this league resource.
	Link string `json:"link"`
	// Abbreviation is the short abbreviation (e.g., "AL", "NL").
	Abbreviation string `json:"abbreviation"`
	// NameShort is the shortened display name (e.g., "American", "National").
	NameShort string `json:"nameShort"`
	// SeasonState is the current state of the season (e.g., "inseason", "offseason").
	SeasonState *string `json:"seasonState,omitempty"`
	// HasWildCard indicates whether the league uses a wild card format.
	HasWildCard bool `json:"hasWildCard"`
	// HasSplitSeason indicates whether the season is split (historical formats).
	HasSplitSeason bool `json:"hasSplitSeason"`
	// NumGames is the number of regular season games (e.g., 162, or 60 in 2020).
	NumGames int `json:"numGames"`
	// HasPlayoffPoints indicates whether playoff points are used.
	HasPlayoffPoints bool `json:"hasPlayoffPoints"`
	// NumTeams is the number of teams in the league.
	NumTeams int `json:"numTeams"`
	// NumWildcardTeams is the number of wild card teams. May be absent for
	// leagues without a wild card.
	NumWildcardTeams *int `json:"numWildcardTeams,omitempty"`
	// SeasonDateInfo contains the detailed season date breakdown.
	SeasonDateInfo *SeasonDateInfo `json:"seasonDateInfo,omitempty"`
	// Season is the season year as a string.
	Season string `json:"season"`
	// OrgCode is the organization code (e.g., "AL", "NL").
	OrgCode string `json:"orgCode"`
	// ConferencesInUse indicates whether conferences are used in this league.
	ConferencesInUse bool `json:"conferencesInUse"`
	// DivisionsInUse indicates whether divisions are used (false for pre-division era).
	DivisionsInUse bool `json:"divisionsInUse"`
	// Sport is a reference to the parent sport/level.
	Sport *SportReference `json:"sport,omitempty"`
	// SortOrder is the display sort position.
	SortOrder int `json:"sortOrder"`
	// Active indicates whether the league is currently active.
	Active bool `json:"active"`
}

// SeasonDateInfo contains detailed date information for a league's season,
// including spring training, regular season, postseason, and offseason dates.
type SeasonDateInfo struct {
	SeasonID                 string   `json:"seasonId"`
	PreSeasonStartDate       *string  `json:"preSeasonStartDate,omitempty"`
	PreSeasonEndDate         *string  `json:"preSeasonEndDate,omitempty"`
	SeasonStartDate          *string  `json:"seasonStartDate,omitempty"`
	SpringStartDate          *string  `json:"springStartDate,omitempty"`
	SpringEndDate            *string  `json:"springEndDate,omitempty"`
	RegularSeasonStartDate   *string  `json:"regularSeasonStartDate,omitempty"`
	LastDate1stHalf          *string  `json:"lastDate1stHalf,omitempty"`
	AllStarDate              *string  `json:"allStarDate,omitempty"`
	FirstDate2ndHalf         *string  `json:"firstDate2ndHalf,omitempty"`
	RegularSeasonEndDate     *string  `json:"regularSeasonEndDate,omitempty"`
	PostSeasonStartDate      *string  `json:"postSeasonStartDate,omitempty"`
	PostSeasonEndDate        *string  `json:"postSeasonEndDate,omitempty"`
	SeasonEndDate            *string  `json:"seasonEndDate,omitempty"`
	OffseasonStartDate       *string  `json:"offseasonStartDate,omitempty"`
	OffSeasonEndDate         *string  `json:"offSeasonEndDate,omitempty"`
	SeasonLevelGamedayType   *string  `json:"seasonLevelGamedayType,omitempty"`
	GameLevelGamedayType     *string  `json:"gameLevelGamedayType,omitempty"`
	QualifierPlateAppearances *float64 `json:"qualifierPlateAppearances,omitempty"`
	QualifierOutsPitched     *float64 `json:"qualifierOutsPitched,omitempty"`
}

// LeaguesResponse is the top-level response wrapper for league endpoints.
type LeaguesResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Leagues contains the list of leagues returned by the API.
	Leagues []League `json:"leagues"`
}
