package models

import "encoding/json"

// Linescore represents the inning-by-inning scoring summary for a game,
// including current game state and defensive/offensive lineup positions.
// Returned by GET /api/v1/game/{gamePk}/linescore and embedded in the
// live feed at liveData.linescore.
type Linescore struct {
	CurrentInning        *int              `json:"currentInning,omitempty"`
	CurrentInningOrdinal *string           `json:"currentInningOrdinal,omitempty"`
	InningState          *string           `json:"inningState,omitempty"`
	InningHalf           *string           `json:"inningHalf,omitempty"`
	IsTopInning          *bool             `json:"isTopInning,omitempty"`
	ScheduledInnings     *int              `json:"scheduledInnings,omitempty"`
	Innings              []LinescoreInning `json:"innings,omitempty"`
	Teams                LinescoreTeams    `json:"teams"`
	Defense              *LinescoreHalf    `json:"defense,omitempty"`
	Offense              *LinescoreHalf    `json:"offense,omitempty"`
	Balls                *int              `json:"balls,omitempty"`
	Strikes              *int              `json:"strikes,omitempty"`
	Outs                 *int              `json:"outs,omitempty"`
	// Note contains a game-level annotation (e.g., "Two out when winning run
	// scored."). Present on walkoff wins and other notable game situations.
	Note *string `json:"note,omitempty"`
}

// LinescoreInning represents one inning's scoring for both teams.
type LinescoreInning struct {
	Num        int                 `json:"num"`
	OrdinalNum string              `json:"ordinalNum"`
	Home       LinescoreInningTeam `json:"home"`
	Away       LinescoreInningTeam `json:"away"`
}

// LinescoreInningTeam represents one team's scoring in a single inning half.
// Runs is a pointer because the home team's bottom-half runs key is absent
// (not zero) when they don't bat (e.g., bottom of the 9th in a home win).
type LinescoreInningTeam struct {
	Runs       *int `json:"runs,omitempty"`
	Hits       *int `json:"hits,omitempty"`
	Errors     *int `json:"errors,omitempty"`
	LeftOnBase *int `json:"leftOnBase,omitempty"`
}

// LinescoreTeams holds the game totals for both teams.
type LinescoreTeams struct {
	Home *LinescoreTeamTotal `json:"home,omitempty"`
	Away *LinescoreTeamTotal `json:"away,omitempty"`
}

// LinescoreTeamTotal represents a team's aggregate game totals in the linescore.
// IsWinner is only present for completed games.
type LinescoreTeamTotal struct {
	Runs       *int  `json:"runs,omitempty"`
	Hits       *int  `json:"hits,omitempty"`
	Errors     *int  `json:"errors,omitempty"`
	LeftOnBase *int  `json:"leftOnBase,omitempty"`
	IsWinner   *bool `json:"isWinner,omitempty"`
}

// LinescoreHalf represents one side's lineup context in a linescore. Used for
// both defense and offense objects. Defense populates fielding positions
// (Catcher through Right); offense populates runner positions (First, Second,
// Third) only when runners are on base during live games. Both sides populate
// Batter, OnDeck, InHole, Pitcher, BattingOrder, and Team.
type LinescoreHalf struct {
	// Fielding positions (defense) / runner positions (offense).
	// For defense: the fielders at each position.
	// For offense: First/Second/Third are baserunners (present only when occupied).
	Pitcher   *PersonReference `json:"pitcher,omitempty"`
	Catcher   *PersonReference `json:"catcher,omitempty"`
	First     *PersonReference `json:"first,omitempty"`
	Second    *PersonReference `json:"second,omitempty"`
	Third     *PersonReference `json:"third,omitempty"`
	Shortstop *PersonReference `json:"shortstop,omitempty"`
	Left      *PersonReference `json:"left,omitempty"`
	Center    *PersonReference `json:"center,omitempty"`
	Right     *PersonReference `json:"right,omitempty"`

	// Batting lineup context.
	Batter       *PersonReference `json:"batter,omitempty"`
	OnDeck       *PersonReference `json:"onDeck,omitempty"`
	InHole       *PersonReference `json:"inHole,omitempty"`
	BattingOrder *int             `json:"battingOrder,omitempty"`
	Team         *TeamReference   `json:"team,omitempty"`
}

// BoxscoreStatGroup holds batting, pitching, and fielding stat blocks.
// Used at both the team level (TeamBoxscore.TeamStats) and player level
// (PlayerBoxscore.Stats, PlayerBoxscore.SeasonStats).
type BoxscoreStatGroup struct {
	Batting  *BoxscoreBattingStats  `json:"batting,omitempty"`
	Pitching *BoxscorePitchingStats `json:"pitching,omitempty"`
	Fielding *BoxscoreFieldingStats `json:"fielding,omitempty"`
}

