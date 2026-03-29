package models

// VenuesResponse is the top-level response wrapper for venue endpoints.
type VenuesResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Venues contains the venue records.
	Venues []Venue `json:"venues"`
}

// Venue represents a ballpark or playing venue.
type Venue struct {
	// ID is the unique venue identifier.
	ID int `json:"id"`
	// Name is the venue name.
	Name string `json:"name"`
	// Link is the API path to this venue resource.
	Link string `json:"link"`
	// Active indicates whether the venue is currently in use.
	Active *bool `json:"active,omitempty"`
	// Season is the season this venue data applies to.
	Season *string `json:"season,omitempty"`
	// Location contains the venue's physical location details.
	// Present when hydrated with "location".
	Location *VenueLocation `json:"location,omitempty"`
	// TimeZone contains timezone information for the venue.
	// Present when hydrated with "timezone".
	TimeZone *VenueTimeZone `json:"timeZone,omitempty"`
	// FieldInfo contains field dimensions and physical characteristics.
	// Present when hydrated with "fieldInfo".
	FieldInfo *VenueFieldInfo `json:"fieldInfo,omitempty"`
	// XrefIDs contains cross-reference identifiers linking to external systems.
	// Present when hydrated with "xrefId".
	XrefIDs []VenueXrefID `json:"xrefIds,omitempty"`
	// TrackingVersion contains Statcast/tracking technology information.
	// Present when hydrated with "trackingVersion".
	TrackingVersion *VenueTrackingVersion `json:"trackingVersion,omitempty"`
}

// VenueLocation contains the physical location details for a venue.
// Field presence varies: international venues may only have city and country.
type VenueLocation struct {
	// Address1 is the primary street address.
	Address1 *string `json:"address1,omitempty"`
	// Address2 is the secondary address line.
	Address2 *string `json:"address2,omitempty"`
	// City is the city name.
	City string `json:"city"`
	// State is the state or province name.
	State *string `json:"state,omitempty"`
	// StateAbbrev is the state abbreviation.
	StateAbbrev *string `json:"stateAbbrev,omitempty"`
	// PostalCode is the postal/ZIP code.
	PostalCode *string `json:"postalCode,omitempty"`
	// DefaultCoordinates contains the venue's geographic coordinates.
	DefaultCoordinates *VenueCoordinates `json:"defaultCoordinates,omitempty"`
	// AzimuthAngle is the field orientation angle in degrees.
	AzimuthAngle *float64 `json:"azimuthAngle,omitempty"`
	// Elevation is the venue elevation in feet.
	Elevation *int `json:"elevation,omitempty"`
	// Country is the country code (e.g., "USA", "Japan").
	Country string `json:"country"`
	// Phone is the venue phone number.
	Phone *string `json:"phone,omitempty"`
}

// VenueCoordinates contains geographic coordinates for a venue.
type VenueCoordinates struct {
	// Latitude is the venue latitude.
	Latitude float64 `json:"latitude"`
	// Longitude is the venue longitude.
	Longitude float64 `json:"longitude"`
}

// VenueTimeZone contains timezone information for a venue.
type VenueTimeZone struct {
	// Tz is the timezone abbreviation (e.g., "MST", "EST"). May change with DST.
	Tz string `json:"tz"`
	// ID is the IANA timezone identifier (e.g., "America/Phoenix").
	ID string `json:"id"`
	// Offset is the current UTC offset in hours.
	Offset int `json:"offset"`
	// OffsetAtGameTime is the UTC offset during game time.
	OffsetAtGameTime int `json:"offsetAtGameTime"`
}

// VenueFieldInfo contains field dimensions and physical characteristics.
// Some dimension fields are optional — minor league venues may only have
// leftLine, center, and rightLine.
type VenueFieldInfo struct {
	// Capacity is the seating capacity.
	Capacity int `json:"capacity"`
	// TurfType is the playing surface type (e.g., "Grass", "Artificial Turf").
	TurfType string `json:"turfType"`
	// RoofType is the roof type (e.g., "Open", "Retractable", "Dome").
	RoofType string `json:"roofType"`
	// LeftLine is the left field line distance in feet.
	LeftLine *int `json:"leftLine,omitempty"`
	// Left is the left field distance in feet.
	Left *int `json:"left,omitempty"`
	// LeftCenter is the left-center field distance in feet.
	LeftCenter *int `json:"leftCenter,omitempty"`
	// Center is the center field distance in feet.
	Center *int `json:"center,omitempty"`
	// RightCenter is the right-center field distance in feet.
	RightCenter *int `json:"rightCenter,omitempty"`
	// Right is the right field distance in feet.
	Right *int `json:"right,omitempty"`
	// RightLine is the right field line distance in feet.
	RightLine *int `json:"rightLine,omitempty"`
}

// VenueXrefID is a cross-reference identifier linking a venue to an external
// system (e.g., Retrosheet, StubHub).
type VenueXrefID struct {
	// XrefID is the identifier in the external system.
	XrefID string `json:"xrefId"`
	// XrefType is the external system name (e.g., "retrosheet", "stubhub").
	XrefType string `json:"xrefType"`
}

// VenueTrackingVersion contains Statcast/tracking technology information.
type VenueTrackingVersion struct {
	// ID is the tracking version identifier.
	ID int `json:"id"`
	// Description is a human-readable description of the tracking setup.
	Description string `json:"description"`
	// Owner identifies the tracking technology owner.
	Owner *VenueTrackingOwner `json:"owner,omitempty"`
	// PitchVendor is the pitch tracking vendor.
	PitchVendor *VenueTrackingVendor `json:"pitchVendor,omitempty"`
	// HitVendor is the hit tracking vendor.
	HitVendor *VenueTrackingVendor `json:"hitVendor,omitempty"`
	// PlayerVendor is the player tracking vendor.
	PlayerVendor *VenueTrackingVendor `json:"playerVendor,omitempty"`
	// SkeletalVendor is the skeletal tracking vendor.
	SkeletalVendor *VenueTrackingVendor `json:"skeletalVendor,omitempty"`
	// BatVendor is the bat tracking vendor.
	BatVendor *VenueTrackingVendor `json:"batVendor,omitempty"`
	// BiomechanicsVendor is the biomechanics tracking vendor.
	BiomechanicsVendor *VenueTrackingVendor `json:"biomechanicsVendor,omitempty"`
}

// VenueTrackingOwner identifies the owner of a tracking technology.
type VenueTrackingOwner struct {
	// ID is the owner identifier.
	ID int `json:"id"`
	// Name is the owner name.
	Name string `json:"name"`
}

// VenueTrackingVendor describes a tracking technology vendor at a venue.
type VenueTrackingVendor struct {
	// ID is the vendor identifier.
	ID int `json:"id"`
	// Description is a human-readable vendor description.
	Description string `json:"description"`
	// Version describes the specific version/configuration.
	Version *string `json:"version,omitempty"`
	// Owner identifies the vendor owner.
	Owner *VenueTrackingOwner `json:"owner,omitempty"`
}
