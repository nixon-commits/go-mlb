package models

// Division represents a division in professional baseball (e.g., AL East, NL West).
// Divisions exist across all sport levels tracked by the MLB Stats API.
type Division struct {
	// ID is the unique division identifier (e.g., 200 for AL West).
	ID int `json:"id"`
	// Name is the full division name (e.g., "American League West").
	// Optional — a small number of inactive divisions lack this field.
	Name *string `json:"name,omitempty"`
	// Season is the season year this data represents (string, not integer).
	Season string `json:"season"`
	// NameShort is the short division name (e.g., "AL West").
	// Optional — absent on divisions that lack Name.
	NameShort *string `json:"nameShort,omitempty"`
	// Link is the API path for this division resource.
	Link string `json:"link"`
	// Abbreviation is the short abbreviation (e.g., "ALW", "NLE").
	// Optional — absent on divisions that lack Name.
	Abbreviation *string `json:"abbreviation,omitempty"`
	// League is a reference to the parent league.
	League LeagueReference `json:"league"`
	// Sport is a reference to the sport level.
	Sport SportReference `json:"sport"`
	// HasWildcard indicates whether the division participates in wildcard play.
	HasWildcard bool `json:"hasWildcard"`
	// SortOrder is the display sort position.
	SortOrder int `json:"sortOrder"`
	// NumPlayoffTeams is the number of teams from this division that make playoffs.
	// Optional — not present on all divisions.
	NumPlayoffTeams *int `json:"numPlayoffTeams,omitempty"`
	// Active indicates whether this division is currently active.
	Active bool `json:"active"`
}

// DivisionsResponse is the top-level response wrapper for division endpoints.
type DivisionsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Divisions contains the list of divisions returned by the API.
	Divisions []Division `json:"divisions"`
}
