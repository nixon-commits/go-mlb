package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// MiscService provides methods for accessing additional lookup and configuration
// endpoints of the MLB Stats API. These endpoints return reference data not
// covered by the MetaService. Most return bare JSON arrays with no query
// parameter support.
type MiscService struct {
	client *internalClient
}

// PlayerStatusCodes returns all player roster status codes.
// It wraps GET /api/v1/playerStatusCodes.
func (s *MiscService) PlayerStatusCodes(ctx context.Context) ([]models.CodeDescription, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/playerStatusCodes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeDescription](body, "player status codes")
}

// RuleSettings returns all configurable game rule settings.
// It wraps GET /api/v1/ruleSettings.
func (s *MiscService) RuleSettings(ctx context.Context) ([]models.MiscRuleSetting, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/ruleSettings")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscRuleSetting](body, "rule settings")
}

// RoofTypes returns all roof/panel configuration values.
// It wraps GET /api/v1/roofTypes.
func (s *MiscService) RoofTypes(ctx context.Context) ([]models.MiscRoofType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/roofTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscRoofType](body, "roof types")
}

// GamedayTypes returns all Gameday data coverage levels.
// It wraps GET /api/v1/gamedayTypes.
func (s *MiscService) GamedayTypes(ctx context.Context) ([]models.CodeDescription, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/gamedayTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeDescription](body, "gameday types")
}

// MediaStates returns all media broadcast states.
// It wraps GET /api/v1/mediaState.
func (s *MiscService) MediaStates(ctx context.Context) ([]models.MiscMediaState, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/mediaState")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscMediaState](body, "media states")
}

// BroadcastAvailability returns all broadcast availability classifications.
// It wraps GET /api/v1/broadcastAvailability.
func (s *MiscService) BroadcastAvailability(ctx context.Context) ([]models.MiscBroadcastAvailability, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/broadcastAvailability")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscBroadcastAvailability](body, "broadcast availability")
}

// VideoResolutionTypes returns all video resolution classifications.
// It wraps GET /api/v1/videoResolutionTypes.
func (s *MiscService) VideoResolutionTypes(ctx context.Context) ([]models.MiscVideoResolution, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/videoResolutionTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscVideoResolution](body, "video resolution types")
}

// ColorSpaceTypes returns all color space classifications.
// It wraps GET /api/v1/colorSpaceTypes.
func (s *MiscService) ColorSpaceTypes(ctx context.Context) ([]models.MiscColorSpace, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/colorSpaceTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscColorSpace](body, "color space types")
}

// CoachingVideoTypes returns all camera angle identifiers for coaching video feeds.
// It wraps GET /api/v1/coachingVideoTypes.
//
// Unlike other lookup endpoints, this returns bare strings (not objects).
func (s *MiscService) CoachingVideoTypes(ctx context.Context) ([]string, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/coachingVideoTypes")
	if err != nil {
		return nil, err
	}
	var types []string
	if err := json.Unmarshal(body, &types); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling coaching video types response: %w", err)
	}
	return types, nil
}

// MoundVisitTypes returns all mound visit type codes.
// It wraps GET /api/v1/moundVisitTypes.
func (s *MiscService) MoundVisitTypes(ctx context.Context) ([]models.CodeDescription, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/moundVisitTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeDescription](body, "mound visit types")
}

// PerformerTypes returns all performer types for schedule events.
// It wraps GET /api/v1/performerTypes.
func (s *MiscService) PerformerTypes(ctx context.Context) ([]models.MiscPerformerType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/performerTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscPerformerType](body, "performer types")
}

// SortModifiers returns all aggregation/sort modifiers for statistical queries.
// It wraps GET /api/v1/sortModifiers.
func (s *MiscService) SortModifiers(ctx context.Context) ([]models.CodeDescription, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/sortModifiers")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeDescription](body, "sort modifiers")
}

// StatFields returns all stat field categories.
// It wraps GET /api/v1/statFields.
func (s *MiscService) StatFields(ctx context.Context) ([]models.MiscStatField, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/statFields")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscStatField](body, "stat fields")
}

// StatcastPositionTypes returns all Statcast tracking position types.
// It wraps GET /api/v1/statcastPositionTypes.
func (s *MiscService) StatcastPositionTypes(ctx context.Context) ([]models.MiscStatcastPosition, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/statcastPositionTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscStatcastPosition](body, "statcast position types")
}

// EventStatuses returns all schedule event status codes.
// It wraps GET /api/v1/eventStatus.
func (s *MiscService) EventStatuses(ctx context.Context) ([]models.MiscEventStatus, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/eventStatus")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscEventStatus](body, "event statuses")
}

// DraftTypes returns all draft type codes.
// It wraps GET /api/v1/draftTypes.
func (s *MiscService) DraftTypes(ctx context.Context) ([]models.CodeDescription, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/draftTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeDescription](body, "draft types")
}

// MilestoneTypes returns all milestone type definitions.
// It wraps GET /api/v1/milestoneTypes.
func (s *MiscService) MilestoneTypes(ctx context.Context) ([]models.MiscMilestoneType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/milestoneTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscMilestoneType](body, "milestone types")
}

// MilestoneDurations returns all milestone duration definitions.
// It wraps GET /api/v1/milestoneDurations.
func (s *MiscService) MilestoneDurations(ctx context.Context) ([]models.MiscMilestoneDuration, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/milestoneDurations")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscMilestoneDuration](body, "milestone durations")
}

// MilestoneStatistics returns all statistics tracked for milestone achievements.
// It wraps GET /api/v1/milestoneStatistics.
func (s *MiscService) MilestoneStatistics(ctx context.Context) ([]models.MiscMilestoneStatistic, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/milestoneStatistics")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscMilestoneStatistic](body, "milestone statistics")
}

// TrackingVendors returns all tracking system vendors.
// It wraps GET /api/v1/trackingVendors.
func (s *MiscService) TrackingVendors(ctx context.Context) ([]models.MiscTrackingVendor, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/trackingVendors")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscTrackingVendor](body, "tracking vendors")
}

// TrackingSystemOwners returns all tracking system owners.
// It wraps GET /api/v1/trackingSystemOwners.
func (s *MiscService) TrackingSystemOwners(ctx context.Context) ([]models.MiscTrackingSystemOwner, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/trackingSystemOwners")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscTrackingSystemOwner](body, "tracking system owners")
}

// TrackingVersions returns all tracking system configuration versions.
// It wraps GET /api/v1/trackingVersions.
func (s *MiscService) TrackingVersions(ctx context.Context) ([]models.MiscTrackingVersion, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/trackingVersions")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscTrackingVersion](body, "tracking versions")
}

// TrackingSoftwareVersions returns all detailed tracking software component versions.
// It wraps GET /api/v1/trackingSoftwareVersions.
func (s *MiscService) TrackingSoftwareVersions(ctx context.Context) ([]models.MiscTrackingSoftwareVersion, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/trackingSoftwareVersions")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscTrackingSoftwareVersion](body, "tracking software versions")
}

// WeatherTrajectoryConfidences returns all weather-adjusted trajectory confidence levels.
// It wraps GET /api/v1/weatherTrajectoryConfidences.
func (s *MiscService) WeatherTrajectoryConfidences(ctx context.Context) ([]models.MiscWeatherTrajectoryConfidence, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/weatherTrajectoryConfidences")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MiscWeatherTrajectoryConfidence](body, "weather trajectory confidences")
}
