// Player Stats: look up a player and fetch their season hitting stats.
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

	// Aaron Judge (ID: 592450)
	player, err := client.People.Get(ctx, 592450)
	if err != nil {
		log.Fatal(err)
	}
	if player == nil {
		log.Fatal("player not found")
	}

	fmt.Printf("%s  #%s  %s\n", player.FullName, ptrStr(player.PrimaryNumber), posName(player.PrimaryPosition))
	fmt.Printf("Bats: %s  Throws: %s  Age: %d\n\n",
		ptrDesc(player.BatSide), ptrDesc(player.PitchHand), ptrInt(player.CurrentAge))

	// Fetch 2026 season hitting stats
	stats, err := client.People.Stats(ctx, 592450,
		mlb.WithStatType(models.StatTypeSeason),
		mlb.WithStatGroup(models.StatGroupHitting),
		mlb.WithSeason(2026),
	)
	if err != nil {
		log.Fatal(err)
	}

	for _, block := range stats {
		for _, split := range block.Splits {
			s := split.Stat
			fmt.Printf("2026 Hitting: %v G, %v AB, %v H, %v HR, %v RBI, %s AVG, %s OPS\n",
				statVal(s, "gamesPlayed"), statVal(s, "atBats"),
				statVal(s, "hits"), statVal(s, "homeRuns"), statVal(s, "rbi"),
				statVal(s, "avg"), statVal(s, "ops"))
		}
	}
}

// Helpers to safely dereference optional fields.
func ptrStr(s *string) string {
	if s != nil {
		return *s
	}
	return "?"
}

func ptrInt(i *int) int {
	if i != nil {
		return *i
	}
	return 0
}

func ptrDesc(cd *models.CodeDescription) string {
	if cd != nil {
		return cd.Description
	}
	return "?"
}

func posName(p *models.Position) string {
	if p != nil {
		return p.Name
	}
	return "?"
}

func statVal(s map[string]any, key string) any {
	if v, ok := s[key]; ok {
		return v
	}
	return "-"
}
