package models

// ScheduleResponse is the response from schedule endpoints, grouping games by date.
// Unlike simpler endpoints, this preserves the date-grouped structure because the
// grouping is meaningful — callers querying date ranges need to know which games
// belong to which date.
type ScheduleResponse struct {
	// TotalItems is the total number of items across all dates.
	TotalItems int `json:"totalItems"`
	// TotalEvents is the total number of non-game events across all dates.
	TotalEvents int `json:"totalEvents"`
	// TotalGames is the total number of games across all dates.
	TotalGames int `json:"totalGames"`
	// TotalGamesInProgress is the number of games currently in progress.
	TotalGamesInProgress int `json:"totalGamesInProgress"`
	// Wait is the recommended polling interval in seconds (postseason endpoints only).
	Wait *int `json:"wait,omitempty"`
	// Dates contains one entry per date with that date's games and events.
	Dates []ScheduleDate `json:"dates"`
}

// PostseasonSeriesResponse is the response from the postseason series endpoint,
// which organizes games by series rather than by date.
type PostseasonSeriesResponse struct {
	// TotalItems is the total number of items.
	TotalItems int `json:"totalItems"`
	// TotalEvents is the total number of non-game events.
	TotalEvents int `json:"totalEvents"`
	// TotalGames is the total number of games.
	TotalGames int `json:"totalGames"`
	// TotalGamesInProgress is the number of games currently in progress.
	TotalGamesInProgress int `json:"totalGamesInProgress"`
	// Wait is the recommended polling interval in seconds.
	Wait *int `json:"wait,omitempty"`
	// Series contains one entry per postseason series.
	Series []PostseasonSeriesEntry `json:"series"`
}

// ScheduleDate represents a single date's worth of games and events.
type ScheduleDate struct {
	// Date is the calendar date in YYYY-MM-DD format.
	Date string `json:"date"`
	// TotalItems is the total number of items for this date.
	TotalItems int `json:"totalItems"`
	// TotalEvents is the number of non-game events for this date.
	TotalEvents int `json:"totalEvents"`
	// TotalGames is the number of games for this date.
	TotalGames int `json:"totalGames"`
	// TotalGamesInProgress is the number of in-progress games for this date.
	TotalGamesInProgress int `json:"totalGamesInProgress"`
	// Games contains the games scheduled for this date.
	Games []ScheduleGame `json:"games"`
	// Events contains non-game events for this date (ballpark tours, etc.).
	Events []ScheduleEvent `json:"events,omitempty"`
}

