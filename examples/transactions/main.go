// Transactions: fetch recent trades and signings.
package main

import (
	"context"
	"fmt"
	"log"

	mlb "github.com/pmurley/go-mlb"
)

func main() {
	client := mlb.NewClient()
	ctx := context.Background()

	// Fetch trades and free agent signings from March 2026
	txns, err := client.Transactions.List(ctx,
		mlb.WithStartDate("2026-03-01"),
		mlb.WithEndDate("2026-03-28"),
		mlb.WithTransactionTypes("TR", "SFA"), // Trades, Signed as Free Agent
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d transactions\n\n", len(txns))

	for _, tx := range txns {
		player := "Unknown"
		if tx.Person != nil {
			player = tx.Person.FullName
		}

		from := ""
		if tx.FromTeam != nil {
			from = tx.FromTeam.Name
		}
		to := ""
		if tx.ToTeam != nil {
			to = tx.ToTeam.Name
		}

		fmt.Printf("[%s] %s  %-20s  %s", tx.Date, tx.TypeDesc, player, to)
		if from != "" {
			fmt.Printf("  (from %s)", from)
		}
		fmt.Println()

		if tx.Description != nil {
			fmt.Printf("  %s\n", *tx.Description)
		}
	}
}