// BoxscoreBattingStats contains batting statistics. Used at team-level (totals),
// player-game, and player-season levels. Fields not present at a given level
// unmarshal as nil. Rate stats (avg, obp, etc.) are strings because the API
// returns them as formatted strings (e.g., ".279", ".---").
type BoxscoreBattingStats struct {
	// Counting stats
	GamesPlayed          *int `json:"gamesPlayed,omitempty"`
	AirOuts              *int `json:"airOuts,omitempty"`
	AtBats               *int `json:"atBats,omitempty"`
	BaseOnBalls          *int `json:"baseOnBalls,omitempty"`
	CatchersInterference *int `json:"catchersInterference,omitempty"`
	CaughtStealing       *int `json:"caughtStealing,omitempty"`
	Doubles              *int `json:"doubles,omitempty"`
	FlyOuts              *int `json:"flyOuts,omitempty"`
	GroundIntoDoublePlay *int `json:"groundIntoDoublePlay,omitempty"`
	GroundIntoTriplePlay *int `json:"groundIntoTriplePlay,omitempty"`
	GroundOuts           *int `json:"groundOuts,omitempty"`
	HitByPitch           *int `json:"hitByPitch,omitempty"`
	Hits                 *int `json:"hits,omitempty"`
	HomeRuns             *int `json:"homeRuns,omitempty"`
	IntentionalWalks     *int `json:"intentionalWalks,omitempty"`
	LeftOnBase           *int `json:"leftOnBase,omitempty"`
	LineOuts             *int `json:"lineOuts,omitempty"`
	Pickoffs             *int `json:"pickoffs,omitempty"`
	PlateAppearances     *int `json:"plateAppearances,omitempty"`
	PopOuts              *int `json:"popOuts,omitempty"`
	RBI                  *int `json:"rbi,omitempty"`
	Runs                 *int `json:"runs,omitempty"`
	SacBunts             *int `json:"sacBunts,omitempty"`
	SacFlies             *int `json:"sacFlies,omitempty"`
	StolenBases          *int `json:"stolenBases,omitempty"`
	StrikeOuts           *int `json:"strikeOuts,omitempty"`
	TotalBases           *int `json:"totalBases,omitempty"`
	Triples              *int `json:"triples,omitempty"`

	// Rate/string stats (absent at some levels)
	Avg                      *string `json:"avg,omitempty"`
	OBP                      *string `json:"obp,omitempty"`
	SLG                      *string `json:"slg,omitempty"`
	OPS                      *string `json:"ops,omitempty"`
	BABIP                    *string `json:"babip,omitempty"`
	AtBatsPerHomeRun         *string `json:"atBatsPerHomeRun,omitempty"`
	CaughtStealingPercentage *string `json:"caughtStealingPercentage,omitempty"`
	GroundOutsToAirouts      *string `json:"groundOutsToAirouts,omitempty"`
	StolenBasePercentage     *string `json:"stolenBasePercentage,omitempty"`

	// Player-game-only fields
	Summary *string `json:"summary,omitempty"`
	Note    *string `json:"note,omitempty"`
}

// BoxscorePitchingStats contains pitching statistics. Used at team-level (totals),
// player-game, and player-season levels.
type BoxscorePitchingStats struct {
	// Counting stats
	GamesPlayed            *int `json:"gamesPlayed,omitempty"`
	GamesPitched           *int `json:"gamesPitched,omitempty"`
	GamesStarted           *int `json:"gamesStarted,omitempty"`
	GamesFinished          *int `json:"gamesFinished,omitempty"`
	CompleteGames          *int `json:"completeGames,omitempty"`
	Shutouts               *int `json:"shutouts,omitempty"`
	AirOuts                *int `json:"airOuts,omitempty"`
	AtBats                 *int `json:"atBats,omitempty"`
	Balks                  *int `json:"balks,omitempty"`
	Balls                  *int `json:"balls,omitempty"`
	BaseOnBalls            *int `json:"baseOnBalls,omitempty"`
	BattersFaced           *int `json:"battersFaced,omitempty"`
	BlownSaves             *int `json:"blownSaves,omitempty"`
	CatchersInterference   *int `json:"catchersInterference,omitempty"`
	CaughtStealing         *int `json:"caughtStealing,omitempty"`
	Doubles                *int `json:"doubles,omitempty"`
	EarnedRuns             *int `json:"earnedRuns,omitempty"`
	FlyOuts                *int `json:"flyOuts,omitempty"`
	GroundOuts             *int `json:"groundOuts,omitempty"`
	HitBatsmen             *int `json:"hitBatsmen,omitempty"`
	HitByPitch             *int `json:"hitByPitch,omitempty"`
	Hits                   *int `json:"hits,omitempty"`
	Holds                  *int `json:"holds,omitempty"`
	HomeRuns               *int `json:"homeRuns,omitempty"`
	InheritedRunners       *int `json:"inheritedRunners,omitempty"`
	InheritedRunnersScored *int `json:"inheritedRunnersScored,omitempty"`
	IntentionalWalks       *int `json:"intentionalWalks,omitempty"`
	LineOuts               *int `json:"lineOuts,omitempty"`
	Losses                 *int `json:"losses,omitempty"`
	NumberOfPitches        *int `json:"numberOfPitches,omitempty"`
	Outs                   *int `json:"outs,omitempty"`
	PassedBall             *int `json:"passedBall,omitempty"`
	Pickoffs               *int `json:"pickoffs,omitempty"`
	PitchesThrown          *int `json:"pitchesThrown,omitempty"`
	PopOuts                *int `json:"popOuts,omitempty"`
	RBI                    *int `json:"rbi,omitempty"`
	Runs                   *int `json:"runs,omitempty"`
	SacBunts               *int `json:"sacBunts,omitempty"`
	SacFlies               *int `json:"sacFlies,omitempty"`
	SaveOpportunities      *int `json:"saveOpportunities,omitempty"`
	Saves                  *int `json:"saves,omitempty"`
	StolenBases            *int `json:"stolenBases,omitempty"`
	StrikeOuts             *int `json:"strikeOuts,omitempty"`
	Strikes                *int `json:"strikes,omitempty"`
	Triples                *int `json:"triples,omitempty"`
	WildPitches            *int `json:"wildPitches,omitempty"`
	Wins                   *int `json:"wins,omitempty"`

	// Rate/string stats (absent at some levels)
	ERA                      *string `json:"era,omitempty"`
	WHIP                     *string `json:"whip,omitempty"`
	OBP                      *string `json:"obp,omitempty"`
	InningsPitched           *string `json:"inningsPitched,omitempty"`
	CaughtStealingPercentage *string `json:"caughtStealingPercentage,omitempty"`
	GroundOutsToAirouts      *string `json:"groundOutsToAirouts,omitempty"`
	HomeRunsPer9             *string `json:"homeRunsPer9,omitempty"`
	HitsPer9Inn              *string `json:"hitsPer9Inn,omitempty"`
	PitchesPerInning         *string `json:"pitchesPerInning,omitempty"`
	RunsScoredPer9           *string `json:"runsScoredPer9,omitempty"`
	StolenBasePercentage     *string `json:"stolenBasePercentage,omitempty"`
	StrikePercentage         *string `json:"strikePercentage,omitempty"`
	StrikeoutWalkRatio       *string `json:"strikeoutWalkRatio,omitempty"`
	StrikeoutsPer9Inn        *string `json:"strikeoutsPer9Inn,omitempty"`
	WalksPer9Inn             *string `json:"walksPer9Inn,omitempty"`
	WinPercentage            *string `json:"winPercentage,omitempty"`

	// Player-game-only fields
	Summary *string `json:"summary,omitempty"`
	Note    *string `json:"note,omitempty"`
}