// ScheduleGame represents a single game in a schedule response. Fields use pointer
// types where the API conditionally omits them based on game state (future games
// lack scores, postseason games have extra fields, hydration adds nested objects).
type ScheduleGame struct {
	// GamePk is the unique game identifier.
	GamePk int `json:"gamePk"`
	// GameGuid is the globally unique game identifier.
	GameGuid string `json:"gameGuid"`
	// Link is the API path for the full game resource.
	Link string `json:"link"`
	// GameType is the type of game (R=regular, P=postseason, S=spring, etc.).
	GameType string `json:"gameType"`
	// Season is the season year.
	Season string `json:"season"`
	// GameDate is the scheduled game time in ISO 8601 UTC format.
	GameDate string `json:"gameDate"`
	// OfficialDate is the official game date in YYYY-MM-DD format.
	OfficialDate string `json:"officialDate"`
	// GameNumber is the game number (1 or 2 for doubleheaders).
	GameNumber int `json:"gameNumber"`
	// Status contains the current game state.
	Status ScheduleGameStatus `json:"status"`
	// Teams contains the away and home team entries.
	Teams ScheduleGameTeams `json:"teams"`
	// Venue is the ballpark for this game.
	Venue VenueReference `json:"venue"`
	// Content holds a link to game content.
	Content *ScheduleGameContent `json:"content,omitempty"`
	// DayNight indicates whether the game is a day or night game.
	DayNight *string `json:"dayNight,omitempty"`
	// ScheduledInnings is the number of scheduled innings (usually 9).
	ScheduledInnings *int `json:"scheduledInnings,omitempty"`
	// DoubleHeader indicates doubleheader status: "N" (no), "Y" (traditional), "S" (split).
	DoubleHeader string `json:"doubleHeader"`
	// Tiebreaker indicates if this is a tiebreaker game: "Y" or "N".
	Tiebreaker string `json:"tiebreaker"`
	// InningBreakLength is the break length between innings in seconds.
	InningBreakLength *int `json:"inningBreakLength,omitempty"`
	// GamesInSeries is the total games in the series.
	GamesInSeries *int `json:"gamesInSeries,omitempty"`
	// SeriesGameNumber is this game's number in the series.
	SeriesGameNumber *int `json:"seriesGameNumber,omitempty"`
	// SeriesDescription describes the series (e.g., "Regular Season").
	SeriesDescription *string `json:"seriesDescription,omitempty"`
	// Description is a postseason game description (e.g., "World Series Game 1").
	Description *string `json:"description,omitempty"`
	// IsFeaturedGame indicates if this is the featured postseason game.
	IsFeaturedGame *bool `json:"isFeaturedGame,omitempty"`
	// IsTie indicates if the game ended in a tie.
	IsTie *bool `json:"isTie,omitempty"`
	// PublicFacing indicates if this game is publicly visible.
	PublicFacing *bool `json:"publicFacing,omitempty"`
	// ReverseHomeAwayStatus indicates if home/away is reversed.
	ReverseHomeAwayStatus *bool `json:"reverseHomeAwayStatus,omitempty"`
	// IfNecessary indicates if this game is "if necessary" ("Y" or "N").
	IfNecessary string `json:"ifNecessary,omitempty"`
	// IfNecessaryDescription describes the if-necessary condition.
	IfNecessaryDescription *string `json:"ifNecessaryDescription,omitempty"`
	// Linescore is the inning-by-inning scoring summary (hydrate=linescore).
	Linescore *Linescore `json:"linescore,omitempty"`
	// Decisions holds winning/losing/save pitchers (hydrate=decisions).
	Decisions *GameDecisions `json:"decisions,omitempty"`
	// Broadcasts lists broadcast entries (hydrate=broadcasts).
	Broadcasts []GameBroadcast `json:"broadcasts,omitempty"`
	// Weather holds game weather conditions (hydrate=weather).
	Weather *GameWeather `json:"weather,omitempty"`
	// GameFlags holds no-hitter/perfect game flags (hydrate=flags).
	GameFlags *GameFlags `json:"flags,omitempty"`
	// Officials lists umpires assigned to the game (hydrate=officials).
	Officials []GameOfficial `json:"officials,omitempty"`
	// SeriesStatus holds postseason series state (hydrate=seriesStatus).
	SeriesStatus *SeriesStatus `json:"seriesStatus,omitempty"`
	// GameInfo holds attendance and duration (hydrate=gameInfo).
	GameInfo *GameInfo `json:"gameInfo,omitempty"`
}

// ScheduleGameStatus represents the current state of a game.
type ScheduleGameStatus struct {
	// AbstractGameState is the high-level state: "Preview", "Live", or "Final".
	AbstractGameState string `json:"abstractGameState"`
	// CodedGameState is the coded state (e.g., "F" for Final).
	CodedGameState string `json:"codedGameState"`
	// DetailedState is the detailed state (e.g., "Final", "In Progress").
	DetailedState string `json:"detailedState"`
	// StatusCode is the status code (e.g., "F", "I", "P").
	StatusCode string `json:"statusCode"`
	// StartTimeTBD indicates if the start time is to be determined.
	StartTimeTBD *bool `json:"startTimeTBD,omitempty"`
	// AbstractGameCode is the abstract game code.
	AbstractGameCode string `json:"abstractGameCode"`
	// Reason is the reason for the current status (e.g., "Tied" for tied games).
	Reason *string `json:"reason,omitempty"`
}

