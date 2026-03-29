package models

// AwardDefinition represents an MLB award type as returned by the Awards list
// and get endpoints. This is distinct from the Award type in people.go which
// represents a specific award received by a person.
type AwardDefinition struct {
	// ID is the unique award identifier (e.g., "ALMVP", "MLBHOF", "RETIREDUNI_147").
	ID string `json:"id"`
	// Name is the display name of the award (e.g., "AL MVP", "Hall Of Fame").
	Name string `json:"name"`
	// SortOrder is the sort priority for display ordering.
	SortOrder int `json:"sortOrder"`
	// Active indicates whether this award is currently given.
	Active bool `json:"active"`
	// Description is a brief description of the award. Only present on ~50 of 680 awards.
	Description *string `json:"description,omitempty"`
	// Notes contains additional notes about the award. Only present on ~24 awards.
	Notes *string `json:"notes,omitempty"`
	// Sport is the sport this award belongs to. Mutually exclusive with League.
	Sport *SportReference `json:"sport,omitempty"`
	// League is the league this award belongs to. Mutually exclusive with Sport.
	League *LeagueReference `json:"league,omitempty"`
}

// AwardRecipient represents a recipient/winner of an MLB award as returned by
// the recipients endpoint.
type AwardRecipient struct {
	// ID is the award identifier.
	ID string `json:"id"`
	// Name is the award display name.
	Name string `json:"name"`
	// Date is the date the award was given, in "YYYY-MM-DD" format.
	Date string `json:"date"`
	// Season is the season year as a string.
	Season string `json:"season"`
	// Team is the team associated with the recipient. Expanded with hydrate=team.
	Team TeamReference `json:"team"`
	// Player is the award recipient with minimal info: id, link, primaryPosition, nameFirstLast.
	Player AwardPlayer `json:"player"`
	// Notes contains additional info (e.g., jersey number for retired uniforms).
	Notes *string `json:"notes,omitempty"`
}

// AwardPlayer represents the minimal player information returned in award
// recipient responses. The player object cannot be expanded via hydration;
// use the People endpoint for full player details.
type AwardPlayer struct {
	// ID is the unique player identifier.
	ID int `json:"id"`
	// Link is the API path for the full player resource.
	Link string `json:"link"`
	// PrimaryPosition is the player's primary fielding position.
	PrimaryPosition *Position `json:"primaryPosition,omitempty"`
	// NameFirstLast is the player's display name in "First Last" format.
	NameFirstLast string `json:"nameFirstLast"`
}

// AwardDefinitionsResponse is the top-level response wrapper for the
// GET /awards and GET /awards/{awardId} endpoints.
type AwardDefinitionsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Awards contains the list of award definitions returned by the API.
	Awards []AwardDefinition `json:"awards"`
}

// AwardRecipientsResponse is the top-level response wrapper for the
// GET /awards/{awardId}/recipients endpoint.
type AwardRecipientsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Awards contains the list of award recipients returned by the API.
	Awards []AwardRecipient `json:"awards"`
}
