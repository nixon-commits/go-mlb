package models

// HomeRunDerby represents the complete response for a Home Run Derby event.
// Unlike most API responses, HRD responses do not include a copyright key.
type HomeRunDerby struct {
	// Info contains event metadata (name, date, venue, teams).
	Info HomeRunDerbyInfo `json:"info"`
	// Status contains the current derby state and configuration.
	Status HomeRunDerbyStatus `json:"status"`
	// Rounds contains round-by-round results. Each round may have Matchups
	// (bracket view) or Batters (pool view) depending on the endpoint used.
	Rounds []HomeRunDerbyRound `json:"rounds"`
	// Players contains full player objects for all participants, including
	// biographical data and pre-derby season stats.
	Players []Person `json:"players"`
}

// HomeRunDerbyInfo contains event metadata for a Home Run Derby.
type HomeRunDerbyInfo struct {
	// ID is the event ID (not a regular gamePk).
	ID int `json:"id"`
	// NonGameGuid is the UUID for the event.
	NonGameGuid string `json:"nonGameGuid"`
	// Name is the event display name.
	Name string `json:"name"`
	// EventType describes the event category (e.g., "A"/"All-Star Weekend Event").
	EventType CodeName `json:"eventType"`
	// EventDate is the ISO 8601 event date.
	EventDate string `json:"eventDate"`
	// EndDateTime is the ISO 8601 end date (absent in 2016-2018 data).
	EndDateTime *string `json:"endDateTime,omitempty"`
	// Venue is the event venue.
	Venue VenueReference `json:"venue"`
	// IsMultiDay indicates if the event spans multiple days (always false for HRD).
	IsMultiDay bool `json:"isMultiDay"`
	// IsPrimaryCalendar indicates if this is the primary calendar event.
	IsPrimaryCalendar bool `json:"isPrimaryCalendar"`
	// FileCode is an internal code (present in 2016-2019 data, absent later).
	FileCode *string `json:"fileCode,omitempty"`
	// EventNumber is the internal event number.
	EventNumber int `json:"eventNumber"`
	// PublicFacing indicates if the event is publicly visible.
	PublicFacing bool `json:"publicFacing"`
	// Teams lists all MLB team references participating.
	Teams []TeamReference `json:"teams"`
}

// HomeRunDerbyStatus contains the current state and configuration of a derby.
type HomeRunDerbyStatus struct {
	// State is the derby state (e.g., "Final" for completed derbies).
	State string `json:"state"`
	// CurrentRound is the current or last round number (1-3).
	CurrentRound int `json:"currentRound"`
	// CurrentRoundTimeLeft is the time remaining as a "M:SS" string.
	CurrentRoundTimeLeft string `json:"currentRoundTimeLeft"`
	// InTieBreaker indicates whether a tiebreaker is in progress.
	InTieBreaker bool `json:"inTieBreaker"`
	// TieBreakerNum is the current tiebreaker number (0 if none).
	TieBreakerNum int `json:"tieBreakerNum"`
	// ClockStopped indicates whether the clock is stopped.
	ClockStopped bool `json:"clockStopped"`
	// BonusTime indicates whether bonus time is active.
	BonusTime bool `json:"bonusTime"`
	// BonusDistanceNeededPerRound is the distance in feet needed to earn bonus time (2023+).
	BonusDistanceNeededPerRound *int `json:"bonusDistanceNeededPerRound,omitempty"`
	// BonusCountNeededPerRound is the number of qualifying HRs needed for bonus (2023+).
	BonusCountNeededPerRound *int `json:"bonusCountNeededPerRound,omitempty"`
	// PitchesInRound is the total pitches in the current round (2024+).
	PitchesInRound *int `json:"pitchesInRound,omitempty"`
	// PitchesRemaining is the pitches remaining in the current round (2024+).
	PitchesRemaining *int `json:"pitchesRemaining,omitempty"`
	// BonusOutsCurrent is the current bonus time outs count (2024+).
	BonusOutsCurrent *int `json:"bonusOutsCurrent,omitempty"`
	// BonusOutsTotal is the total bonus time outs allowed (2024+).
	BonusOutsTotal *int `json:"bonusOutsTotal,omitempty"`
	// BonusTypeOuts indicates whether bonus time uses outs vs timed (2024+).
	BonusTypeOuts *bool `json:"bonusTypeOuts,omitempty"`
}

