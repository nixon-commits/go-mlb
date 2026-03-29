package models

// MiscRuleSetting represents a configurable game rule setting as returned by
// the GET /ruleSettings endpoint.
type MiscRuleSetting struct {
	// SettingID is the unique identifier.
	SettingID int `json:"settingId"`
	// SettingName is the machine name (e.g., "strikeZoneTopFactor").
	SettingName string `json:"settingName"`
	// SettingDisplayName is the human-readable name (e.g., "Strike Zone Top").
	SettingDisplayName string `json:"settingDisplayName"`
	// SettingDescription is the full description.
	SettingDescription string `json:"settingDescription"`
	// ValueType is the data type: "percentage", "numeric", "boolean", or "enum".
	ValueType string `json:"valueType"`
}

// MiscRoofType represents a roof/panel configuration as returned by the
// GET /roofTypes endpoint. Uses "value" instead of "code" for the identifier.
type MiscRoofType struct {
	// Value is the roof type code (e.g., "roofOpen", "noRoof").
	Value string `json:"value"`
	// Description is the human-readable description.
	Description string `json:"description"`
}

// MiscMediaState represents a media broadcast state as returned by the
// GET /mediaState endpoint.
type MiscMediaState struct {
	// MediaStateID is the numeric identifier.
	MediaStateID int `json:"mediaStateId"`
	// MediaStateCode is the state code (e.g., "MEDIA_ARCHIVE", "MEDIA_ON").
	MediaStateCode string `json:"mediaStateCode"`
	// MediaStateText is the human-readable text.
	MediaStateText string `json:"mediaStateText"`
}

// MiscBroadcastAvailability represents a broadcast availability classification
// as returned by the GET /broadcastAvailability endpoint.
type MiscBroadcastAvailability struct {
	// AvailabilityID is the numeric identifier.
	AvailabilityID int `json:"availabilityId"`
	// AvailabilityCode is the machine-readable code (e.g., "national", "local_in_market").
	AvailabilityCode string `json:"availabilityCode"`
	// AvailabilityText is the human-readable text.
	AvailabilityText string `json:"availabilityText"`
}

// MiscVideoResolution represents a video resolution type as returned by the
// GET /videoResolutionTypes endpoint.
type MiscVideoResolution struct {
	// Code is the resolution code (e.g., "H", "S", "HD").
	Code string `json:"code"`
	// ResolutionShort is the short label (e.g., "HD", "SD").
	ResolutionShort string `json:"resolutionShort"`
	// ResolutionFull is the full description (e.g., "High Definition (720p)").
	ResolutionFull string `json:"resolutionFull"`
}

// MiscColorSpace represents a color space type as returned by the
// GET /colorSpaceTypes endpoint.
type MiscColorSpace struct {
	// Code is the color space code (e.g., "SDR", "HDR").
	Code string `json:"code"`
	// ColorSpaceFull is the full description (e.g., "Standard Dynamic Range").
	ColorSpaceFull string `json:"colorSpaceFull"`
}

// MiscPerformerType represents a performer type for schedule events as returned
// by the GET /performerTypes endpoint.
type MiscPerformerType struct {
	// Name is the performer type name (e.g., "Musician", "baseballTeam").
	Name string `json:"name"`
}

// MiscStatField represents a stat field category as returned by the
// GET /statFields endpoint.
type MiscStatField struct {
	// Name is the field category name (e.g., "standard", "advanced", "tracking").
	Name string `json:"name"`
}

// MiscStatcastPosition represents a Statcast tracking position as returned by
// the GET /statcastPositionTypes endpoint.
type MiscStatcastPosition struct {
	// PositionID is the numeric position identifier (0-21).
	PositionID int `json:"positionId"`
	// Description is the position description (e.g., "Pitcher", "Batter", "1st Base Runner").
	Description string `json:"description"`
}

// MiscEventStatus represents a schedule event status as returned by the
// GET /eventStatus endpoint.
type MiscEventStatus struct {
	// Code is the status code.
	Code string `json:"code"`
	// DetailedState is the description (e.g., "Scheduled", "In Progress", "Final").
	DetailedState string `json:"detailedState"`
	// DbCode is the database code (e.g., "S", "P", "I", "F").
	DbCode string `json:"dbCode"`
	// AbstractGameState is the abstract state.
	AbstractGameState string `json:"abstractGameState"`
	// StartTimeTBD indicates whether the start time is TBD.
	StartTimeTBD bool `json:"startTimeTBD"`
}

// MiscMilestoneType represents a milestone type as returned by the
// GET /milestoneTypes endpoint.
type MiscMilestoneType struct {
	// MilestoneTypeID is the numeric identifier.
	MilestoneTypeID int `json:"milestoneTypeId"`
	// MilestoneTypeCode is the type code (e.g., "C" for Cumulative, "T" for Top n).
	MilestoneTypeCode string `json:"milestoneTypeCode"`
	// MilestoneTypeText is the human-readable text.
	MilestoneTypeText string `json:"milestoneTypeText"`
}

