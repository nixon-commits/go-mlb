// Quickstart: create a client and list all MLB teams.
package main

import (
	"context"
	"fmt"
	"log"

	mlb "github.com/pmurley/go-mlb"
	"github.com/pmurley/go-mlb/models"
)

func main() {
	client := mlb.NewClient()
	ctx := context.Background()

	teams, err := client.Teams.List(ctx, mlb.WithSportID(models.SportMLB))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Found %d MLB teams:\n\n", len(teams))
	for _, t := range teams {
		fmt.Printf("  %-25s (%s)\n", t.Name, t.Abbreviation)
	}
}
