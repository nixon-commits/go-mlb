// Today's Schedule: fetch today's MLB games and print scores/status.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	mlb "github.com/pmurley/go-mlb"
	"github.com/pmurley/go-mlb/models"
)

func main() {
	client := mlb.NewClient()
	ctx := context.Background()

	today := time.Now().Format("2006-01-02")

	schedule, err := client.Schedule.Games(ctx,
		mlb.WithSportID(models.SportMLB),
		mlb.WithDate(today),
		mlb.WithHydrate("linescore"),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("MLB Games for %s (%d total)\n\n", today, schedule.TotalGames)

	for _, date := range schedule.Dates {
		for _, game := range date.Games {
			away := game.Teams.Away
			home := game.Teams.Home
			status := game.Status.DetailedState

			switch game.Status.AbstractGameState {
			case "Final":
				fmt.Printf("  %-20s %2d  @  %-20s %2d   [%s]\n",
					away.Team.Name, ptrInt(away.Score),
					home.Team.Name, ptrInt(home.Score), status)
			case "Live":
				inning := ""
				if game.Linescore != nil && game.Linescore.CurrentInningOrdinal != nil {
					inning = *game.Linescore.CurrentInningOrdinal
				}
				fmt.Printf("  %-20s %2d  @  %-20s %2d   [%s - %s]\n",
					away.Team.Name, ptrInt(away.Score),
					home.Team.Name, ptrInt(home.Score), status, inning)
			default:
				fmt.Printf("  %-20s      @  %-20s        [%s]\n",
					away.Team.Name, home.Team.Name, status)
			}
		}
	}
}

func ptrInt(i *int) int {
	if i != nil {
		return *i
	}
	return 0
}