// BoxscoreFieldingStats contains fielding statistics.
type BoxscoreFieldingStats struct {
	GamesStarted             *int    `json:"gamesStarted,omitempty"`
	Assists                  *int    `json:"assists,omitempty"`
	PutOuts                  *int    `json:"putOuts,omitempty"`
	Errors                   *int    `json:"errors,omitempty"`
	Chances                  *int    `json:"chances,omitempty"`
	PassedBall               *int    `json:"passedBall,omitempty"`
	Pickoffs                 *int    `json:"pickoffs,omitempty"`
	CaughtStealing           *int    `json:"caughtStealing,omitempty"`
	StolenBases              *int    `json:"stolenBases,omitempty"`
	Fielding                 *string `json:"fielding,omitempty"`
	CaughtStealingPercentage *string `json:"caughtStealingPercentage,omitempty"`
	StolenBasePercentage     *string `json:"stolenBasePercentage,omitempty"`
}

// Boxscore represents the full boxscore for a game.
// Returned by GET /api/v1/game/{gamePk}/boxscore and embedded in the
// live feed at liveData.boxscore.
type Boxscore struct {
	Teams         BoxscoreTeams  `json:"teams"`
	Officials     []Official     `json:"officials,omitempty"`
	Info          []InfoItem     `json:"info,omitempty"`
	PitchingNotes []string       `json:"pitchingNotes,omitempty"`
	TopPerformers []TopPerformer `json:"topPerformers,omitempty"`
}

// BoxscoreTeams holds the home and away team boxscores.
type BoxscoreTeams struct {
	Home *TeamBoxscore `json:"home,omitempty"`
	Away *TeamBoxscore `json:"away,omitempty"`
}

// TeamBoxscore represents one team's full boxscore data including team stats,
// per-player stats, lineup info, and game notes.
type TeamBoxscore struct {
	Team         *Team                     `json:"team,omitempty"`
	TeamStats    BoxscoreStatGroup         `json:"teamStats"`
	Players      map[string]PlayerBoxscore `json:"players,omitempty"`
	Batters      []int                     `json:"batters,omitempty"`
	Pitchers     []int                     `json:"pitchers,omitempty"`
	Bench        []int                     `json:"bench,omitempty"`
	Bullpen      []int                     `json:"bullpen,omitempty"`
	BattingOrder []int                     `json:"battingOrder,omitempty"`
	Info         []BoxscoreInfoSection     `json:"info,omitempty"`
	Note         []InfoItem                `json:"note,omitempty"`
}

// PlayerBoxscore represents a single player's boxscore entry with game stats,
// season stats, position, and game status.
type PlayerBoxscore struct {
	Person       PersonReference   `json:"person"`
	JerseyNumber *string           `json:"jerseyNumber,omitempty"`
	Position     *Position         `json:"position,omitempty"`
	Status       *CodeDescription  `json:"status,omitempty"`
	ParentTeamID *int              `json:"parentTeamId,omitempty"`
	BattingOrder *string           `json:"battingOrder,omitempty"`
	Stats        BoxscoreStatGroup `json:"stats"`
	SeasonStats  BoxscoreStatGroup `json:"seasonStats"`
	GameStatus   *PlayerGameStatus `json:"gameStatus,omitempty"`
	AllPositions []Position        `json:"allPositions,omitempty"`
}

// PlayerGameStatus indicates a player's current state in a live game.
type PlayerGameStatus struct {
	IsCurrentBatter  bool `json:"isCurrentBatter"`
	IsCurrentPitcher bool `json:"isCurrentPitcher"`
	IsOnBench        bool `json:"isOnBench"`
	IsSubstitute     bool `json:"isSubstitute"`
}