// MiscMilestoneDuration represents a milestone duration as returned by the
// GET /milestoneDurations endpoint.
type MiscMilestoneDuration struct {
	// MilestoneDurationID is the numeric identifier.
	MilestoneDurationID int `json:"milestoneDurationId"`
	// MilestoneDurationCode is the duration code (e.g., "C" for Career, "S" for Season).
	MilestoneDurationCode string `json:"milestoneDurationCode"`
	// MilestoneDurationText is the human-readable text.
	MilestoneDurationText string `json:"milestoneDurationText"`
}

// MiscMilestoneStatistic represents a milestone-tracked statistic as returned
// by the GET /milestoneStatistics endpoint.
type MiscMilestoneStatistic struct {
	// StatisticID is the unique identifier.
	StatisticID int `json:"statisticId"`
	// StatisticText is the short text (e.g., "b_home_run", "p_strikeout").
	StatisticText string `json:"statisticText"`
	// StatisticDesc is the description (e.g., "Home Runs", "Strikeouts").
	StatisticDesc string `json:"statisticDesc"`
	// Category is the stat category: "BATTER", "PITCHER", or "RUNNER".
	Category string `json:"category"`
	// IsStatcastStatus indicates this is a Statcast metric.
	IsStatcastStatus bool `json:"isStatcastStatus"`
	// IsStandardStatus indicates this is a standard stat.
	IsStandardStatus bool `json:"isStandardStatus"`
	// StatAbbr is the stat abbreviation matching baseballStats names.
	StatAbbr *string `json:"statAbbr,omitempty"`
}

// MiscTrackingVendor represents a tracking system vendor as returned by the
// GET /trackingVendors endpoint.
type MiscTrackingVendor struct {
	// ID is the vendor identifier.
	ID int `json:"id"`
	// Description is the vendor name (e.g., "Hawk-Eye", "Trackman").
	Description string `json:"description"`
}

// MiscTrackingSystemOwner represents a tracking system owner as returned by
// the GET /trackingSystemOwners endpoint.
type MiscTrackingSystemOwner struct {
	// ID is the owner identifier.
	ID int `json:"id"`
	// Name is the owner name (e.g., "MLB", "MLB Club").
	Name string `json:"name"`
}

// MiscTrackingVendorVersion is a vendor reference with version info, embedded
// in MiscTrackingVersion.
type MiscTrackingVendorVersion struct {
	// ID is the vendor identifier.
	ID int `json:"id"`
	// Description is the vendor name.
	Description string `json:"description"`
	// Version is the software version string.
	Version string `json:"version"`
}

// MiscTrackingVersion represents a tracking system configuration version as
// returned by the GET /trackingVersions endpoint.
type MiscTrackingVersion struct {
	// ID is the version identifier.
	ID int `json:"id"`
	// Description is the version description (e.g., "Statcast 2015 (ball + player)").
	Description string `json:"description"`
	// PitchVendor is the pitch tracking vendor for this version.
	PitchVendor *MiscTrackingVendorVersion `json:"pitchVendor,omitempty"`
	// HitVendor is the hit tracking vendor for this version.
	HitVendor *MiscTrackingVendorVersion `json:"hitVendor,omitempty"`
	// PlayerVendor is the player tracking vendor for this version.
	PlayerVendor *MiscTrackingVendorVersion `json:"playerVendor,omitempty"`
}

// MiscTrackingSoftwareVersion represents a detailed software component version
// as returned by the GET /trackingSoftwareVersions endpoint.
type MiscTrackingSoftwareVersion struct {
	// TrackingSoftwareComponentID is the component identifier.
	TrackingSoftwareComponentID int `json:"trackingSoftwareComponentId"`
	// TrackingSoftwareComponentText is the component name.
	TrackingSoftwareComponentText string `json:"trackingSoftwareComponentText"`
	// TrackingSoftwareComponentDesc is the component description.
	TrackingSoftwareComponentDesc string `json:"trackingSoftwareComponentDesc"`
	// TrackingSoftwareComponentCode is the component code.
	TrackingSoftwareComponentCode string `json:"trackingSoftwareComponentCode"`
	// TrackingVendorID maps to the /trackingVendors endpoint.
	TrackingVendorID int `json:"trackingVendorId"`
	// TrackingVersionSoftwareNoteID is the release note identifier.
	TrackingVersionSoftwareNoteID int `json:"trackingVersionSoftwareNoteId"`
	// TrackingSoftwareComponentVersionText is the full version string.
	TrackingSoftwareComponentVersionText string `json:"trackingSoftwareComponentVersionText"`
	// TrackingVersionSoftwareNote contains release notes.
	TrackingVersionSoftwareNote string `json:"trackingVersionSoftwareNote"`
}

// MiscWeatherTrajectoryConfidence represents a weather-adjusted trajectory
// confidence level as returned by the GET /weatherTrajectoryConfidences endpoint.
// Uses "value" instead of "code" for the identifier.
type MiscWeatherTrajectoryConfidence struct {
	// Value is the confidence code (e.g., "HIGH", "LOW_B", "LOW_R").
	Value string `json:"value"`
	// Description is the human-readable reason.
	Description string `json:"description"`
}
