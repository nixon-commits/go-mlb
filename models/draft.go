package models

// DraftPick represents a player selected in the MLB Rule 4 (June Amateur) Draft.
// This type is used by both the draft picks endpoint (/draft/{year}) and the
// prospects endpoint (/draft/prospects/{year}). Some fields are only present
// on the picks endpoint (DisplayPickNumber, RoundPickNumber, PickValue,
// SigningBonus) and are absent from prospect records.
type DraftPick struct {
	// BisPlayerID is the Baseball Info Solutions player identifier.
	BisPlayerID int `json:"bisPlayerId"`
	// PickRound is the round identifier (e.g., "1", "CB-A", "PPI").
	PickRound string `json:"pickRound"`
	// PickNumber is the overall pick number (1-based across all rounds).
	PickNumber int `json:"pickNumber"`
	// DisplayPickNumber is the display-friendly pick number. Only present on
	// draft picks, not prospects.
	DisplayPickNumber *int `json:"displayPickNumber,omitempty"`
	// RoundPickNumber is the pick number within the round (1-based). Only
	// present on draft picks, not prospects.
	RoundPickNumber *int `json:"roundPickNumber,omitempty"`
	// Rank is the pre-draft prospect ranking. Only present for top prospects.
	Rank *int `json:"rank,omitempty"`
	// PickValue is the assigned slot value in dollars (as a string). Only
	// present on draft picks in early rounds.
	PickValue *string `json:"pickValue,omitempty"`
	// SigningBonus is the actual signing bonus in dollars (as a string). Only
	// present on draft picks.
	SigningBonus *string `json:"signingBonus,omitempty"`
	// Home is the player's hometown information.
	Home DraftLocation `json:"home"`
	// School is the player's school or college information.
	School DraftSchool `json:"school"`
	// Blurb is a scouting/biographical write-up. Only present for top prospects.
	Blurb *string `json:"blurb,omitempty"`
	// ScoutingReport is a URL to a video scouting report. Only present for
	// top prospects.
	ScoutingReport *string `json:"scoutingReport,omitempty"`
	// HeadshotLink is a URL to the player's headshot image.
	HeadshotLink string `json:"headshotLink"`
	// Person is a reference to the player's person record.
	Person DraftPersonReference `json:"person"`
	// Team is a reference to the drafting team.
	Team TeamReference `json:"team"`
	// DraftType describes the type of draft (always "JR" / Rule 4 currently).
	DraftType CodeDescription `json:"draftType"`
	// IsDrafted indicates whether the player was drafted.
	IsDrafted bool `json:"isDrafted"`
	// IsPass indicates whether the team passed on this pick.
	IsPass bool `json:"isPass"`
	// Year is the draft year as a string.
	Year string `json:"year"`
}

// DraftLocation represents a city/state/country location for a draft pick's
// home or school.
type DraftLocation struct {
	// City is the city name.
	City string `json:"city"`
	// State is the state or province. Absent for some international locations.
	State *string `json:"state,omitempty"`
	// Country is the country code (e.g., "USA", "AUS").
	Country string `json:"country"`
}

// DraftSchool represents the school or college a drafted player attended.
type DraftSchool struct {
	// Name is the school name (e.g., "Oregon State", "McLennan CC").
	Name string `json:"name"`
	// SchoolClass is the classification (e.g., "4YR JR", "HS SR", "JC J2").
	SchoolClass string `json:"schoolClass"`
	// City is the school's city.
	City string `json:"city"`
	// State is the school's state. Absent for international schools.
	State *string `json:"state,omitempty"`
	// Country is the school's country code.
	Country string `json:"country"`
}

// DraftPersonReference is a lightweight person identifier returned in draft
// pick and prospect responses. It includes a draftYear field not present on
// the standard PersonReference type.
type DraftPersonReference struct {
	// ID is the unique person identifier.
	ID int `json:"id"`
	// FullName is the person's full display name.
	FullName string `json:"fullName"`
	// Link is the API path for this person resource.
	Link string `json:"link"`
	// DraftYear is the year the person was drafted.
	DraftYear *int `json:"draftYear,omitempty"`
}

// DraftRound represents a single round in an MLB draft, containing all picks
// made in that round.
type DraftRound struct {
	// Round is the round identifier. Numeric rounds are strings ("1", "2", etc.).
	// Special rounds include "PPI", "CB-A", "CB-B", "1C", "2C", "4C".
	Round string `json:"round"`
	// Picks contains the draft picks made in this round.
	Picks []DraftPick `json:"picks"`
}

// DraftResponse represents the response from the GET /draft/{year} endpoint,
// containing all rounds and picks for a single draft year.
type DraftResponse struct {
	// DraftYear is the year of the draft.
	DraftYear int `json:"draftYear"`
	// Rounds contains the draft rounds and their picks.
	Rounds []DraftRound `json:"rounds"`
}

// DraftProspectsResponse represents the paginated response from the
// GET /draft/prospects/{year} endpoint.
type DraftProspectsResponse struct {
	// Prospects contains the draft prospect records.
	Prospects []DraftPick `json:"prospects"`
	// QueriedSize is the total number of matching prospects before pagination.
	QueriedSize int `json:"queriedSize"`
	// ReturnedSize is the number of prospects in this response page.
	ReturnedSize int `json:"returnedSize"`
	// Offset is the current pagination offset.
	Offset int `json:"offset"`
}

// DraftLatestResponse represents the response from the GET /draft/{year}/latest
// endpoint, containing the most recent pick and upcoming teams.
type DraftLatestResponse struct {
	// Pick is the most recently drafted player.
	Pick *DraftPick `json:"pick,omitempty"`
	// Number is the overall pick number of the last pick.
	Number int `json:"number"`
	// NextUp contains upcoming team picks. Empty when the draft is complete.
	NextUp []DraftLatestNextUp `json:"nextUp"`
}

// DraftLatestNextUp represents a team that is next up to pick during a live draft.
type DraftLatestNextUp struct {
	// Team is the team that will pick next.
	Team TeamReference `json:"team"`
	// Round is the round of the upcoming pick.
	Round string `json:"round"`
	// PickNumber is the overall pick number.
	PickNumber int `json:"pickNumber"`
}
