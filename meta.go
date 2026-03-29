package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// MetaService provides methods for accessing the meta/lookup endpoints of the
// MLB Stats API. These endpoints return reference data (enums, codes, types)
// used throughout the rest of the API. Most return bare JSON arrays with no
// query parameter support; the data changes rarely and is a good candidate
// for aggressive caching.
type MetaService struct {
	client *internalClient
}

// unmarshalBareArray is a helper for the majority of meta endpoints that return
// bare JSON arrays with no object wrapper.
func unmarshalBareArray[T any](body []byte, desc string) ([]T, error) {
	var items []T
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling %s response: %w", desc, err)
	}
	return items, nil
}

// GameTypes returns all game type codes (Regular Season, Spring Training, etc.).
// It wraps GET /api/v1/gameTypes.
func (s *MetaService) GameTypes(ctx context.Context) ([]models.MetaGameType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/gameTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaGameType](body, "game types")
}

// StatTypes returns all stat query types (season, career, gameLog, etc.).
// It wraps GET /api/v1/statTypes.
func (s *MetaService) StatTypes(ctx context.Context) ([]models.MetaStatType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/statTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaStatType](body, "stat types")
}

// StatGroups returns all stat groups (hitting, pitching, fielding, etc.).
// It wraps GET /api/v1/statGroups.
func (s *MetaService) StatGroups(ctx context.Context) ([]models.MetaStatGroup, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/statGroups")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaStatGroup](body, "stat groups")
}

// Positions returns all player positions.
// It wraps GET /api/v1/positions.
func (s *MetaService) Positions(ctx context.Context) ([]models.MetaPosition, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/positions")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaPosition](body, "positions")
}

// SituationCodes returns all situation/split codes used for statistical breakdowns.
// It wraps GET /api/v1/situationCodes.
func (s *MetaService) SituationCodes(ctx context.Context) ([]models.MetaSituationCode, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/situationCodes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaSituationCode](body, "situation codes")
}

// EventTypes returns all in-game event types.
// It wraps GET /api/v1/eventTypes.
func (s *MetaService) EventTypes(ctx context.Context) ([]models.MetaEventType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/eventTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaEventType](body, "event types")
}

// RosterTypes returns all roster type definitions.
// It wraps GET /api/v1/rosterTypes.
func (s *MetaService) RosterTypes(ctx context.Context) ([]models.MetaRosterType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/rosterTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaRosterType](body, "roster types")
}

// StandingsTypes returns all standings type definitions.
// It wraps GET /api/v1/standingsTypes.
func (s *MetaService) StandingsTypes(ctx context.Context) ([]models.MetaStandingsType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/standingsTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaStandingsType](body, "standings types")
}

// LeagueLeaderTypes returns all league leader statistical categories.
// It wraps GET /api/v1/leagueLeaderTypes.
func (s *MetaService) LeagueLeaderTypes(ctx context.Context) ([]models.MetaLeagueLeaderType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/leagueLeaderTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaLeagueLeaderType](body, "league leader types")
}

// BaseballStats returns the comprehensive list of all baseball statistics
// tracked by the API.
// It wraps GET /api/v1/baseballStats.
func (s *MetaService) BaseballStats(ctx context.Context) ([]models.MetaBaseballStat, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/baseballStats")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaBaseballStat](body, "baseball stats")
}

// Metrics returns all Statcast/tracking metrics.
// It wraps GET /api/v1/metrics.
func (s *MetaService) Metrics(ctx context.Context) ([]models.MetaMetric, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/metrics")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaMetric](body, "metrics")
}

// PitchTypes returns all pitch type codes (Fastball, Slider, etc.).
// It wraps GET /api/v1/pitchTypes.
func (s *MetaService) PitchTypes(ctx context.Context) ([]models.CodeDescription, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/pitchTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeDescription](body, "pitch types")
}

// PitchCodes returns all pitch result codes (ball, strike, foul, etc.).
// It wraps GET /api/v1/pitchCodes.
func (s *MetaService) PitchCodes(ctx context.Context) ([]models.MetaPitchCode, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/pitchCodes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaPitchCode](body, "pitch codes")
}

// HitTrajectories returns all batted ball trajectory types.
// It wraps GET /api/v1/hitTrajectories.
func (s *MetaService) HitTrajectories(ctx context.Context) ([]models.CodeDescription, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/hitTrajectories")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeDescription](body, "hit trajectories")
}

