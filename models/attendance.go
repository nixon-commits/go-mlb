package models

// AttendanceResponse is the response from the attendance endpoint, containing
// per-team/season/gameType records and aggregate totals across all records.
type AttendanceResponse struct {
	// Records contains one entry per team per season per game type.
	Records []AttendanceRecord `json:"records"`
	// AggregateTotals contains aggregated statistics across all records.
	AggregateTotals *AttendanceAggregateTotals `json:"aggregateTotals,omitempty"`
}

// AttendanceRecord represents attendance statistics for one team in one season
// and game type.
type AttendanceRecord struct {
	// OpeningsTotal is the total gate openings (home + away). May differ from
	// GamesTotal due to doubleheaders counting as one opening.
	OpeningsTotal int `json:"openingsTotal"`
	// OpeningsTotalAway is away gate openings.
	OpeningsTotalAway int `json:"openingsTotalAway"`
	// OpeningsTotalHome is home gate openings.
	OpeningsTotalHome int `json:"openingsTotalHome"`
	// OpeningsTotalLost is games with no reported attendance (rainouts, etc.).
	OpeningsTotalLost int `json:"openingsTotalLost"`
	// GamesTotal is the total games played (home + away).
	GamesTotal int `json:"gamesTotal"`
	// GamesAwayTotal is away games played.
	GamesAwayTotal int `json:"gamesAwayTotal"`
	// GamesHomeTotal is home games played.
	GamesHomeTotal int `json:"gamesHomeTotal"`
	// Year is the season year as a string (e.g., "2024").
	Year string `json:"year"`
	// AttendanceAverageAway is average away game attendance.
	AttendanceAverageAway int `json:"attendanceAverageAway"`
	// AttendanceAverageHome is average home game attendance.
	AttendanceAverageHome int `json:"attendanceAverageHome"`
	// AttendanceAverageYtd is average attendance across all games.
	AttendanceAverageYtd int `json:"attendanceAverageYtd"`
	// AttendanceHigh is the highest single-game attendance.
	AttendanceHigh int `json:"attendanceHigh"`
	// AttendanceHighDate is the date of the highest attendance game (YYYY-MM-DDT00:00:00).
	AttendanceHighDate string `json:"attendanceHighDate"`
	// AttendanceHighGame is a reference to the highest attendance game.
	AttendanceHighGame *AttendanceGameReference `json:"attendanceHighGame,omitempty"`
	// AttendanceLow is the lowest single-game attendance.
	AttendanceLow int `json:"attendanceLow"`
	// AttendanceLowDate is the date of the lowest attendance game.
	AttendanceLowDate string `json:"attendanceLowDate"`
	// AttendanceLowGame is a reference to the lowest attendance game.
	AttendanceLowGame *AttendanceGameReference `json:"attendanceLowGame,omitempty"`
	// AttendanceOpeningAverage is average attendance per home opening.
	AttendanceOpeningAverage int `json:"attendanceOpeningAverage"`
	// AttendanceTotal is total attendance across all games.
	AttendanceTotal int `json:"attendanceTotal"`
	// AttendanceTotalAway is total away attendance.
	AttendanceTotalAway int `json:"attendanceTotalAway"`
	// AttendanceTotalHome is total home attendance.
	AttendanceTotalHome int `json:"attendanceTotalHome"`
	// GameType identifies the game type (e.g., "R" for Regular Season).
	// The API uses "id" (not "code") as the key for this field.
	GameType AttendanceGameType `json:"gameType"`
	// Team is the team this record belongs to. Minimal by default; expanded with hydrate=team.
	Team TeamReference `json:"team"`
}

// AttendanceAggregateTotals contains aggregated attendance statistics across
// all records in the response. It has a subset of AttendanceRecord fields.
type AttendanceAggregateTotals struct {
	// OpeningsTotalAway is total away gate openings across all records.
	OpeningsTotalAway int `json:"openingsTotalAway"`
	// OpeningsTotalHome is total home gate openings across all records.
	OpeningsTotalHome int `json:"openingsTotalHome"`
	// OpeningsTotalLost is total unreported-attendance games across all records.
	OpeningsTotalLost int `json:"openingsTotalLost"`
	// OpeningsTotalYtd is always 0 in practice (vestigial field).
	OpeningsTotalYtd int `json:"openingsTotalYtd"`
	// AttendanceAverageAway is average away attendance across all records.
	AttendanceAverageAway int `json:"attendanceAverageAway"`
	// AttendanceAverageHome is average home attendance across all records.
	AttendanceAverageHome int `json:"attendanceAverageHome"`
	// AttendanceAverageYtd is average attendance across all records.
	AttendanceAverageYtd int `json:"attendanceAverageYtd"`
	// AttendanceHigh is the max single-game attendance across all records.
	AttendanceHigh int `json:"attendanceHigh"`
	// AttendanceHighDate is the date of the max attendance game.
	AttendanceHighDate string `json:"attendanceHighDate"`
	// AttendanceTotal is total attendance across all records.
	AttendanceTotal int `json:"attendanceTotal"`
	// AttendanceTotalAway is total away attendance across all records.
	AttendanceTotalAway int `json:"attendanceTotalAway"`
	// AttendanceTotalHome is total home attendance across all records.
	AttendanceTotalHome int `json:"attendanceTotalHome"`
}

// AttendanceGameType represents the game type in attendance responses. Unlike
// most API game type fields which use "code", the attendance endpoint uses "id".
type AttendanceGameType struct {
	// ID is the game type identifier (e.g., "R", "S", "W").
	ID string `json:"id"`
	// Description is the human-readable name (e.g., "Regular Season").
	Description string `json:"description"`
}

// AttendanceGameReference is a lightweight game reference used in attendance
// records for high/low attendance games. It includes content links and
// day/night status in addition to the standard game identifier.
type AttendanceGameReference struct {
	// GamePk is the unique game identifier.
	GamePk int `json:"gamePk"`
	// Link is the API path to the game feed.
	Link string `json:"link"`
	// Content contains a link to the game content endpoint.
	Content *AttendanceGameContent `json:"content,omitempty"`
	// DayNight indicates whether the game was a day or night game.
	DayNight *string `json:"dayNight,omitempty"`
}

// AttendanceGameContent contains a link to game content for an attendance
// game reference.
type AttendanceGameContent struct {
	// Link is the API path to the game content endpoint.
	Link string `json:"link"`
}
