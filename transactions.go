package mlb

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pmurley/go-mlb/models"
)

// TransactionsService provides methods for accessing transaction-related
// endpoints of the MLB Stats API.
type TransactionsService struct {
	client *internalClient
}

// List returns player transactions matching the given filters.
// It wraps GET /api/v1/transactions.
//
// The API requires at least one of: WithTeamID, WithPlayerID,
// WithTransactionIDs, WithDate, or WithStartDate+WithEndDate. Omitting all
// of these returns HTTP 400.
// Common options: WithTeamID, WithPlayerID, WithDate, WithStartDate,
// WithEndDate, WithTransactionIDs, WithTransactionTypes, WithSportID,
// WithLeagueID, WithDivisionIDs, WithLimit, WithFields.
func (s *TransactionsService) List(ctx context.Context, opts ...RequestOption) ([]models.Transaction, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/transactions", opts...)
	if err != nil {
		return nil, err
	}

	var resp models.TransactionsResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("mlb: unmarshaling transactions response: %w", err)
	}

	return resp.Transactions, nil
}

// Types returns all valid transaction type codes and their descriptions.
// It wraps GET /api/v1/transactionTypes.
//
// This endpoint requires no parameters. The response is a bare JSON array.
func (s *TransactionsService) Types(ctx context.Context) ([]models.TransactionType, error) {
	body, err := s.client.do(ctx, http.MethodGet, "v1/transactionTypes")
	if err != nil {
		return nil, err
	}
	return unmarshalBareArray[models.TransactionType](body, "transaction types")
}
