package models

// Person represents a player, manager, coach, or umpire as returned by the
// People API. Fields use pointer types where the API conditionally omits them
// (umpires lack batSide/pitchHand, the /changes endpoint returns a reduced
// field set, deceased players have death fields, etc.).
type Person struct {
	// ID is the unique person identifier used throughout the MLB Stats API.
	ID int `json:"id"`
	// FullName is the person's full display name.
	FullName string `json:"fullName"`
	// Link is the API path for this person resource.
	Link string `json:"link"`

	// Name variants
	// FirstName is the person's legal first name.
	FirstName *string `json:"firstName,omitempty"`
	// LastName is the person's legal last name.
	LastName *string `json:"lastName,omitempty"`
	// UseName is the person's preferred first name.
	UseName *string `json:"useName,omitempty"`
	// UseLastName is the person's preferred last name.
	UseLastName *string `json:"useLastName,omitempty"`
	// MiddleName is the person's middle name.
	MiddleName *string `json:"middleName,omitempty"`
	// BoxscoreName is the name as shown in box scores.
	BoxscoreName *string `json:"boxscoreName,omitempty"`
	// NickName is the person's nickname.
	NickName *string `json:"nickName,omitempty"`
	// NameSlug is the URL-friendly slug (e.g., "aaron-judge-592450").
	NameSlug *string `json:"nameSlug,omitempty"`
	// NameFirstLast is the "First Last" format.
	NameFirstLast *string `json:"nameFirstLast,omitempty"`
	// FirstLastName is the "First Last" format (identical to NameFirstLast).
	FirstLastName *string `json:"firstLastName,omitempty"`
	// LastFirstName is the "Last, First" format.
	LastFirstName *string `json:"lastFirstName,omitempty"`
	// LastInitName is the "Last, F" format.
	LastInitName *string `json:"lastInitName,omitempty"`
	// InitLastName is the "F Last" format.
	InitLastName *string `json:"initLastName,omitempty"`
	// FullFMLName is the "First Middle Last" format.
	FullFMLName *string `json:"fullFMLName,omitempty"`
	// FullLFMName is the "Last, First Middle" format.
	FullLFMName *string `json:"fullLFMName,omitempty"`

	// Biographical
	// BirthDate is the person's date of birth in YYYY-MM-DD format.
	BirthDate *string `json:"birthDate,omitempty"`
	// CurrentAge is the person's current age in years.
	CurrentAge *int `json:"currentAge,omitempty"`
	// BirthCity is the city where the person was born.
	BirthCity *string `json:"birthCity,omitempty"`
	// BirthStateProvince is the state or province where the person was born.
	BirthStateProvince *string `json:"birthStateProvince,omitempty"`
	// BirthCountry is the country where the person was born.
	BirthCountry *string `json:"birthCountry,omitempty"`
	// Height is the person's height as a formatted string (e.g., "6' 7\"").
	Height *string `json:"height,omitempty"`
	// Weight is the person's weight in pounds.
	Weight *int `json:"weight,omitempty"`
	// Gender is the person's gender ("M" or "F").
	Gender *string `json:"gender,omitempty"`

	// Deceased (absent for living people)
	// DeathDate is the date of death in YYYY-MM-DD format.
	DeathDate *string `json:"deathDate,omitempty"`
	// DeathCity is the city where the person died.
	DeathCity *string `json:"deathCity,omitempty"`
	// DeathStateProvince is the state or province where the person died.
	DeathStateProvince *string `json:"deathStateProvince,omitempty"`
	// DeathCountry is the country where the person died.
	DeathCountry *string `json:"deathCountry,omitempty"`

	// Baseball
	// PrimaryNumber is the person's primary jersey number (string, not int).
	PrimaryNumber *string `json:"primaryNumber,omitempty"`
	// PrimaryPosition is the person's primary fielding position.
	PrimaryPosition *Position `json:"primaryPosition,omitempty"`
	// BatSide indicates which side of the plate the person bats from.
	BatSide *CodeDescription `json:"batSide,omitempty"`
	// PitchHand indicates which hand the person pitches with.
	PitchHand *CodeDescription `json:"pitchHand,omitempty"`
	// DraftYear is the year the person was drafted (absent for undrafted/non-players).
	DraftYear *int `json:"draftYear,omitempty"`
	// MlbDebutDate is the person's MLB debut date in YYYY-MM-DD format.
	MlbDebutDate *string `json:"mlbDebutDate,omitempty"`
	// LastPlayedDate is the last date played, present for retired/inactive players.
	LastPlayedDate *string `json:"lastPlayedDate,omitempty"`
	// StrikeZoneTop is the top of the player's strike zone.
	StrikeZoneTop *float64 `json:"strikeZoneTop,omitempty"`
	// StrikeZoneBottom is the bottom of the player's strike zone.
	StrikeZoneBottom *float64 `json:"strikeZoneBottom,omitempty"`

	// Status
	// Active indicates whether the person is currently active.
	Active *bool `json:"active,omitempty"`
	// IsPlayer indicates whether the person is a player (false for umpires).
	IsPlayer *bool `json:"isPlayer,omitempty"`
	// IsVerified indicates whether biographical data has been verified.
	IsVerified *bool `json:"isVerified,omitempty"`

	// Context-specific (present only in certain responses)
	// AlumniLastSeason is the last season year this person was active with the
	// team, present only in alumni responses. The API returns this as a string.
	AlumniLastSeason *string `json:"alumniLastSeason,omitempty"`
	// CurrentTeam is the person's current team, present when hydrated or in
	// certain endpoint responses (e.g., /sports/{id}/players).
	CurrentTeam *TeamReference `json:"currentTeam,omitempty"`
	// Stats contains stat blocks when person data is hydrated with statistics
	// (e.g., roster with person(stats(...)), Home Run Derby players array).
	Stats []PersonStat `json:"stats,omitempty"`
}

