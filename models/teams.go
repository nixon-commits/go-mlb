package models

// RosterType represents the type of roster to retrieve for a team.
type RosterType string

const (
	// RosterTypeActive is the active 26-man roster.
	RosterTypeActive RosterType = "active"
	// RosterTypeFullRoster is the full organization roster.
	RosterTypeFullRoster RosterType = "fullRoster"
	// RosterType40Man is the 40-man roster.
	RosterType40Man RosterType = "40Man"
	// RosterTypeDepthChart is the team depth chart.
	RosterTypeDepthChart RosterType = "depthChart"
)

// Team represents a full MLB team object as returned by the Teams API.
// It includes identifying metadata, affiliations, and organizational details.
type Team struct {
	// ID is the unique team identifier used throughout the MLB Stats API.
	ID int `json:"id"`
	// Name is the full team name (e.g., "New York Yankees").
	Name string `json:"name"`
	// Link is the API path for this team resource.
	Link string `json:"link"`
	// Season is the season year this team record applies to, if present.
	Season *int `json:"season,omitempty"`
	// Venue is the team's home ballpark.
	Venue VenueReference `json:"venue"`
	// SpringVenue is the team's spring training facility, if present.
	SpringVenue *VenueReference `json:"springVenue,omitempty"`
	// TeamCode is the short team code used internally by MLB (e.g., "nya").
	TeamCode string `json:"teamCode,omitempty"`
	// FileCode is the file code used in media/content systems (e.g., "nyy").
	FileCode string `json:"fileCode,omitempty"`
	// Abbreviation is the standard three-letter team abbreviation (e.g., "NYY").
	Abbreviation string `json:"abbreviation,omitempty"`
	// TeamName is the short team name without city (e.g., "Yankees").
	TeamName string `json:"teamName,omitempty"`
	// LocationName is the city or region name (e.g., "New York").
	LocationName string `json:"locationName,omitempty"`
	// FirstYearOfPlay is the year the franchise began play (as a string).
	FirstYearOfPlay string `json:"firstYearOfPlay,omitempty"`
	// League is the league the team belongs to (AL or NL).
	League LeagueReference `json:"league"`
	// Division is the division the team belongs to, if applicable.
	Division *DivisionReference `json:"division,omitempty"`
	// Sport is the sport classification for this team.
	Sport SportReference `json:"sport"`
	// ShortName is an abbreviated display name for the team (e.g., "NY Yankees").
	ShortName string `json:"shortName,omitempty"`
	// FranchiseName is the franchise portion of the team name (e.g., "New York").
	FranchiseName string `json:"franchiseName,omitempty"`
	// ClubName is the club portion of the team name (e.g., "Yankees").
	ClubName string `json:"clubName,omitempty"`
	// Active indicates whether this team is currently active.
	Active bool `json:"active"`
	// AllStarStatus indicates whether the team participates in All-Star game voting.
	AllStarStatus string `json:"allStarStatus,omitempty"`
	// ParentOrgName is the name of the parent MLB organization for minor league teams.
	ParentOrgName *string `json:"parentOrgName,omitempty"`
	// ParentOrgID is the ID of the parent MLB organization for minor league teams.
	ParentOrgID *int `json:"parentOrgId,omitempty"`
	// SpringLeague is the spring training league affiliation, if applicable.
	SpringLeague *LeagueReference `json:"springLeague,omitempty"`
}

// RosterEntry represents a single player entry on a team roster.
type RosterEntry struct {
	// Person is the player's identifier and name.
	Person PersonReference `json:"person"`
	// JerseyNumber is the player's jersey number as a string.
	JerseyNumber string `json:"jerseyNumber,omitempty"`
	// Position is the player's primary fielding position.
	Position Position `json:"position"`
	// Status is the player's current roster status (e.g., active, 10-day IL).
	Status CodeDescription `json:"status"`
	// ParentTeamID is the ID of the parent MLB team for minor league players.
	ParentTeamID *int `json:"parentTeamId,omitempty"`
}

