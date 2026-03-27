package models

// StandingsType represents the type of standings view to retrieve.
type StandingsType string

const (
	// StandingsTypeRegularSeason is the default regular season standings grouped by division.
	StandingsTypeRegularSeason StandingsType = "regularSeason"
	// StandingsTypeWildCard shows wild card standings, excluding division winners.
	StandingsTypeWildCard StandingsType = "wildCard"
	// StandingsTypeDivisionLeaders shows only division leaders (1 team per division).
	StandingsTypeDivisionLeaders StandingsType = "divisionLeaders"
	// StandingsTypeWildCardWithLeaders shows combined wild card and division leader standings.
	StandingsTypeWildCardWithLeaders StandingsType = "wildCardWithLeaders"
	// StandingsTypeFirstHalf shows first half standings (split-season leagues only).
	StandingsTypeFirstHalf StandingsType = "firstHalf"
	// StandingsTypeSecondHalf shows second half standings (split-season leagues only).
	StandingsTypeSecondHalf StandingsType = "secondHalf"
	// StandingsTypeCurrentHalf shows current half or full season standings.
	StandingsTypeCurrentHalf StandingsType = "currentHalf"
	// StandingsTypeSpringTraining shows spring training standings.
	StandingsTypeSpringTraining StandingsType = "springTraining"
	// StandingsTypePostseason shows postseason standings.
	StandingsTypePostseason StandingsType = "postseason"
	// StandingsTypeByDivision shows standings grouped by division.
	StandingsTypeByDivision StandingsType = "byDivision"
	// StandingsTypeByLeague shows standings grouped by league.
	StandingsTypeByLeague StandingsType = "byLeague"
	// StandingsTypeByConference shows standings grouped by conference.
	StandingsTypeByConference StandingsType = "byConference"
	// StandingsTypeByOrganization shows standings grouped by parent organization.
	StandingsTypeByOrganization StandingsType = "byOrganization"
)

// StandingsResponse is the response from the standings endpoint, grouping team
// records by division, league, or organization depending on the standings type.
// Unlike simpler endpoints, this preserves the grouped structure because the
// grouping is meaningful — callers need to know which division/league each set
// of team records belongs to.
type StandingsResponse struct {
	// Records contains one entry per division, league, or organization grouping.
	Records []StandingsRecord `json:"records"`
}

// StandingsRecord groups team standings by division, league, or organization.
type StandingsRecord struct {
	// StandingsType is the type of standings view (e.g., "regularSeason", "wildCard").
	StandingsType string `json:"standingsType"`
	// League is the league this record group belongs to.
	League LeagueReference `json:"league"`
	// Division is the division this record group belongs to. Absent for
	// byOrganization and sometimes springTraining standings.
	Division *DivisionReference `json:"division,omitempty"`
	// Sport is the sport this record group belongs to. Absent for wildCard
	// and byOrganization standings.
	Sport *SportReference `json:"sport,omitempty"`
	// Organization is the parent organization for byOrganization standings only.
	Organization *TeamReference `json:"organization,omitempty"`
	// LastUpdated is the ISO 8601 timestamp when this record was last updated.
	LastUpdated string `json:"lastUpdated"`
	// TeamRecords contains the individual team standings entries.
	TeamRecords []TeamStandingsRecord `json:"teamRecords"`
}