// ScheduleGameTeams contains the away and home team entries for a game.
type ScheduleGameTeams struct {
	// Away is the visiting team's entry.
	Away ScheduleGameTeamEntry `json:"away"`
	// Home is the home team's entry.
	Home ScheduleGameTeamEntry `json:"home"`
}

// ScheduleGameTeamEntry represents one team's data within a scheduled game.
type ScheduleGameTeamEntry struct {
	// Team identifies the team.
	Team TeamReference `json:"team"`
	// LeagueRecord is the team's win-loss record.
	LeagueRecord LeagueRecord `json:"leagueRecord"`
	// Score is the team's score (nil for future/unstarted games).
	Score *int `json:"score,omitempty"`
	// IsWinner indicates if this team won (nil until game is final).
	IsWinner *bool `json:"isWinner,omitempty"`
	// SplitSquad indicates if this is a split-squad game.
	SplitSquad bool `json:"splitSquad"`
	// SeriesNumber is the team's series number.
	SeriesNumber *int `json:"seriesNumber,omitempty"`
	// ProbablePitcher is the probable starting pitcher (requires hydrate=probablePitcher).
	ProbablePitcher *PersonReference `json:"probablePitcher,omitempty"`
}

// LeagueRecord represents a team's win-loss record within a schedule context.
type LeagueRecord struct {
	// Wins is the number of wins.
	Wins int `json:"wins"`
	// Losses is the number of losses.
	Losses int `json:"losses"`
	// Pct is the winning percentage as a string (e.g., ".600").
	Pct string `json:"pct"`
}

// ScheduleGameContent holds a link to game content.
type ScheduleGameContent struct {
	// Link is the API path for the game content resource.
	Link string `json:"link"`
}

// ScheduleEvent represents a non-game event (ballpark tour, studio event, etc.).
type ScheduleEvent struct {
	// ID is the unique event identifier.
	ID int `json:"id"`
	// NonGameGuid is the globally unique event identifier.
	NonGameGuid string `json:"nonGameGuid"`
	// Name is the event name.
	Name string `json:"name"`
	// EventType describes the type of event (e.g., code "B", name "Ballpark Tours").
	EventType CodeName `json:"eventType"`
	// EventDate is the event date in ISO 8601 format.
	EventDate string `json:"eventDate"`
	// Venue is the event venue.
	Venue VenueReference `json:"venue"`
	// IsMultiDay indicates if the event spans multiple days.
	IsMultiDay *bool `json:"isMultiDay,omitempty"`
	// IsPrimaryCalendar indicates if this is a primary calendar event.
	IsPrimaryCalendar *bool `json:"isPrimaryCalendar,omitempty"`
	// EventNumber is the event number.
	EventNumber *int `json:"eventNumber,omitempty"`
	// PublicFacing indicates if this event is publicly visible.
	PublicFacing *bool `json:"publicFacing,omitempty"`
	// Teams lists teams associated with this event.
	Teams []TeamReference `json:"teams,omitempty"`
}

// PostseasonSeriesEntry represents a single series in the postseason series response.
type PostseasonSeriesEntry struct {
	// Series identifies the postseason series.
	Series PostseasonSeriesInfo `json:"series"`
	// TotalItems is the total number of items in this series.
	TotalItems int `json:"totalItems"`
	// TotalGames is the number of games in this series.
	TotalGames int `json:"totalGames"`
	// TotalGamesInProgress is the number of in-progress games in this series.
	TotalGamesInProgress int `json:"totalGamesInProgress"`
	// Games contains the games in this series.
	Games []ScheduleGame `json:"games"`
	// SortOrder is the display sort order for this series.
	SortOrder int `json:"sortOrder"`
}