// HomeRunDerbyRound represents a single round of the Home Run Derby.
type HomeRunDerbyRound struct {
	// Round is the round number (1, 2, or 3).
	Round int `json:"round"`
	// NumBatters is the number of batters in this round (2024+).
	NumBatters *int `json:"numBatters,omitempty"`
	// Type describes the round format: "Pool" or "Bracket" (2024+).
	Type *string `json:"type,omitempty"`
	// RoundTime is the time limit in seconds (2024+).
	RoundTime *int `json:"roundTime,omitempty"`
	// NumberOfPitches is the pitch limit for the round (2024+).
	NumberOfPitches *int `json:"numberOfPitches,omitempty"`
	// Matchups contains bracket-format pairings (present in bracket/default view).
	Matchups []HomeRunDerbyMatchup `json:"matchups,omitempty"`
	// Batters contains pool-format batter list (present in pool view).
	Batters []HomeRunDerbyBatter `json:"batters,omitempty"`
}

// HomeRunDerbyMatchup represents a bracket-format pairing of two batters.
type HomeRunDerbyMatchup struct {
	// TopSeed is the higher-seeded batter's round results.
	TopSeed HomeRunDerbyBatter `json:"topSeed"`
	// BottomSeed is the lower-seeded batter's round results.
	BottomSeed HomeRunDerbyBatter `json:"bottomSeed"`
}

// HomeRunDerbyBatter represents a batter's results in a single round.
type HomeRunDerbyBatter struct {
	// Started indicates whether the batter has started their turn.
	Started bool `json:"started"`
	// Complete indicates whether the batter has completed their turn.
	Complete bool `json:"complete"`
	// Winner indicates whether the batter won their matchup.
	Winner bool `json:"winner"`
	// Player is a minimal player reference (id, fullName, link).
	Player PersonReference `json:"player"`
	// TopDerbyHitData contains the best hit data for this batter in this round.
	TopDerbyHitData *HomeRunDerbyTopHit `json:"topDerbyHitData,omitempty"`
	// Hits contains all hit objects for this batter in this round.
	Hits []HomeRunDerbyHit `json:"hits,omitempty"`
	// Seed is the batter's seed number (1-8).
	Seed int `json:"seed"`
	// Order is the order of appearance in the round.
	Order int `json:"order"`
	// IsWinner indicates whether the batter won (duplicate of Winner).
	IsWinner bool `json:"isWinner"`
	// IsComplete indicates whether the turn is complete (duplicate of Complete).
	IsComplete bool `json:"isComplete"`
	// IsStarted indicates whether the turn has started (duplicate of Started).
	IsStarted bool `json:"isStarted"`
	// NumHomeRuns is the total home runs hit in this round.
	NumHomeRuns int `json:"numHomeRuns"`
}

// HomeRunDerbyTopHit contains summary data for a batter's best hit in a round.
type HomeRunDerbyTopHit struct {
	// LaunchSpeed is the exit velocity of the best hit in MPH.
	LaunchSpeed float64 `json:"launchSpeed"`
	// TotalDistance is the distance of the best hit in feet.
	TotalDistance float64 `json:"totalDistance"`
	// Coordinates is always an empty object for top hit data.
	Coordinates map[string]any `json:"coordinates"`
}