// CoachEntry represents a single coach or staff member on a team's coaching roster.
type CoachEntry struct {
	// Person is the coach's identifier and name.
	Person PersonReference `json:"person"`
	// JerseyNumber is the coach's jersey number, if assigned.
	JerseyNumber *string `json:"jerseyNumber,omitempty"`
	// Job is the coach's job role (e.g., "Hitting Coach").
	Job string `json:"job"`
	// JobID is the internal identifier for the coach's job type.
	JobID string `json:"jobId"`
	// Title is the coach's formal title, if present.
	Title *string `json:"title,omitempty"`
}

// Person represents a minimal player or person record as returned in alumni and
// people-related team API responses.
type Person struct {
	// ID is the unique person identifier used throughout the MLB Stats API.
	ID int `json:"id"`
	// FullName is the person's full display name.
	FullName string `json:"fullName"`
	// Link is the API path for this person resource.
	Link string `json:"link"`
	// FirstName is the person's first name.
	FirstName *string `json:"firstName,omitempty"`
	// LastName is the person's last name.
	LastName *string `json:"lastName,omitempty"`
	// BirthDate is the person's date of birth in YYYY-MM-DD format.
	BirthDate *string `json:"birthDate,omitempty"`
	// CurrentAge is the person's current age in years.
	CurrentAge *int `json:"currentAge,omitempty"`
	// BirthCity is the city where the person was born.
	BirthCity *string `json:"birthCity,omitempty"`
	// BirthCountry is the country where the person was born.
	BirthCountry *string `json:"birthCountry,omitempty"`
	// Height is the person's height as a formatted string (e.g., "6' 2\"").
	Height *string `json:"height,omitempty"`
	// Weight is the person's weight in pounds.
	Weight *int `json:"weight,omitempty"`
	// Active indicates whether the person is currently an active player.
	Active *bool `json:"active,omitempty"`
	// PrimaryNumber is the person's primary jersey number.
	PrimaryNumber *string `json:"primaryNumber,omitempty"`
	// PrimaryPosition is the person's primary fielding position.
	PrimaryPosition *Position `json:"primaryPosition,omitempty"`
	// BatSide indicates which side of the plate the person bats from.
	BatSide *CodeDescription `json:"batSide,omitempty"`
	// PitchHand indicates which hand the person pitches with.
	PitchHand *CodeDescription `json:"pitchHand,omitempty"`
	// AlumniLastSeason is the last season year this person was active with the team (alumni context).
	// The API returns this as a string (e.g., "2022").
	AlumniLastSeason *string `json:"alumniLastSeason,omitempty"`
}

// StatDisplayType represents the display name for a stat type or group in team stats responses.
type StatDisplayType struct {
	// DisplayName is the human-readable label for this stat type or group.
	DisplayName string `json:"displayName"`
}

// StatSplitInfo represents the code and description for a statistical split category
// (e.g., "vl" / "vs. Left").
type StatSplitInfo struct {
	// Code is the short code identifying the split.
	Code string `json:"code"`
	// Description is the human-readable description of the split.
	Description string `json:"description"`
}

// TeamStatSplit represents a single row of team statistics within a stat type/group response.
type TeamStatSplit struct {
	// Season is the season year these stats apply to.
	Season string `json:"season,omitempty"`
	// Stat contains the raw stat fields as a flexible key-value map, since the
	// fields vary significantly by stat group and type.
	Stat map[string]any `json:"stat,omitempty"`
	// Team is the team these stats belong to.
	Team *TeamReference `json:"team,omitempty"`
	// Rank is the team's rank within the league for this stat, if applicable.
	Rank *int `json:"rank,omitempty"`
	// Opponent is the opposing team in split contexts (e.g., vsTeam stats).
	Opponent *TeamReference `json:"opponent,omitempty"`
	// Date is the date for single-game or date-range splits.
	Date *string `json:"date,omitempty"`
	// IsHome indicates whether this split is for home games.
	IsHome *bool `json:"isHome,omitempty"`
	// IsWin indicates whether this split is for wins.
	IsWin *bool `json:"isWin,omitempty"`
	// Split describes the split category applied to these stats.
	Split *StatSplitInfo `json:"split,omitempty"`
}