// PostseasonSeriesInfo identifies a postseason series.
type PostseasonSeriesInfo struct {
	// ID is the series identifier (e.g., "W_1", "D_3").
	ID string `json:"id"`
	// SortNumber is the sort position.
	SortNumber int `json:"sortNumber"`
	// IsDefault indicates if this is the default series view.
	IsDefault bool `json:"isDefault"`
	// GameType is the game type for this series (W, L, D, F).
	GameType string `json:"gameType"`
}

// Linescore represents the inning-by-inning scoring summary for a game.
type Linescore struct {
	// CurrentInning is the current inning number.
	CurrentInning *int `json:"currentInning,omitempty"`
	// CurrentInningOrdinal is the ordinal form (e.g., "9th").
	CurrentInningOrdinal *string `json:"currentInningOrdinal,omitempty"`
	// InningState is the current inning state (e.g., "Top", "Middle", "Bottom", "End").
	InningState *string `json:"inningState,omitempty"`
	// InningHalf is the current half-inning.
	InningHalf *string `json:"inningHalf,omitempty"`
	// IsTopInning indicates if it's the top of the inning.
	IsTopInning *bool `json:"isTopInning,omitempty"`
	// ScheduledInnings is the number of scheduled innings.
	ScheduledInnings *int `json:"scheduledInnings,omitempty"`
	// Innings contains per-inning scoring data.
	Innings []LinescoreInning `json:"innings,omitempty"`
	// Teams holds the total runs/hits/errors for each team.
	Teams *LinescoreTeams `json:"teams,omitempty"`
	// Balls is the current ball count.
	Balls *int `json:"balls,omitempty"`
	// Strikes is the current strike count.
	Strikes *int `json:"strikes,omitempty"`
	// Outs is the current out count.
	Outs *int `json:"outs,omitempty"`
}

// LinescoreInning represents a single inning in a linescore.
type LinescoreInning struct {
	// Num is the inning number.
	Num int `json:"num"`
	// OrdinalNum is the ordinal form (e.g., "1st").
	OrdinalNum string `json:"ordinalNum"`
	// Home holds the home team's stats for this inning.
	Home LinescoreInningTeam `json:"home"`
	// Away holds the away team's stats for this inning.
	Away LinescoreInningTeam `json:"away"`
}

// LinescoreInningTeam holds one team's stats for a single inning.
type LinescoreInningTeam struct {
	// Runs is the runs scored in this inning.
	Runs *int `json:"runs,omitempty"`
	// Hits is the hits in this inning.
	Hits *int `json:"hits,omitempty"`
	// Errors is the errors in this inning.
	Errors *int `json:"errors,omitempty"`
	// LeftOnBase is the runners left on base.
	LeftOnBase *int `json:"leftOnBase,omitempty"`
}

// LinescoreTeams holds the total linescore stats for both teams.
type LinescoreTeams struct {
	// Home holds the home team's total stats.
	Home LinescoreTeamTotal `json:"home"`
	// Away holds the away team's total stats.
	Away LinescoreTeamTotal `json:"away"`
}

// LinescoreTeamTotal holds a team's total linescore stats.
type LinescoreTeamTotal struct {
	// Runs is the total runs scored.
	Runs *int `json:"runs,omitempty"`
	// Hits is the total hits.
	Hits *int `json:"hits,omitempty"`
	// Errors is the total errors.
	Errors *int `json:"errors,omitempty"`
	// LeftOnBase is the total runners left on base.
	LeftOnBase *int `json:"leftOnBase,omitempty"`
}

// GameDecisions holds the winning pitcher, losing pitcher, and save for a completed game.
type GameDecisions struct {
	// Winner is the winning pitcher.
	Winner PersonReference `json:"winner"`
	// Loser is the losing pitcher.
	Loser PersonReference `json:"loser"`
	// Save is the pitcher who recorded the save (nil if no save).
	Save *PersonReference `json:"save,omitempty"`
}