// Official represents an umpire or other game official.
type Official struct {
	Official     PersonReference `json:"official"`
	OfficialType string          `json:"officialType"`
}

// InfoItem represents a label/value pair used in game notes and team info.
// The Value field is optional — the date entry in boxscore info has only a label.
type InfoItem struct {
	Label string  `json:"label"`
	Value *string `json:"value,omitempty"`
}

// BoxscoreInfoSection represents a titled section of game notes (e.g., "BATTING",
// "BASERUNNING") with a list of label/value items.
type BoxscoreInfoSection struct {
	Title     string     `json:"title"`
	FieldList []InfoItem `json:"fieldList,omitempty"`
}

// TopPerformer identifies a standout player from the game (typically both
// starting pitchers and the best hitter).
type TopPerformer struct {
	Type              string         `json:"type"`
	Player            PlayerBoxscore `json:"player"`
	GameScore         *int           `json:"gameScore,omitempty"`
	PitchingGameScore *int           `json:"pitchingGameScore,omitempty"`
	HittingGameScore  *int           `json:"hittingGameScore,omitempty"`
}

// Count represents a balls/strikes/outs count. Used at the Play level (final count)
// and inside each PlayEvent (count after that event).
type Count struct {
	Balls   int `json:"balls"`
	Strikes int `json:"strikes"`
	Outs    int `json:"outs"`
}

// Coordinates3D represents a 3D point used in strike zone edge positioning.
type Coordinates3D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

// Violation represents a pitch timer or other rule violation on a no-pitch event.
type Violation struct {
	Type        string           `json:"type"`
	Description string           `json:"description"`
	Player      *PersonReference `json:"player,omitempty"`
}

// ReviewDetails contains information about a replay review. Appears at both
// the Play level and PlayEvent level.
type ReviewDetails struct {
	ChallengeTeamID *int             `json:"challengeTeamId,omitempty"`
	InProgress      bool             `json:"inProgress"`
	IsOverturned    bool             `json:"isOverturned"`
	Player          *PersonReference `json:"player,omitempty"`
	ReviewType      *string          `json:"reviewType,omitempty"`
}

// PlayMatchupSplits describes the batter/pitcher split context for a plate appearance.
type PlayMatchupSplits struct {
	Batter    string `json:"batter"`
	Pitcher   string `json:"pitcher"`
	MenOnBase string `json:"menOnBase"`
}

// RunnerMovement describes where a runner moved during a play.
// Base values are nil (batter), "1B", "2B", "3B", or "score".
type RunnerMovement struct {
	OriginBase *string `json:"originBase,omitempty"`
	Start      *string `json:"start,omitempty"`
	End        *string `json:"end,omitempty"`
	OutBase    *string `json:"outBase,omitempty"`
	IsOut      bool    `json:"isOut"`
	OutNumber  *int    `json:"outNumber,omitempty"`
}

// RunnerDetails contains event information for a specific runner's movement.
type RunnerDetails struct {
	Event              string           `json:"event"`
	EventType          string           `json:"eventType"`
	MovementReason     *string          `json:"movementReason,omitempty"`
	Runner             PersonReference  `json:"runner"`
	ResponsiblePitcher *PersonReference `json:"responsiblePitcher,omitempty"`
	IsScoringEvent     bool             `json:"isScoringEvent"`
	RBI                bool             `json:"rbi"`
	Earned             bool             `json:"earned"`
	TeamUnearned       bool             `json:"teamUnearned"`
	PlayIndex          int              `json:"playIndex"`
}

// RunnerCredit assigns fielding credit for a play involving a runner.
type RunnerCredit struct {
	Player   PersonReference `json:"player"`
	Position Position        `json:"position"`
	Credit   string          `json:"credit"`
}

// Runner represents one runner's movement, details, and fielding credits
// during a play.
type Runner struct {
	Movement RunnerMovement `json:"movement"`
	Details  RunnerDetails  `json:"details"`
	Credits  []RunnerCredit `json:"credits,omitempty"`
}

// PitchCoordinates contains Statcast tracking coordinate data for a pitch.
// pX/pZ are plate-crossing position (feet from center/ground) for strike zone plotting.
// x/y are pixel coordinates for strike zone graphic rendering.
// x0/y0/z0 are the release point. vX0/vY0/vZ0 are initial velocity. aX/aY/aZ are acceleration.
type PitchCoordinates struct {
	AX   *float64 `json:"aX,omitempty"`
	AY   *float64 `json:"aY,omitempty"`
	AZ   *float64 `json:"aZ,omitempty"`
	PfxX *float64 `json:"pfxX,omitempty"`
	PfxZ *float64 `json:"pfxZ,omitempty"`
	PX   *float64 `json:"pX,omitempty"`
	PZ   *float64 `json:"pZ,omitempty"`
	VX0  *float64 `json:"vX0,omitempty"`
	VY0  *float64 `json:"vY0,omitempty"`
	VZ0  *float64 `json:"vZ0,omitempty"`
	X    *float64 `json:"x,omitempty"`
	Y    *float64 `json:"y,omitempty"`
	X0   *float64 `json:"x0,omitempty"`
	Y0   *float64 `json:"y0,omitempty"`
	Z0   *float64 `json:"z0,omitempty"`
}

