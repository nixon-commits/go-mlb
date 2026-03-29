package models

// Transaction represents a single player transaction (trade, signing, DFA,
// option, etc.) returned by the MLB Stats API. Multi-player transactions
// (e.g., trades) share the same ID with one row per player involved.
type Transaction struct {
	// ID is the transaction identifier. Not unique per row — multi-player
	// transactions produce multiple rows with the same ID.
	ID int `json:"id"`
	// Person is the player involved in this transaction row. May be nil on
	// some rows where the player is implied (e.g., cash-only side of a trade)
	// or on sparse historical records.
	Person *PersonReference `json:"person,omitempty"`
	// FromTeam is the team the player is moving from. Present primarily on
	// transaction types that involve inter-team movement (TR, OPT, CU, etc.).
	FromTeam *TeamReference `json:"fromTeam,omitempty"`
	// ToTeam is the team the player is moving to. Present on the vast majority
	// of transactions. May be nil on sparse/incomplete historical records.
	ToTeam *TeamReference `json:"toTeam,omitempty"`
	// Date is the transaction date in YYYY-MM-DD format.
	Date string `json:"date"`
	// EffectiveDate is the effective date of the transaction in YYYY-MM-DD
	// format. Usually the same as Date.
	EffectiveDate string `json:"effectiveDate"`
	// ResolutionDate is the resolution date in YYYY-MM-DD format. Systematically
	// absent on types involving player movement between teams (TR, OPT, CU, etc.).
	ResolutionDate *string `json:"resolutionDate,omitempty"`
	// TypeCode is the transaction type code (e.g., "TR", "SFA", "ASG").
	TypeCode string `json:"typeCode"`
	// TypeDesc is the human-readable transaction type description (e.g.,
	// "Trade", "Signed as Free Agent").
	TypeDesc string `json:"typeDesc"`
	// Description is a human-readable description of the transaction. May be
	// absent on sparse/incomplete historical records.
	Description *string `json:"description,omitempty"`
}

// TransactionsResponse is the top-level response wrapper for the transactions
// endpoint.
type TransactionsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Transactions contains the list of transactions returned by the API.
	Transactions []Transaction `json:"transactions"`
}

// TransactionType represents a transaction type code and its description,
// as returned by the /api/v1/transactionTypes endpoint.
type TransactionType struct {
	// Code is the transaction type code (e.g., "TR", "SFA").
	Code string `json:"code"`
	// Description is the human-readable description (e.g., "Trade", "Signed as Free Agent").
	Description string `json:"description"`
}