// RunnerDetailTypes returns all baserunning detail stat types.
// It wraps GET /api/v1/runnerDetailTypes.
func (s *MetaService) RunnerDetailTypes(ctx context.Context) ([]models.MetaRunnerDetailType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/runnerDetailTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaRunnerDetailType](body, "runner detail types")
}

// Languages returns all supported languages.
// It wraps GET /api/v1/languages.
func (s *MetaService) Languages(ctx context.Context) ([]models.MetaLanguage, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/languages")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaLanguage](body, "languages")
}

// Platforms returns all supported platforms.
// It wraps GET /api/v1/platforms.
func (s *MetaService) Platforms(ctx context.Context) ([]models.MetaPlatform, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/platforms")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaPlatform](body, "platforms")
}

// JobTypes returns all job types (umpires, coaching staff, front office, etc.).
// It wraps GET /api/v1/jobTypes.
func (s *MetaService) JobTypes(ctx context.Context) ([]models.MetaJobType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/jobTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaJobType](body, "job types")
}

// LogicalEvents returns all logical event codes for game feeds.
// It wraps GET /api/v1/logicalEvents.
func (s *MetaService) LogicalEvents(ctx context.Context) ([]models.MetaLogicalEvent, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/logicalEvents")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaLogicalEvent](body, "logical events")
}

// ReviewReasons returns all replay review reason codes.
// It wraps GET /api/v1/reviewReasons.
func (s *MetaService) ReviewReasons(ctx context.Context) ([]models.CodeDescription, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/reviewReasons")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeDescription](body, "review reasons")
}

// WindDirections returns all wind direction values for weather data.
// It wraps GET /api/v1/windDirection.
func (s *MetaService) WindDirections(ctx context.Context) ([]models.CodeDescription, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/windDirection")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeDescription](body, "wind directions")
}

// SkyConditions returns all sky condition values for weather data.
// It wraps GET /api/v1/sky.
func (s *MetaService) SkyConditions(ctx context.Context) ([]models.CodeDescription, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/sky")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeDescription](body, "sky conditions")
}

// ScheduleEventTypes returns all schedule event type codes.
// It wraps GET /api/v1/scheduleEventTypes.
func (s *MetaService) ScheduleEventTypes(ctx context.Context) ([]models.CodeName, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/scheduleEventTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeName](body, "schedule event types")
}

// ScheduleTypes returns all schedule type definitions.
// It wraps GET /api/v1/scheduleTypes.
//
// Note: this endpoint returns items with "id" and "description" fields, which
// map to the CodeDescription type's Code and Description fields respectively
// via the MetaGameType type.
func (s *MetaService) ScheduleTypes(ctx context.Context) ([]models.MetaGameType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/scheduleTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaGameType](body, "schedule types")
}

// GameStatuses returns all possible game status codes.
// It wraps GET /api/v1/gameStatus.
func (s *MetaService) GameStatuses(ctx context.Context) ([]models.MetaGameStatus, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/gameStatus")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaGameStatus](body, "game statuses")
}

// FreeGameTypes returns all free game promotion types.
// It wraps GET /api/v1/freeGameTypes.
func (s *MetaService) FreeGameTypes(ctx context.Context) ([]models.MetaFreeGameType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/freeGameTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaFreeGameType](body, "free game types")
}

// ViolationTypes returns all rule violation types (pitch timer, shift, etc.).
// It wraps GET /api/v1/violationTypes.
func (s *MetaService) ViolationTypes(ctx context.Context) ([]models.MetaViolationType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/violationTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaViolationType](body, "violation types")
}

// TransactionTypes returns all player transaction type codes.
// It wraps GET /api/v1/transactionTypes.
func (s *MetaService) TransactionTypes(ctx context.Context) ([]models.CodeDescription, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/transactionTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.CodeDescription](body, "transaction types")
}

// FielderDetailTypes returns all fielding detail stat types.
// It wraps GET /api/v1/fielderDetailTypes.
func (s *MetaService) FielderDetailTypes(ctx context.Context) ([]models.MetaFielderDetailType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/fielderDetailTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.MetaFielderDetailType](body, "fielder detail types")
}
