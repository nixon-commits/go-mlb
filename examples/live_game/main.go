// Live Game: fetch linescore and boxscore for a game, print box-style output.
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

	// 2026-03-26 Pirates @ Mets
	gamePk := 823649

	linescore, err := client.Game.Linescore(ctx, gamePk)
	if err != nil {
		log.Fatal(err)
	}

	boxscore, err := client.Game.Boxscore(ctx, gamePk)
	if err != nil {
		log.Fatal(err)
	}

	// Get team abbreviations from the boxscore
	awayName := "AWAY"
	homeName := "HOME"
	if boxscore.Teams.Away != nil && boxscore.Teams.Away.Team != nil {
		awayName = boxscore.Teams.Away.Team.Abbreviation
	}
	if boxscore.Teams.Home != nil && boxscore.Teams.Home.Team != nil {
		homeName = boxscore.Teams.Home.Team.Abbreviation
	}

	// Print inning-by-inning linescore
	fmt.Print("         ")
	for _, inn := range linescore.Innings {
		fmt.Printf(" %2d", inn.Num)
	}
	fmt.Println("   R  H  E")

	fmt.Printf("%-8s ", awayName)
	for _, inn := range linescore.Innings {
		fmt.Printf(" %2s", dashInt(inn.Away.Runs))
	}
	printTotals(linescore.Teams.Away)

	fmt.Printf("%-8s ", homeName)
	for _, inn := range linescore.Innings {
		fmt.Printf(" %2s", dashInt(inn.Home.Runs))
	}
	printTotals(linescore.Teams.Home)
}

func printTotals(t *models.LinescoreTeamTotal) {
	if t == nil {
		fmt.Println()
		return
	}
	fmt.Printf("  %2d %2d %2d\n", ptrInt(t.Runs), ptrInt(t.Hits), ptrInt(t.Errors))
}

func dashInt(i *int) string {
	if i != nil {
		return fmt.Sprintf("%d", *i)
	}
	return "-"
}

func ptrInt(i *int) int {
	if i != nil {
		return *i
	}
	return 0
}