// PitchBreaks contains pitch movement data. BreakLength and BreakY are present
// in 2024 data but absent in 2026. All fields are optional.
type PitchBreaks struct {
	BreakAngle           *float64 `json:"breakAngle,omitempty"`
	BreakHorizontal      *float64 `json:"breakHorizontal,omitempty"`
	BreakLength          *float64 `json:"breakLength,omitempty"`
	BreakVertical        *float64 `json:"breakVertical,omitempty"`
	BreakVerticalInduced *float64 `json:"breakVerticalInduced,omitempty"`
	BreakY               *float64 `json:"breakY,omitempty"`
	SpinRate             *int     `json:"spinRate,omitempty"`
	SpinDirection        *int     `json:"spinDirection,omitempty"`
}

// StrikeZoneInfo contains detailed strike zone edge positioning data.
// Present in 2026+ games only; nil for earlier games.
type StrikeZoneInfo struct {
	BaseballDiameterInches *float64       `json:"baseballDiameterInches,omitempty"`
	DepthInches            *float64       `json:"depthInches,omitempty"`
	EdgeDistance           *float64       `json:"edgeDistance,omitempty"`
	EdgePositionBall       *Coordinates3D `json:"edgePositionBall,omitempty"`
	EdgePositionZone       *Coordinates3D `json:"edgePositionZone,omitempty"`
	IsStrike               *bool          `json:"isStrike,omitempty"`
	PlateX                 *float64       `json:"plateX,omitempty"`
	PlateY                 *float64       `json:"plateY,omitempty"`
	PlateZ                 *float64       `json:"plateZ,omitempty"`
	StrikeZoneBottom       *float64       `json:"strikeZoneBottom,omitempty"`
	StrikeZoneTop          *float64       `json:"strikeZoneTop,omitempty"`
	WidthInches            *float64       `json:"widthInches,omitempty"`
}

// PitchData contains Statcast pitch tracking data including speed, location,
// movement, and strike zone information. Covers both 2024-era fields
// (TypeConfidence) and 2026-era fields (StrikeZoneInfo, StrikeZoneDepth,
// StrikeZoneWidth). Fields absent in a given era unmarshal as nil.
type PitchData struct {
	StartSpeed       *float64          `json:"startSpeed,omitempty"`
	EndSpeed         *float64          `json:"endSpeed,omitempty"`
	StrikeZoneTop    *float64          `json:"strikeZoneTop,omitempty"`
	StrikeZoneBottom *float64          `json:"strikeZoneBottom,omitempty"`
	Coordinates      *PitchCoordinates `json:"coordinates,omitempty"`
	Breaks           *PitchBreaks      `json:"breaks,omitempty"`
	Zone             *int              `json:"zone,omitempty"`
	TypeConfidence   *float64          `json:"typeConfidence,omitempty"`
	PlateTime        *float64          `json:"plateTime,omitempty"`
	Extension        *float64          `json:"extension,omitempty"`
	StrikeZoneDepth  *float64          `json:"strikeZoneDepth,omitempty"`
	StrikeZoneWidth  *float64          `json:"strikeZoneWidth,omitempty"`
	StrikeZoneInfo   *StrikeZoneInfo   `json:"strikeZoneInfo,omitempty"`
}

// HitCoordinates contains spray chart pixel coordinates for a batted ball.
type HitCoordinates struct {
	CoordX *float64 `json:"coordX,omitempty"`
	CoordY *float64 `json:"coordY,omitempty"`
}

// HitData contains Statcast batted ball data. Only present on pitch events
// where IsInPlay is true.
type HitData struct {
	LaunchSpeed   *float64        `json:"launchSpeed,omitempty"`
	LaunchAngle   *float64        `json:"launchAngle,omitempty"`
	TotalDistance *float64        `json:"totalDistance,omitempty"`
	Trajectory    *string         `json:"trajectory,omitempty"`
	Hardness      *string         `json:"hardness,omitempty"`
	Location      *string         `json:"location,omitempty"`
	Coordinates   *HitCoordinates `json:"coordinates,omitempty"`
}

// PlayEventDetails contains the details for a play event. Fields vary by
// event type (pitch, action, pickoff, stepoff, no_pitch). Type-specific
// fields are pointers and nil when not applicable.
type PlayEventDetails struct {
	// Common (all types)
	Description string `json:"description"`
	IsOut       bool   `json:"isOut"`
	HasReview   bool   `json:"hasReview"`

	// Pitch
	Call       *CodeDescription `json:"call,omitempty"`
	Code       *string          `json:"code,omitempty"`
	BallColor  *string          `json:"ballColor,omitempty"`
	TrailColor *string          `json:"trailColor,omitempty"`
	IsInPlay   *bool            `json:"isInPlay,omitempty"`
	IsStrike   *bool            `json:"isStrike,omitempty"`
	IsBall     *bool            `json:"isBall,omitempty"`
	Type       *CodeDescription `json:"type,omitempty"`

	// Action
	Event         *string `json:"event,omitempty"`
	EventType     *string `json:"eventType,omitempty"`
	AwayScore     *int    `json:"awayScore,omitempty"`
	HomeScore     *int    `json:"homeScore,omitempty"`
	IsScoringPlay *bool   `json:"isScoringPlay,omitempty"`

	// Pitch — runner stealing
	RunnerGoing *bool `json:"runnerGoing,omitempty"`

	// Pickoff / stepoff
	FromCatcher      *bool `json:"fromCatcher,omitempty"`
	DisengagementNum *int  `json:"disengagementNum,omitempty"`

	// No-pitch
	Violation *Violation `json:"violation,omitempty"`
}

