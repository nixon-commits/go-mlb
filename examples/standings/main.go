// Standings: fetch current MLB division standings.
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

	standings, err := client.Standings.List(ctx,
		mlb.WithLeagueID(models.LeagueAmerican, models.LeagueNational),
		mlb.WithSeason(2026),
		mlb.WithStandingsTypes(models.StandingsTypeRegularSeason),
		mlb.WithHydrate("division"),
	)
	if err != nil {
		log.Fatal(err)
	}

	for _, record := range standings.Records {
		divName := "Unknown"
		if record.Division != nil {
			divName = record.Division.Name
		}
		fmt.Printf("\n%s\n", divName)
		fmt.Printf("%-25s   W    L    PCT    GB   STRK\n", "Team")
		fmt.Println("---------------------------------------------------------------")

		for _, tr := range record.TeamRecords {
			fmt.Printf("%-25s  %3d  %3d  %5s  %4s   %s\n",
				tr.Team.Name,
				tr.Wins, tr.Losses,
				tr.WinningPercentage,
				tr.GamesBack,
				tr.Streak.StreakCode)
		}
	}
}
