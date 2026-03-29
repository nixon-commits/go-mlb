package models

// Conference represents a conference within a minor league structure.
// In practice, the only conferences in the API are the two PCL conferences
// (PCL American and PCL Pacific), active roughly 2000–2020.
type Conference struct {
	// ID is the unique conference identifier (e.g., 301 for PCL American).
	ID int `json:"id"`
	// Name is the full conference name (e.g., "PCL American Conference").
	Name string `json:"name"`
	// Link is the API path for this conference resource.
	Link string `json:"link"`
	// Abbreviation is the short abbreviation (e.g., "PCLA").
	Abbreviation string `json:"abbreviation"`
	// HasWildcard indicates whether the conference has a wildcard.
	HasWildcard bool `json:"hasWildcard"`
	// League is a reference to the parent league.
	League *LeagueReference `json:"league,omitempty"`
	// Sport is a reference to the sport/league level.
	Sport *SportReference `json:"sport,omitempty"`
	// NameShort is the shortened display name (e.g., "PCL American").
	NameShort string `json:"nameShort"`
}

// ConferencesResponse is the top-level response wrapper for conference endpoints.
type ConferencesResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Conferences contains the list of conferences returned by the API.
	Conferences []Conference `json:"conferences"`
}
