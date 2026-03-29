package models

// ReviewResponse is the response from the review endpoint, containing
// all replay review splits for a given sport, season, and game type.
type ReviewResponse struct {
	// Exemptions is present in every response but always empty in practice.
	Exemptions []any `json:"exemptions"`
	// Splits contains one entry per reviewed play.
	Splits []ReviewSplit `json:"splits"`
}

// ReviewSplit represents a single reviewed play, including the game context,
// teams, pitcher/batter, and review details.
type ReviewSplit struct {
	// Season is the season year (e.g., "2024").
	Season string `json:"season"`
	// Date is the game date in YYYY-MM-DD format.
	Date string `json:"date"`
	// Stat contains the play details for this review.
	Stat ReviewStat `json:"stat"`
	// HomeTeam is the home team for the game containing this review.
	HomeTeam TeamReference `json:"homeTeam"`
	// AwayTeam is the away team for the game containing this review.
	AwayTeam TeamReference `json:"awayTeam"`
	// Pitcher is the pitcher at the time of the reviewed play.
	Pitcher PersonReference `json:"pitcher"`
	// Batter is the batter at the time of the reviewed play.
	Batter PersonReference `json:"batter"`
	// Game is a reference to the game containing this review.
	Game ReviewGameReference `json:"game"`
}

// ReviewStat wraps the play-level review data.
type ReviewStat struct {
	// Play contains the details, count, and review outcome for this play.
	Play ReviewPlay `json:"play"`
}

// ReviewPlay contains the full details of a reviewed play, including the
// description, game situation, and review outcome.
type ReviewPlay struct {
	// Details contains the play description and review flag.
	Details ReviewPlayDetails `json:"details"`
	// Count is the game situation (balls, strikes, outs, inning) at the time
	// of the reviewed play.
	Count ReviewCount `json:"count"`
	// ReviewDetails contains the review type, outcome, and challenging team.
	ReviewDetails ReviewOutcome `json:"reviewDetails"`
	// PlayID is a UUID play identifier. Present on ~92% of splits.
	PlayID *string `json:"playId,omitempty"`
	// PitchNumber is the pitch number within the at-bat.
	PitchNumber int `json:"pitchNumber"`
	// AtBatNumber is the at-bat number within the game.
	AtBatNumber int `json:"atBatNumber"`
}

// ReviewPlayDetails contains the description and review flag for a reviewed play.
type ReviewPlayDetails struct {
	// Description is a human-readable description of the play and review
	// outcome. Note: some entries may contain unresolved template variables
	// like ${team|teamName|118} due to API data quality issues.
	Description string `json:"description"`
	// HasReview indicates whether this play has a review. Always true in
	// results from the /review endpoint.
	HasReview bool `json:"hasReview"`
}

// ReviewCount represents the game situation at the time of a reviewed play.
type ReviewCount struct {
	// Balls is the ball count.
	Balls int `json:"balls"`
	// Strikes is the strike count.
	Strikes int `json:"strikes"`
	// Outs is the out count.
	Outs int `json:"outs"`
	// Inning is the inning number.
	Inning int `json:"inning"`
	// IsTopInning indicates whether it is the top of the inning.
	IsTopInning bool `json:"isTopInning"`
}

// ReviewOutcome contains the outcome of a replay review from the /review
// endpoint. This is distinct from the game feed's ReviewDetails which includes
// additional fields (InProgress, Player) and uses *string for ReviewType.
type ReviewOutcome struct {
	// IsOverturned indicates whether the original call was overturned.
	IsOverturned bool `json:"isOverturned"`
	// ReviewType is a two-character code encoding the review origin and reason.
	// The first character is the origin: M (manager challenge) or N (umpire-initiated).
	// The second character is the reason code from /api/v1/reviewReasons.
	ReviewType string `json:"reviewType"`
	// ChallengeTeamID is the team ID of the challenging team. Present on all
	// manager challenges (M-prefix) and absent on all umpire-initiated reviews
	// (N-prefix).
	ChallengeTeamID *int `json:"challengeTeamId,omitempty"`
}

// ReviewGameReference is a game reference in review splits. It includes
// content links, game number, and day/night status beyond the base game ID.
type ReviewGameReference struct {
	// GamePk is the unique game identifier.
	GamePk int `json:"gamePk"`
	// Link is the API path to the game feed.
	Link string `json:"link"`
	// Content contains a link to the game content endpoint.
	Content *ReviewGameContent `json:"content,omitempty"`
	// GameNumber is the game number (1 for single games, 1 or 2 for doubleheaders).
	GameNumber int `json:"gameNumber"`
	// DayNight indicates whether the game was a day or night game.
	DayNight *string `json:"dayNight,omitempty"`
}

// ReviewGameContent contains a link to game content for a review game reference.
type ReviewGameContent struct {
	// Link is the API path to the game content endpoint.
	Link string `json:"link"`
}