// PlayEvent represents a single event within a plate appearance. Five event
// types share this struct: "pitch", "action", "pickoff", "stepoff", "no_pitch".
// Type-specific fields use pointers and are nil when not applicable to the
// event's type.
type PlayEvent struct {
	// Common (all types)
	Type      string           `json:"type"`
	Index     int              `json:"index"`
	IsPitch   bool             `json:"isPitch"`
	Count     Count            `json:"count"`
	Details   PlayEventDetails `json:"details"`
	StartTime *string          `json:"startTime,omitempty"`
	EndTime   *string          `json:"endTime,omitempty"`
	PlayID    *string          `json:"playId,omitempty"`

	// Pitch-specific
	PitchData   *PitchData `json:"pitchData,omitempty"`
	HitData     *HitData   `json:"hitData,omitempty"`
	PitchNumber *int       `json:"pitchNumber,omitempty"`

	// Action-specific
	Player            *PersonReference `json:"player,omitempty"`
	IsSubstitution    *bool            `json:"isSubstitution,omitempty"`
	Position          *Position        `json:"position,omitempty"`
	ReplacedPlayer    *PersonReference `json:"replacedPlayer,omitempty"`
	BattingOrder      *string          `json:"battingOrder,omitempty"`
	IsBaseRunningPlay *bool            `json:"isBaseRunningPlay,omitempty"`
	ActionPlayID      *string          `json:"actionPlayId,omitempty"`
	Base              *int             `json:"base,omitempty"`

	// Review (can appear on pitch events)
	ReviewDetails *ReviewDetails `json:"reviewDetails,omitempty"`
}

// HotColdZone represents one zone in a batter's hot/cold zone display.
type HotColdZone struct {
	Zone  string `json:"zone"`
	Color string `json:"color"`
	Temp  string `json:"temp"`
	Value string `json:"value"`
}

// HotColdZoneSplitStat contains the stat name and zone data for one split.
type HotColdZoneSplitStat struct {
	Name  string        `json:"name"`
	Zones []HotColdZone `json:"zones,omitempty"`
}

// HotColdZoneSplit wraps one split's stat data.
type HotColdZoneSplit struct {
	Stat HotColdZoneSplitStat `json:"stat"`
}

// HotColdZoneStat contains one stat group's hot/cold zone data.
type HotColdZoneStat struct {
	Group      *StatDisplayType   `json:"group,omitempty"`
	Type       *StatDisplayType   `json:"type,omitempty"`
	Exemptions []any              `json:"exemptions,omitempty"`
	Splits     []HotColdZoneSplit `json:"splits,omitempty"`
}

// HotColdZoneStats contains batter hot/cold zone statistics.
type HotColdZoneStats struct {
	Stats []HotColdZoneStat `json:"stats,omitempty"`
}

// PlayMatchup describes the batter-pitcher matchup for a plate appearance.
type PlayMatchup struct {
	Batter                 PersonReference    `json:"batter"`
	BatSide                CodeDescription    `json:"batSide"`
	Pitcher                PersonReference    `json:"pitcher"`
	PitchHand              CodeDescription    `json:"pitchHand"`
	PostOnFirst            *PersonReference   `json:"postOnFirst,omitempty"`
	PostOnSecond           *PersonReference   `json:"postOnSecond,omitempty"`
	PostOnThird            *PersonReference   `json:"postOnThird,omitempty"`
	BatterHotColdZones     []any              `json:"batterHotColdZones,omitempty"`
	PitcherHotColdZones    []any              `json:"pitcherHotColdZones,omitempty"`
	BatterHotColdZoneStats *HotColdZoneStats  `json:"batterHotColdZoneStats,omitempty"`
	Splits                 *PlayMatchupSplits `json:"splits,omitempty"`
}

// PlayResult contains the outcome of a plate appearance.
type PlayResult struct {
	Type        *string `json:"type,omitempty"`
	Event       *string `json:"event,omitempty"`
	EventType   *string `json:"eventType,omitempty"`
	Description *string `json:"description,omitempty"`
	RBI         *int    `json:"rbi,omitempty"`
	AwayScore   *int    `json:"awayScore,omitempty"`
	HomeScore   *int    `json:"homeScore,omitempty"`
	IsOut       bool    `json:"isOut"`
}

// PlayAbout contains timing and state information for a plate appearance.
type PlayAbout struct {
	AtBatIndex       int    `json:"atBatIndex"`
	HalfInning       string `json:"halfInning"`
	IsTopInning      bool   `json:"isTopInning"`
	Inning           int    `json:"inning"`
	StartTime        string `json:"startTime"`
	EndTime          string `json:"endTime"`
	IsComplete       bool   `json:"isComplete"`
	IsScoringPlay    bool   `json:"isScoringPlay"`
	HasReview        bool   `json:"hasReview"`
	HasOut           bool   `json:"hasOut"`
	CaptivatingIndex *int   `json:"captivatingIndex,omitempty"`
}