// HomeRunDerbyHit represents a single hit/pitch in the Home Run Derby.
type HomeRunDerbyHit struct {
	// BonusTime indicates whether this hit was during bonus time.
	BonusTime bool `json:"bonusTime"`
	// TieBreaker indicates whether this is a tiebreaker pitch.
	TieBreaker bool `json:"tieBreaker"`
	// HomeRun indicates whether the hit was a home run.
	HomeRun bool `json:"homeRun"`
	// HitData contains detailed metrics for this hit.
	HitData HomeRunDerbyHitData `json:"hitData"`
	// IsHomeRun is a duplicate of HomeRun.
	IsHomeRun bool `json:"isHomeRun"`
	// IsBonusTime is a duplicate of BonusTime.
	IsBonusTime bool `json:"isBonusTime"`
	// IsTieBreaker is a duplicate of TieBreaker.
	IsTieBreaker bool `json:"isTieBreaker"`
	// PlayID is the UUID for this play.
	PlayID string `json:"playId"`
	// TimeRemaining is the time remaining as a "M:SS" string.
	TimeRemaining string `json:"timeRemaining"`
	// TimeRemainingSeconds is the time remaining in seconds (absent in bonus/tiebreaker hits).
	TimeRemainingSeconds *int `json:"timeRemainingSeconds,omitempty"`
	// Time is the ISO 8601 timestamp of the hit (2019+, absent in earlier data).
	Time *string `json:"time,omitempty"`
	// BonusOutsCurrent is the current outs in bonus time (bonus hits only, 2024+).
	BonusOutsCurrent *int `json:"bonusOutsCurrent,omitempty"`
	// BonusOutsTotal is the total outs allowed in bonus time (bonus hits only, 2024+).
	BonusOutsTotal *int `json:"bonusOutsTotal,omitempty"`
	// TieBreakerNum identifies which tiebreaker round this hit belongs to (tiebreaker hits only).
	TieBreakerNum *int `json:"tieBreakerNum,omitempty"`
}

// HomeRunDerbyHitData contains detailed metrics for a single derby hit.
type HomeRunDerbyHitData struct {
	// LaunchSpeed is the exit velocity in MPH.
	LaunchSpeed float64 `json:"launchSpeed"`
	// LaunchAngle is the launch angle in degrees (high precision).
	LaunchAngle float64 `json:"launchAngle"`
	// TotalDistance is the total distance in feet.
	TotalDistance float64 `json:"totalDistance"`
	// Coordinates contains spatial position data.
	Coordinates HomeRunDerbyCoordinates `json:"coordinates"`
	// TrajectoryData contains polynomial trajectory coefficients.
	TrajectoryData *HomeRunDerbyTrajectory `json:"trajectoryData,omitempty"`
}

// HomeRunDerbyCoordinates contains spatial position data for a hit.
type HomeRunDerbyCoordinates struct {
	// CoordX is the spray chart X position (2019+).
	CoordX *float64 `json:"coordX,omitempty"`
	// CoordY is the spray chart Y position (2019+).
	CoordY *float64 `json:"coordY,omitempty"`
	// LandingPosX is the landing X position.
	LandingPosX float64 `json:"landingPosX"`
	// LandingPosY is the landing Y position.
	LandingPosY float64 `json:"landingPosY"`
}

// HomeRunDerbyTrajectory contains polynomial trajectory coefficients for a hit.
// Each polynomial is a 9-element array of 8th-degree polynomial coefficients.
type HomeRunDerbyTrajectory struct {
	// TrajectoryPolynomialX contains X-axis trajectory coefficients.
	TrajectoryPolynomialX []float64 `json:"trajectoryPolynomialX"`
	// TrajectoryPolynomialY contains Y-axis trajectory coefficients.
	TrajectoryPolynomialY []float64 `json:"trajectoryPolynomialY"`
	// TrajectoryPolynomialZ contains Z-axis trajectory coefficients.
	TrajectoryPolynomialZ []float64 `json:"trajectoryPolynomialZ"`
	// ValidTimeInterval is a 2-element [start, end] time interval in seconds (2019+).
	ValidTimeInterval []float64 `json:"validTimeInterval,omitempty"`
	// MeasuredTimeInterval is a 2-element [start, end] measured time interval in seconds (2019+).
	MeasuredTimeInterval []float64 `json:"measuredTimeInterval,omitempty"`
}