// TeamStandingsRecord contains comprehensive standings data for a single team.
type TeamStandingsRecord struct {
	// Team is the team this record belongs to.
	Team TeamReference `json:"team"`
	// Season is the season year as a string (e.g., "2024").
	Season string `json:"season"`
	// Streak is the team's current winning or losing streak.
	Streak Streak `json:"streak"`
	// ClinchIndicator is a single letter indicating what the team has clinched:
	// "z" (best record in league), "y" (division), "x" (playoff), "w" (wild card).
	// Absent when the team has not clinched.
	ClinchIndicator *string `json:"clinchIndicator,omitempty"`
	// Clinched indicates whether the team has clinched any postseason berth.
	Clinched bool `json:"clinched"`
	// DivisionChamp indicates whether the team won the division.
	DivisionChamp bool `json:"divisionChamp"`
	// DivisionLeader indicates whether the team currently leads the division.
	DivisionLeader bool `json:"divisionLeader"`
	// HasWildcard indicates whether the team's league has a wild card.
	HasWildcard bool `json:"hasWildcard"`
	// DivisionRank is the team's rank within its division (as a string).
	DivisionRank string `json:"divisionRank"`
	// LeagueRank is the team's rank within its league (as a string).
	LeagueRank string `json:"leagueRank"`
	// SportRank is the team's rank across all of MLB (as a string).
	SportRank string `json:"sportRank"`
	// WildCardRank is the team's wild card rank. Only present for wildCard standings type.
	WildCardRank *string `json:"wildCardRank,omitempty"`
	// GamesPlayed is the total number of games played.
	GamesPlayed int `json:"gamesPlayed"`
	// GamesBack is games behind the division leader. "-" if in first place.
	GamesBack string `json:"gamesBack"`
	// WildCardGamesBack is games behind the last wild card spot.
	// "-" if in position, "+N" if ahead of cutline.
	WildCardGamesBack string `json:"wildCardGamesBack"`
	// LeagueGamesBack is games behind the league leader. "-" if leading.
	LeagueGamesBack string `json:"leagueGamesBack"`
	// SportGamesBack is games behind the MLB leader. "-" if leading.
	SportGamesBack string `json:"sportGamesBack"`
	// SpringLeagueGamesBack is spring league games back.
	SpringLeagueGamesBack string `json:"springLeagueGamesBack"`
	// DivisionGamesBack is games behind the division leader.
	DivisionGamesBack string `json:"divisionGamesBack"`
	// ConferenceGamesBack is conference games back.
	ConferenceGamesBack string `json:"conferenceGamesBack"`
	// LeagueRecord is the team's overall win-loss-tie record with winning percentage.
	LeagueRecord WinLossRecord `json:"leagueRecord"`
	// Wins is the total wins (same as LeagueRecord.Wins).
	Wins int `json:"wins"`
	// Losses is the total losses (same as LeagueRecord.Losses).
	Losses int `json:"losses"`
	// WinningPercentage is the winning percentage as a string (e.g., ".580").
	WinningPercentage string `json:"winningPercentage"`
	// RunsScored is the total runs scored.
	RunsScored int `json:"runsScored"`
	// RunsAllowed is the total runs allowed.
	RunsAllowed int `json:"runsAllowed"`
	// RunDifferential is runsScored minus runsAllowed.
	RunDifferential int `json:"runDifferential"`
	// MagicNumber is the magic number for clinching the division. Only present
	// on division leaders. "-" when clinched.
	MagicNumber *string `json:"magicNumber,omitempty"`
	// EliminationNumber is the elimination number.
	EliminationNumber string `json:"eliminationNumber"`
	// EliminationNumberSport is the elimination number from best record in MLB.
	EliminationNumberSport string `json:"eliminationNumberSport"`
	// EliminationNumberLeague is the elimination number from best record in league.
	EliminationNumberLeague string `json:"eliminationNumberLeague"`
	// EliminationNumberDivision is the elimination number from division title.
	EliminationNumberDivision string `json:"eliminationNumberDivision"`
	// EliminationNumberConference is the elimination number from conference.
	EliminationNumberConference string `json:"eliminationNumberConference"`
	// WildCardEliminationNumber is the elimination number from wild card contention.
	WildCardEliminationNumber string `json:"wildCardEliminationNumber"`
	// LastUpdated is the ISO 8601 timestamp when this team record was last updated.
	LastUpdated string `json:"lastUpdated"`
	// Records contains detailed split records (home/away, vs division, etc.).
	Records TeamSplitRecords `json:"records"`
}

// Streak represents a team's current winning or losing streak.
type Streak struct {
	// StreakCode is the short streak code (e.g., "W1", "L3").
	StreakCode string `json:"streakCode"`
	// StreakType is "wins" or "losses".
	StreakType string `json:"streakType"`
	// StreakNumber is the number of consecutive wins or losses.
	StreakNumber int `json:"streakNumber"`
}

// WinLossRecord represents a win-loss-tie record with winning percentage.
type WinLossRecord struct {
	// Wins is the number of wins.
	Wins int `json:"wins"`
	// Losses is the number of losses.
	Losses int `json:"losses"`
	// Ties is the number of ties.
	Ties int `json:"ties"`
	// Pct is the winning percentage as a string (e.g., ".580").
	Pct string `json:"pct"`
}

// TeamSplitRecords contains five categories of win-loss record breakdowns.
type TeamSplitRecords struct {
	// SplitRecords contains 16 win-loss splits by situation (home, away, day, night, etc.).
	SplitRecords []SplitRecord `json:"splitRecords"`
	// DivisionRecords contains records against each division in the team's league.
	DivisionRecords []DivisionSplitRecord `json:"divisionRecords"`
	// OverallRecords contains home and away records.
	OverallRecords []SplitRecord `json:"overallRecords"`
	// LeagueRecords contains records against each league (AL, NL).
	LeagueRecords []LeagueSplitRecord `json:"leagueRecords"`
	// ExpectedRecords contains Pythagorean/expected win-loss records.
	ExpectedRecords []SplitRecord `json:"expectedRecords"`
}

// SplitRecord represents a win-loss record for a specific split type.
type SplitRecord struct {
	// Wins is the number of wins in this split.
	Wins int `json:"wins"`
	// Losses is the number of losses in this split.
	Losses int `json:"losses"`
	// Type is the split type identifier (e.g., "home", "away", "lastTen").
	Type string `json:"type"`
	// Pct is the winning percentage as a string (e.g., ".543").
	Pct string `json:"pct"`
}

// DivisionSplitRecord represents a win-loss record against a specific division.
type DivisionSplitRecord struct {
	// Wins is the number of wins against this division.
	Wins int `json:"wins"`
	// Losses is the number of losses against this division.
	Losses int `json:"losses"`
	// Pct is the winning percentage as a string.
	Pct string `json:"pct"`
	// Division is the division these records are against.
	Division DivisionReference `json:"division"`
}

// LeagueSplitRecord represents a win-loss record against a specific league.
type LeagueSplitRecord struct {
	// Wins is the number of wins against this league.
	Wins int `json:"wins"`
	// Losses is the number of losses against this league.
	Losses int `json:"losses"`
	// Pct is the winning percentage as a string.
	Pct string `json:"pct"`
	// League is the league these records are against.
	League LeagueReference `json:"league"`
}
