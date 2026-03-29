// League Leaders: fetch top 10 HR and batting average leaders for 2026.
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

	leaders, err := client.Stats.Leaders(ctx,
		[]string{"homeRuns", "battingAverage"},
		mlb.WithSeason(2026),
		mlb.WithSportID(models.SportMLB),
		mlb.WithLeaderStatGroup(models.StatGroupHitting),
		mlb.WithLimit(10),
	)
	if err != nil {
		log.Fatal(err)
	}

	for _, category := range leaders.LeagueLeaders {
		fmt.Printf("\n%s Leaders (%s)\n", formatCategory(category.LeaderCategory), category.StatGroup)
		fmt.Printf("%-4s  %-25s  %-20s  %s\n", "Rank", "Player", "Team", "Value")
		fmt.Println("-----------------------------------------------------------")

		for _, entry := range category.Leaders {
			fmt.Printf("%-4d  %-25s  %-20s  %s\n",
				entry.Rank,
				entry.Person.FullName,
				entry.Team.Name,
				entry.Value)
		}
	}
}

func formatCategory(cat string) string {
	switch cat {
	case "homeRuns":
		return "Home Runs"
	case "battingAverage":
		return "Batting Average"
	default:
		return cat
	}
}
