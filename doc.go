// Package mlb provides a Go client for the MLB Stats API (statsapi.mlb.com).
//
// Create a client with NewClient and call methods on its sub-services:
//
//	client := mlb.NewClient()
//	teams, err := client.Teams.Get(ctx, mlb.WithSeason(2024))
//
// The client handles rate limiting, caching, retries, and error normalization.
// It is safe for concurrent use from multiple goroutines.
package mlb
