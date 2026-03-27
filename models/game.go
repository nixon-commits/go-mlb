package models

// Linescore represents the inning-by-inning scoring summary for a game,
// including current game state and defensive/offensive lineup positions.
// Returned by GET /api/v1/game/{gamePk}/linescore and embedded in the
// live feed at liveData.linescore.
type Linescore struct {
	CurrentInning        *int              `json:"currentInning,omitempty"`
	CurrentInningOrdinal *string           `json:"currentInningOrdinal,omitempty"`
	InningState          *string           `json:"inningState,omitempty"`
	InningHalf           *string           `json:"inningHalf,omitempty"`
	IsTopInning          *bool             `json:"isTopInning,omitempty"`
	ScheduledInnings     *int              `json:"scheduledInnings,omitempty"`
	Innings              []LinescoreInning `json:"innings,omitempty"`
	Teams                LinescoreTeams    `json:"teams"`
	Defense              *LinescoreHalf    `json:"defense,omitempty"`
	Offense              *LinescoreHalf    `json:"offense,omitempty"`
	Balls                *int              `json:"balls,omitempty"`
	Strikes              *int              `json:"strikes,omitempty"`
	Outs                 *int              `json:"outs,omitempty"`
}

// LinescoreInning represents one inning's scoring for both teams.
type LinescoreInning struct {
	Num        int                 `json:"num"`
	OrdinalNum string              `json:"ordinalNum"`
	Home       LinescoreInningTeam `json:"home"`
	Away       LinescoreInningTeam `json:"away"`
}

// LinescoreInningTeam represents one team's scoring in a single inning half.
// Runs is a pointer because the home team's bottom-half runs key is absent
// (not zero) when they don't bat (e.g., bottom of the 9th in a home win).
type LinescoreInningTeam struct {
	Runs       *int `json:"runs,omitempty"`
	Hits       *int `json:"hits,omitempty"`
	Errors     *int `json:"errors,omitempty"`
	LeftOnBase *int `json:"leftOnBase,omitempty"`
}

// LinescoreTeams holds the game totals for both teams.
type LinescoreTeams struct {
	Home *LinescoreTeamTotal `json:"home,omitempty"`
	Away *LinescoreTeamTotal `json:"away,omitempty"`
}

// LinescoreTeamTotal represents a team's aggregate game totals in the linescore.
// IsWinner is only present for completed games.
type LinescoreTeamTotal struct {
	Runs       *int  `json:"runs,omitempty"`
	Hits       *int  `json:"hits,omitempty"`
	Errors     *int  `json:"errors,omitempty"`
	LeftOnBase *int  `json:"leftOnBase,omitempty"`
	IsWinner   *bool `json:"isWinner,omitempty"`
}

// LinescoreHalf represents one side's lineup context in a linescore. Used for
// both defense and offense objects. Defense populates fielding positions
// (Catcher through Right); offense populates runner positions (First, Second,
// Third) only when runners are on base during live games. Both sides populate
// Batter, OnDeck, InHole, Pitcher, BattingOrder, and Team.
type LinescoreHalf struct {
	// Fielding positions (defense) / runner positions (offense).
	// For defense: the fielders at each position.
	// For offense: First/Second/Third are baserunners (present only when occupied).
	Pitcher   *PersonReference `json:"pitcher,omitempty"`
	Catcher   *PersonReference `json:"catcher,omitempty"`
	First     *PersonReference `json:"first,omitempty"`
	Second    *PersonReference `json:"second,omitempty"`
	Third     *PersonReference `json:"third,omitempty"`
	Shortstop *PersonReference `json:"shortstop,omitempty"`
	Left      *PersonReference `json:"left,omitempty"`
	Center    *PersonReference `json:"center,omitempty"`
	Right     *PersonReference `json:"right,omitempty"`

	// Batting lineup context.
	Batter       *PersonReference `json:"batter,omitempty"`
	OnDeck       *PersonReference `json:"onDeck,omitempty"`
	InHole       *PersonReference `json:"inHole,omitempty"`
	BattingOrder *int             `json:"battingOrder,omitempty"`
	Team         *TeamReference   `json:"team,omitempty"`
}