// TeamStat represents a stat block for a team, containing a type, group, and list of splits.
type TeamStat struct {
	// Type is the stat type (e.g., season, career, gameLog).
	Type StatDisplayType `json:"type"`
	// Group is the stat group (e.g., hitting, pitching, fielding).
	Group StatDisplayType `json:"group"`
	// Exemptions holds any stat exemptions applied to this block (typically empty).
	Exemptions []any `json:"exemptions,omitempty"`
	// Splits contains the individual stat rows for this type and group.
	Splits []TeamStatSplit `json:"splits,omitempty"`
}

// Leader represents a single entry in a team or league leaderboard.
type Leader struct {
	// Rank is the leader's rank (1-indexed).
	Rank int `json:"rank"`
	// Value is the stat value as a formatted string.
	Value string `json:"value"`
	// Team is the team associated with this leader entry.
	Team TeamReference `json:"team"`
	// League is the league context for this leader entry.
	League LeagueReference `json:"league"`
	// Person is the player associated with this leader entry.
	Person PersonReference `json:"person"`
}

// TeamLeaderCategory represents a leaderboard for a specific statistical category
// within a team context.
type TeamLeaderCategory struct {
	// LeaderCategory is the name of the stat category (e.g., "homeRuns").
	LeaderCategory string `json:"leaderCategory"`
	// Season is the season year for this leaderboard.
	Season string `json:"season"`
	// GameType is the game type filter applied to this leaderboard, if any.
	GameType *CodeDescription `json:"gameType,omitempty"`
	// StatGroup is the stat group for this category (e.g., "hitting").
	StatGroup *string `json:"statGroup,omitempty"`
	// Leaders contains the ranked entries for this category.
	Leaders []Leader `json:"leaders,omitempty"`
}

// LeagueLeaderCategory represents a leaderboard for a specific statistical category
// within a league context. It has the same structure as TeamLeaderCategory.
type LeagueLeaderCategory = TeamLeaderCategory

// TeamsResponse is the top-level response wrapper for the GET /teams endpoint.
type TeamsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Teams contains the list of teams returned by the API.
	Teams []Team `json:"teams"`
}

// RosterResponse is the top-level response wrapper for the GET /teams/{teamId}/roster endpoint.
type RosterResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Roster contains the list of roster entries returned by the API.
	Roster []RosterEntry `json:"roster"`
	// Link is the API path for this roster resource.
	Link string `json:"link,omitempty"`
	// TeamID is the team identifier this roster belongs to.
	TeamID int `json:"teamId,omitempty"`
	// RosterType is the roster type that was requested (e.g., "active", "40Man").
	RosterType string `json:"rosterType,omitempty"`
}

// CoachResponse is the top-level response wrapper for the GET /teams/{teamId}/coaches endpoint.
type CoachResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Roster contains the list of coaching staff entries returned by the API.
	Roster []CoachEntry `json:"roster"`
	// Link is the API path for this coaching staff resource.
	Link string `json:"link,omitempty"`
	// TeamID is the team identifier this coaching staff belongs to.
	TeamID int `json:"teamId,omitempty"`
	// RosterType is the roster type descriptor for coaches.
	RosterType string `json:"rosterType,omitempty"`
}

// PeopleResponse is the top-level response wrapper for team alumni and people-related endpoints.
type PeopleResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// People contains the list of person records returned by the API.
	People []Person `json:"people"`
}

// TeamLeadersResponse is the top-level response wrapper for the GET /teams/{teamId}/leaders endpoint.
type TeamLeadersResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// TeamLeaders contains the leaderboard categories and their ranked entries.
	TeamLeaders []TeamLeaderCategory `json:"teamLeaders"`
}

// StatsResponse is the top-level response wrapper for the GET /teams/{teamId}/stats endpoint.
type StatsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Stats contains the stat blocks returned by the API, grouped by type and group.
	Stats []TeamStat `json:"stats"`
}

// LeagueLeadersResponse is the top-level response wrapper for league-wide leaderboard endpoints.
type LeagueLeadersResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// LeagueLeaders contains the leaderboard categories and their ranked entries.
	LeagueLeaders []LeagueLeaderCategory `json:"leagueLeaders"`
}