// GameBroadcast represents a single broadcast entry for a game.
type GameBroadcast struct {
	// ID is the broadcast identifier.
	ID int `json:"id"`
	// Name is the broadcast network name.
	Name string `json:"name"`
	// Type is the broadcast type (AM, FM, TV).
	Type string `json:"type"`
	// Language is the broadcast language.
	Language *string `json:"language,omitempty"`
	// HomeAway indicates which team this broadcast covers.
	HomeAway *string `json:"homeAway,omitempty"`
	// IsNational indicates if this is a national broadcast.
	IsNational *bool `json:"isNational,omitempty"`
	// CallSign is the station call sign.
	CallSign *string `json:"callSign,omitempty"`
}

// GameWeather holds weather conditions for a game.
type GameWeather struct {
	// Condition is the weather condition (e.g., "Clear", "Cloudy").
	Condition string `json:"condition"`
	// Temp is the temperature as a string (e.g., "72").
	Temp string `json:"temp"`
	// Wind is the wind description (e.g., "5 mph, Out To CF").
	Wind string `json:"wind"`
}

// GameFlags holds no-hitter and perfect game flags.
type GameFlags struct {
	// NoHitter indicates if a no-hitter is in progress or was achieved.
	NoHitter *bool `json:"noHitter,omitempty"`
	// PerfectGame indicates if a perfect game is in progress or was achieved.
	PerfectGame *bool `json:"perfectGame,omitempty"`
	// AwayTeamNoHitter indicates a no-hitter by the away team.
	AwayTeamNoHitter *bool `json:"awayTeamNoHitter,omitempty"`
	// AwayTeamPerfectGame indicates a perfect game by the away team.
	AwayTeamPerfectGame *bool `json:"awayTeamPerfectGame,omitempty"`
	// HomeTeamNoHitter indicates a no-hitter by the home team.
	HomeTeamNoHitter *bool `json:"homeTeamNoHitter,omitempty"`
	// HomeTeamPerfectGame indicates a perfect game by the home team.
	HomeTeamPerfectGame *bool `json:"homeTeamPerfectGame,omitempty"`
}

// GameOfficial represents an umpire assigned to a game.
type GameOfficial struct {
	// Official is the umpire.
	Official PersonReference `json:"official"`
	// OfficialType is the umpire's position (e.g., "Home Plate", "First Base").
	OfficialType string `json:"officialType"`
}

// SeriesStatus represents the current state of a postseason series.
type SeriesStatus struct {
	// GameNumber is the game number in the series.
	GameNumber int `json:"gameNumber"`
	// TotalGames is the total games in the series.
	TotalGames int `json:"totalGames"`
	// IsTied indicates if the series is tied.
	IsTied *bool `json:"isTied,omitempty"`
	// IsOver indicates if the series is over.
	IsOver *bool `json:"isOver,omitempty"`
	// Wins is the series leader's wins.
	Wins *int `json:"wins,omitempty"`
	// Losses is the series leader's losses.
	Losses *int `json:"losses,omitempty"`
	// Result is the series result description (e.g., "Series tied 2-2").
	Result *string `json:"result,omitempty"`
	// Description is the full series description.
	Description *string `json:"description,omitempty"`
	// ShortDescription is a short series description.
	ShortDescription *string `json:"shortDescription,omitempty"`
	// ShortName is the short series name.
	ShortName *string `json:"shortName,omitempty"`
}

// GameInfo holds game metadata like attendance and duration.
type GameInfo struct {
	// Attendance is the game attendance.
	Attendance *int `json:"attendance,omitempty"`
	// FirstPitch is the first pitch time in ISO 8601 format.
	FirstPitch *string `json:"firstPitch,omitempty"`
	// GameDurationMinutes is the game duration in minutes.
	GameDurationMinutes *int `json:"gameDurationMinutes,omitempty"`
	// DelayDurationMinutes is the total delay duration in minutes.
	DelayDurationMinutes *int `json:"delayDurationMinutes,omitempty"`
}
