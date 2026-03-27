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
}

// PeopleResponse is the top-level response wrapper for people endpoints
// that return a "people" array.
type PeopleResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// People contains the list of person records returned by the API.
	People []Person `json:"people"`
}
