package models

// Broadcaster represents a TV or radio broadcaster as returned by the
// GET /broadcasters and GET /broadcast endpoints. These endpoints return
// a reference catalog of broadcaster entities; per-game broadcast assignments
// come from the schedule endpoint's hydrate=broadcasts option.
type Broadcaster struct {
	// ID is the unique broadcaster identifier.
	ID int `json:"id"`
	// Name is the broadcaster display name (e.g., "Matrix Midwest", "National").
	Name string `json:"name"`
	// Type is the broadcast medium: "TV", "AM", "FM", or "INET" (internet).
	Type string `json:"type"`
	// CallSign is the station call sign or abbreviation (e.g., "ABC/ESPN", "WCCO").
	CallSign string `json:"callSign"`
	// Availability describes the broadcast's geographic availability.
	Availability BroadcastAvailability `json:"availability"`
	// ActiveStatus indicates whether the broadcaster is currently active.
	ActiveStatus bool `json:"activeStatus"`
	// MvpdAuthRequired indicates whether MVPD (cable/satellite) authentication
	// is required. Always false on these endpoints; can be true on schedule
	// broadcast objects.
	MvpdAuthRequired bool `json:"mvpdAuthRequired"`
	// SourceComment contains additional source info (e.g., team name, "National").
	// Present on ~84% of broadcasters.
	SourceComment *string `json:"sourceComment,omitempty"`
	// TeamID is the associated team ID. Absent for national and some other broadcasters.
	TeamID *int `json:"teamId,omitempty"`
}

// BroadcastAvailability describes the geographic availability of a broadcaster.
type BroadcastAvailability struct {
	// AvailabilityID is the numeric availability code.
	AvailabilityID int `json:"availabilityId"`
	// AvailabilityCode is the machine-readable code (e.g., "local_in_market", "national").
	AvailabilityCode string `json:"availabilityCode"`
	// AvailabilityText is the human-readable description (e.g., "Local (In Market)", "National").
	AvailabilityText string `json:"availabilityText"`
}
