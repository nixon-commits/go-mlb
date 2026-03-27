package models

// Sport represents a sport/league level tracked by the MLB Stats API
// (e.g., Major League Baseball, Triple-A, Double-A).
type Sport struct {
	// ID is the unique sport identifier (e.g., 1 for MLB).
	ID int `json:"id"`
	// Code is the short code for this sport (e.g., "mlb", "aaa").
	Code string `json:"code"`
	// Link is the API path for this sport resource.
	Link string `json:"link"`
	// Name is the display name (e.g., "Major League Baseball").
	Name string `json:"name"`
	// Abbreviation is the short abbreviation (e.g., "MLB", "AAA").
	Abbreviation string `json:"abbreviation"`
	// SortOrder is the display sort position.
	SortOrder int `json:"sortOrder"`
	// ActiveStatus indicates whether this sport level is currently active.
	ActiveStatus bool `json:"activeStatus"`
}

// SportsResponse is the top-level response wrapper for sports endpoints.
type SportsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Sports contains the list of sports returned by the API.
	Sports []Sport `json:"sports"`
}