// Play represents a single plate appearance with its result, matchup,
// pitch-by-pitch events, and runner movements. This is the core reusable
// type shared by playByPlay, the live feed, winProbability, and withMetrics.
type Play struct {
	Result        PlayResult     `json:"result"`
	About         PlayAbout      `json:"about"`
	Count         Count          `json:"count"`
	Matchup       PlayMatchup    `json:"matchup"`
	Runners       []Runner       `json:"runners,omitempty"`
	PlayEvents    []PlayEvent    `json:"playEvents,omitempty"`
	PitchIndex    []int          `json:"pitchIndex,omitempty"`
	ActionIndex   []int          `json:"actionIndex,omitempty"`
	RunnerIndex   []int          `json:"runnerIndex,omitempty"`
	AtBatIndex    int            `json:"atBatIndex"`
	PlayEndTime   *string        `json:"playEndTime,omitempty"`
	ReviewDetails *ReviewDetails `json:"reviewDetails,omitempty"`
}

// InningHitCoordinates contains spray chart pixel coordinates for hits
// in the playsByInning structure. Uses x/y keys (different from HitCoordinates
// which uses coordX/coordY).
type InningHitCoordinates struct {
	X *float64 `json:"x,omitempty"`
	Y *float64 `json:"y,omitempty"`
}

// InningHit represents a batted ball in the playsByInning hits array.
// Includes both hits and outs (type "H" = hit, "O" = out).
type InningHit struct {
	Team        TeamReference         `json:"team"`
	Inning      int                   `json:"inning"`
	Pitcher     PersonReference       `json:"pitcher"`
	Batter      PersonReference       `json:"batter"`
	Coordinates *InningHitCoordinates `json:"coordinates,omitempty"`
	Type        string                `json:"type"`
	Description string                `json:"description"`
}

// InningHits holds the batted balls for both teams in an inning.
type InningHits struct {
	Away []InningHit `json:"away,omitempty"`
	Home []InningHit `json:"home,omitempty"`
}

// PlaysByInning groups plays by inning with indices into the allPlays array
// and spray chart hit data.
type PlaysByInning struct {
	StartIndex int         `json:"startIndex"`
	EndIndex   int         `json:"endIndex"`
	Top        []int       `json:"top,omitempty"`
	Bottom     []int       `json:"bottom,omitempty"`
	Hits       *InningHits `json:"hits,omitempty"`
}

// PlayByPlayResponse is the top-level response from the playByPlay endpoint.
type PlayByPlayResponse struct {
	AllPlays      []Play          `json:"allPlays,omitempty"`
	CurrentPlay   *Play           `json:"currentPlay,omitempty"`
	ScoringPlays  []int           `json:"scoringPlays,omitempty"`
	PlaysByInning []PlaysByInning `json:"playsByInning,omitempty"`
}

// LiveFeedResponse is the top-level response from the live feed endpoint.
// Returned by GET /api/v1.1/game/{gamePk}/feed/live and also used as the
// snapshot type for DiffPatch responses.
type LiveFeedResponse struct {
	GamePk   int              `json:"gamePk"`
	Link     string           `json:"link"`
	MetaData LiveFeedMetaData `json:"metaData"`
	GameData GameData         `json:"gameData"`
	LiveData LiveData         `json:"liveData"`
}

// LiveFeedMetaData contains polling hints and event information for the live feed.
// TimeStamp format is YYYYMMDD_HHMMSS. Wait is the suggested polling interval
// in seconds (always 10 in practice).
type LiveFeedMetaData struct {
	Wait          int      `json:"wait"`
	TimeStamp     string   `json:"timeStamp"`
	GameEvents    []string `json:"gameEvents"`
	LogicalEvents []string `json:"logicalEvents"`
}

// LiveData contains all dynamic game data: plays, linescore, boxscore,
// decisions, and leaders.
type LiveData struct {
	Plays     PlayByPlayResponse `json:"plays"`
	Linescore Linescore          `json:"linescore"`
	Boxscore  Boxscore           `json:"boxscore"`
	Decisions *Decisions         `json:"decisions,omitempty"`
	Leaders   *Leaders           `json:"leaders,omitempty"`
}

// Decisions contains win/loss/save pitcher decisions. Only present for
// completed games. Save may be absent even when Winner and Loser are present.
type Decisions struct {
	Winner *PersonReference `json:"winner,omitempty"`
	Loser  *PersonReference `json:"loser,omitempty"`
	Save   *PersonReference `json:"save,omitempty"`
}

// Leaders contains game leader data for hit distance, hit speed, and pitch speed.
// These are typically empty objects in practice; json.RawMessage preserves the
// raw JSON until populated data is observed and can be properly typed.
type Leaders struct {
	HitDistance json.RawMessage `json:"hitDistance,omitempty"`
	HitSpeed    json.RawMessage `json:"hitSpeed,omitempty"`
	PitchSpeed  json.RawMessage `json:"pitchSpeed,omitempty"`
}

