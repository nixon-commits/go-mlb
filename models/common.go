package models

// TeamReference is a lightweight team identifier embedded in API responses.
// When hydrated (e.g. WithHydrate("team")), the full Team object is returned
// inline; the additional fields below (Abbreviation in particular) are
// populated then. Some endpoints (e.g. playsByInning hits) also return
// SpringLeague and AllStarStatus even on otherwise minimal team objects.
type TeamReference struct {
	ID            int              `json:"id"`
	Name          string           `json:"name,omitempty"`
	Link          string           `json:"link"`
	Abbreviation  string           `json:"abbreviation,omitempty"`
	SpringLeague  *LeagueReference `json:"springLeague,omitempty"`
	AllStarStatus string           `json:"allStarStatus,omitempty"`
}

// PersonReference is a lightweight person identifier embedded in API responses.
// When hydrated, the full Person type is used instead.
type PersonReference struct {
	ID           int     `json:"id"`
	FullName     string  `json:"fullName,omitempty"`
	Link         string  `json:"link"`
	BoxscoreName *string `json:"boxscoreName,omitempty"`
}

// VenueReference is a lightweight venue identifier embedded in API responses.
// When hydrated, the full Venue type is used instead.
type VenueReference struct {
	ID   int    `json:"id"`
	Name string `json:"name,omitempty"`
	Link string `json:"link"`
}

// DivisionReference is a lightweight division identifier embedded in API responses.
type DivisionReference struct {
	ID           int    `json:"id"`
	Name         string `json:"name,omitempty"`
	Link         string `json:"link"`
	Abbreviation string `json:"abbreviation,omitempty"`
}

// LeagueReference is a lightweight league identifier embedded in API responses.
type LeagueReference struct {
	ID           int    `json:"id"`
	Name         string `json:"name,omitempty"`
	Link         string `json:"link"`
	Abbreviation string `json:"abbreviation,omitempty"`
}

// SportReference is a lightweight sport identifier embedded in API responses.
// Stat splits returned from the People stats endpoint include Abbreviation
// (e.g. "MLB", "AAA", "AA", "A+", "A") to identify the level of play, so
// callers grouping minor-league game logs by level can read it directly.
type SportReference struct {
	ID           int    `json:"id"`
	Name         string `json:"name,omitempty"`
	Link         string `json:"link"`
	Abbreviation string `json:"abbreviation,omitempty"`
}

// GameReference is a lightweight game identifier embedded in stat splits
// and other API responses.
type GameReference struct {
	// GamePk is the unique game identifier used throughout the MLB Stats API.
	GamePk int `json:"gamePk"`
	// Link is the API path for this game resource.
	Link string `json:"link"`
}

// StatDisplayType represents the display name for a stat type or group in
// stats responses across teams, people, and other endpoint groups.
type StatDisplayType struct {
	// DisplayName is the human-readable label for this stat type or group.
	DisplayName string `json:"displayName"`
}

// StatSplitInfo represents the code and description for a statistical split
// category (e.g., "vl" / "vs. Left").
type StatSplitInfo struct {
	// Code is the short code identifying the split.
	Code string `json:"code"`
	// Description is the human-readable description of the split.
	Description string `json:"description"`
}

// CodeDescription represents a code/description pair used throughout the API
// for bat side, pitch hand, game type, and similar enumerations.
type CodeDescription struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

// CodeName represents a code/name pair used in the API for event types and
// similar classifications where the second field is "name" rather than "description".
type CodeName struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Position represents a player's fielding position.
type Position struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	Abbreviation string `json:"abbreviation"`
}
