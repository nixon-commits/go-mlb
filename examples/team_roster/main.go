// Team Roster: fetch a team's active roster and print player details.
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

	teamID := models.TeamDodgers

	team, err := client.Teams.Get(ctx, teamID)
	if err != nil {
		log.Fatal(err)
	}
	if team == nil {
		log.Fatal("team not found")
	}
	fmt.Printf("%s Active Roster\n\n", team.Name)

	roster, err := client.Teams.Roster(ctx, teamID,
		mlb.WithRosterType(models.RosterTypeActive),
		mlb.WithSeason(2026),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%-5s  %-25s  %-15s  %s\n", "#", "Name", "Position", "Status")
	fmt.Println("--------------------------------------------------------------")

	for _, entry := range roster {
		fmt.Printf("%-5s  %-25s  %-15s  %s\n",
			entry.JerseyNumber,
			entry.Person.FullName,
			entry.Position.Name,
			entry.Status.Description)
	}

	fmt.Printf("\nTotal: %d players\n", len(roster))
}