// GameData contains static and semi-static game information including teams,
// players, venue, weather, and game metadata.
type GameData struct {
	Game              GameDataGame          `json:"game"`
	DateTime          GameDateTime          `json:"datetime"`
	Status            GameStatus            `json:"status"`
	Teams             GameDataTeams         `json:"teams"`
	Players           map[string]Person     `json:"players"`
	Venue             Venue                 `json:"venue"`
	Weather           *GameWeather          `json:"weather,omitempty"`
	GameInfo          *GameInfo             `json:"gameInfo,omitempty"`
	Review            *GameReview           `json:"review,omitempty"`
	Flags             *GameFlags            `json:"flags,omitempty"`
	ProbablePitchers  *GameProbablePitchers `json:"probablePitchers,omitempty"`
	OfficialScorer    *PersonReference      `json:"officialScorer,omitempty"`
	PrimaryDatacaster *PersonReference      `json:"primaryDatacaster,omitempty"`
	OfficialVenue     *VenueReference       `json:"officialVenue,omitempty"`
	MoundVisits       *GameMoundVisits      `json:"moundVisits,omitempty"`
	Alerts            []any                 `json:"alerts,omitempty"`
}

// GameDataGame contains game identity metadata.
type GameDataGame struct {
	Pk              int    `json:"pk"`
	Type            string `json:"type"`
	DoubleHeader    string `json:"doubleHeader"`
	ID              string `json:"id"`
	GamedayType     string `json:"gamedayType"`
	Tiebreaker      string `json:"tiebreaker"`
	GameNumber      int    `json:"gameNumber"`
	CalendarEventID string `json:"calendarEventID"`
	Season          string `json:"season"`
	SeasonDisplay   string `json:"seasonDisplay"`
}

// GameDateTime contains game timing information. OriginalDate and OfficialDate
// may differ for postponed or rescheduled games. Time and AMPM are in the
// venue's local timezone.
type GameDateTime struct {
	DateTime     string `json:"dateTime"`
	OriginalDate string `json:"originalDate"`
	OfficialDate string `json:"officialDate"`
	DayNight     string `json:"dayNight"`
	Time         string `json:"time"`
	AMPM         string `json:"ampm"`
}

// GameStatus represents the current state of a game. Key states:
// Final (F), In Progress (I), Preview/Pre-Game (P), Unknown (X).
type GameStatus struct {
	AbstractGameState string `json:"abstractGameState"`
	CodedGameState    string `json:"codedGameState"`
	DetailedState     string `json:"detailedState"`
	StatusCode        string `json:"statusCode"`
	StartTimeTBD      bool   `json:"startTimeTBD"`
	AbstractGameCode  string `json:"abstractGameCode"`
}

// GameDataTeams holds the away and home team data in the live feed.
// Uses the full Team type — the live feed includes complete team details
// with season records.
type GameDataTeams struct {
	Away Team `json:"away"`
	Home Team `json:"home"`
}

// GameReview contains challenge/review status for both teams.
type GameReview struct {
	HasChallenges bool           `json:"hasChallenges"`
	Away          GameReviewTeam `json:"away"`
	Home          GameReviewTeam `json:"home"`
}

// GameReviewTeam contains challenge usage for one team.
type GameReviewTeam struct {
	Used      int `json:"used"`
	Remaining int `json:"remaining"`
}

// GameProbablePitchers contains the probable starting pitchers for both teams.
type GameProbablePitchers struct {
	Away *PersonReference `json:"away,omitempty"`
	Home *PersonReference `json:"home,omitempty"`
}

// GameMoundVisits contains mound visit usage for both teams.
type GameMoundVisits struct {
	Away GameMoundVisitTeam `json:"away"`
	Home GameMoundVisitTeam `json:"home"`
}

// GameMoundVisitTeam contains mound visit usage for one team.
type GameMoundVisitTeam struct {
	Used      int `json:"used"`
	Remaining int `json:"remaining"`
}

// DiffPatchResponseType indicates what kind of response the diffPatch endpoint returned.
type DiffPatchResponseType int

const (
	// DiffPatchEmpty indicates the response was an empty array — nothing changed
	// since the requested timecode.
	DiffPatchEmpty DiffPatchResponseType = iota
	// DiffPatchPatches indicates the response contains RFC 6902 JSON Patch
	// operations. This occurs when the timestamp gap is 1-4 intervals and no
	// fullUpdate checkpoint falls in the range.
	DiffPatchPatches
	// DiffPatchSnapshot indicates the response is a full game state snapshot.
	// This occurs when the gap is >=5 intervals, a fullUpdate checkpoint is
	// in the range, or only startTimecode/endTimecode (not both) is provided.
	DiffPatchSnapshot
)

// DiffPatchResponse represents the polymorphic response from the diffPatch endpoint.
// Check Type to determine which field is populated:
//   - DiffPatchEmpty: neither Patches nor Snapshot is populated
//   - DiffPatchPatches: Patches contains the RFC 6902 diff operations
//   - DiffPatchSnapshot: Snapshot contains the full game state
type DiffPatchResponse struct {
	Type     DiffPatchResponseType
	Patches  []DiffPatchEntry
	Snapshot *LiveFeedResponse
}

// DiffPatchEntry represents one timestamp interval's diff operations.
type DiffPatchEntry struct {
	Diff []DiffPatchOp `json:"diff"`
}

// DiffPatchOp is a single RFC 6902 JSON Patch operation.
// Op is one of "replace", "add", "remove", or "copy".
// Path uses JSON Pointer format (RFC 6901).
// Value is the raw JSON value for "replace" and "add" operations.
// From is the source path for "copy" operations.
type DiffPatchOp struct {
	Op    string          `json:"op"`
	Path  string          `json:"path"`
	Value json.RawMessage `json:"value,omitempty"`
	From  string          `json:"from,omitempty"`
}