// PeopleResponse is the top-level response wrapper for people endpoints
// that return a "people" array.
type PeopleResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// People contains the list of person records returned by the API.
	People []Person `json:"people"`
}

// PersonStat represents a stat block for a person, containing a type, group,
// and list of splits. The stat fields within each split vary by group (hitting,
// pitching, fielding) and type (season, career, gameLog, etc.).
type PersonStat struct {
	// Type is the stat type (e.g., season, career, gameLog).
	Type StatDisplayType `json:"type"`
	// Group is the stat group (e.g., hitting, pitching, fielding).
	Group StatDisplayType `json:"group"`
	// Exemptions holds any stat exemptions applied to this block (typically empty).
	Exemptions []any `json:"exemptions,omitempty"`
	// Splits contains the individual stat rows for this type and group.
	Splits []PersonStatSplit `json:"splits,omitempty"`
	// TotalSplits is the total number of splits available.
	TotalSplits *int `json:"totalSplits,omitempty"`
}

// PersonStatSplit represents a single row of statistics within a person's
// stat block. The Stat field uses map[string]any because the fields vary
// significantly by stat group (hitting has ~34 fields, pitching ~62, fielding
// ~16) and type (season vs advanced vs sabermetrics vs hotColdZones).
type PersonStatSplit struct {
	// Season is the season year these stats apply to.
	Season *string `json:"season,omitempty"`
	// Stat contains the raw stat fields as a flexible key-value map.
	Stat map[string]any `json:"stat,omitempty"`
	// Team is the team context for these stats.
	Team *TeamReference `json:"team,omitempty"`
	// Player is the player these stats belong to.
	Player *PersonReference `json:"player,omitempty"`
	// League is the league context for these stats.
	League *LeagueReference `json:"league,omitempty"`
	// Sport is the sport context for these stats.
	Sport *SportReference `json:"sport,omitempty"`
	// GameType is the game type filter applied (e.g., "R", "P").
	GameType *string `json:"gameType,omitempty"`
	// Rank is the player's rank for this stat, if applicable.
	Rank *int `json:"rank,omitempty"`
	// Position is the fielding position for these stats.
	Position *Position `json:"position,omitempty"`

	// gameLog-specific fields
	// Date is the date of the game for gameLog splits.
	Date *string `json:"date,omitempty"`
	// Game is the game identifier for gameLog splits.
	Game *GameReference `json:"game,omitempty"`
	// IsHome indicates whether the game was a home game.
	IsHome *bool `json:"isHome,omitempty"`
	// IsWin indicates whether the game was a win.
	IsWin *bool `json:"isWin,omitempty"`
	// Opponent is the opposing team for gameLog splits.
	Opponent *TeamReference `json:"opponent,omitempty"`

	// Split describes the split category for statSplits/careerStatSplits.
	Split *StatSplitInfo `json:"split,omitempty"`
}

// Award represents a single award received by a person.
type Award struct {
	// ID is the award code (e.g., "ALMVP", "SALMSAS").
	ID string `json:"id"`
	// Name is the award display name (e.g., "AL Most Valuable Player").
	Name string `json:"name"`
	// Date is the award date in YYYY-MM-DD format.
	Date *string `json:"date,omitempty"`
	// Season is the season year for the award (as a string).
	Season *string `json:"season,omitempty"`
	// Team is the team the player was on when receiving the award.
	Team *TeamReference `json:"team,omitempty"`
	// Player is the award recipient.
	Player *PersonReference `json:"player,omitempty"`
}

// FreeAgent represents a free agent signing or declaration for a season.
type FreeAgent struct {
	// Player is the free agent.
	Player PersonReference `json:"player"`
	// OriginalTeam is the team the player left.
	OriginalTeam *TeamReference `json:"originalTeam,omitempty"`
	// NewTeam is the team the player signed with. For unsigned players, this may
	// contain a malformed object with link "/api/v1/teams/null".
	NewTeam *TeamReference `json:"newTeam,omitempty"`
	// Notes is the contract details text (e.g., "Seven-Year Contract").
	Notes *string `json:"notes,omitempty"`
	// DateSigned is the signing date in YYYY-MM-DD format. Absent for unsigned players.
	DateSigned *string `json:"dateSigned,omitempty"`
	// DateDeclared is the free agency declaration date in YYYY-MM-DD format.
	DateDeclared *string `json:"dateDeclared,omitempty"`
	// Position is the player's position.
	Position *Position `json:"position,omitempty"`
}

// PersonStatsResponse is the top-level response wrapper for person stats endpoints.
type PersonStatsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Stats contains the stat blocks returned by the API.
	Stats []PersonStat `json:"stats"`
}

// AwardsResponse is the top-level response wrapper for person awards endpoints.
type AwardsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Awards contains the list of awards returned by the API.
	Awards []Award `json:"awards"`
}

// FreeAgentsResponse is the top-level response wrapper for the free agents endpoint.
type FreeAgentsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// FreeAgents contains the list of free agent entries.
	FreeAgents []FreeAgent `json:"freeAgents"`
	// Season is the season year for these free agent records. The API returns
	// this as a string (e.g., "2024").
	Season *string `json:"season,omitempty"`
}
