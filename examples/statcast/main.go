// Statcast: fetch sabermetric stats and batted ball data (exit velo, launch angle).
package main

import (
	"context"
	"fmt"
	"log"
	"sort"

	mlb "github.com/pmurley/go-mlb"
	"github.com/pmurley/go-mlb/models"
)

func main() {
	client := mlb.NewClient()
	ctx := context.Background()

	// --- Part 1: Sabermetric profile for Aaron Judge ---

	saber, err := client.People.Stats(ctx, 592450, // Aaron Judge
		mlb.WithStatType(models.StatTypeSabermetrics),
		mlb.WithStatGroup(models.StatGroupHitting),
		mlb.WithSeason(2026),
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Aaron Judge — 2026 Sabermetrics")
	fmt.Println("-------------------------------")
	for _, block := range saber {
		for _, split := range block.Splits {
			s := split.Stat
			fmt.Printf("  WAR:  %v\n", val(s, "war"))
			fmt.Printf("  wOBA: %v\n", val(s, "woba"))
			fmt.Printf("  wRC+: %v\n", val(s, "wRcPlus"))
			fmt.Printf("  wRAA: %v\n", val(s, "wRaa"))
		}
	}

	// --- Part 2: Batted ball data from a game ---

	// 2026-03-26 Pirates @ Mets (gamePk 823649)
	pbp, err := client.Game.PlayByPlay(ctx, 823649)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nBatted Balls — PIT @ NYM, 2026-03-26")
	fmt.Println("----------------------------------------------")
	fmt.Printf("%-20s  %5s  %5s  %5s  %s\n", "Batter", "EV", "LA", "Dist", "Result")
	fmt.Println("----------------------------------------------")

	type battedBall struct {
		batter   string
		ev, la   float64
		dist     float64
		result   string
		hardness string
	}
	var balls []battedBall

	for _, play := range pbp.AllPlays {
		for _, event := range play.PlayEvents {
			if event.HitData == nil || event.HitData.LaunchSpeed == nil {
				continue
			}
			hd := event.HitData
			bb := battedBall{
				batter: play.Matchup.Batter.FullName,
				ev:     *hd.LaunchSpeed,
				result: ptrStr(play.Result.Event),
			}
			if hd.LaunchAngle != nil {
				bb.la = *hd.LaunchAngle
			}
			if hd.TotalDistance != nil {
				bb.dist = *hd.TotalDistance
			}
			balls = append(balls, bb)
		}
	}

	// Sort by exit velocity, hardest hit first
	sort.Slice(balls, func(i, j int) bool { return balls[i].ev > balls[j].ev })

	for _, bb := range balls {
		fmt.Printf("%-20s  %5.1f  %5.1f  %5.0f  %s\n",
			bb.batter, bb.ev, bb.la, bb.dist, bb.result)
	}
	fmt.Printf("\n%d total batted balls\n", len(balls))
}

func val(s map[string]any, key string) any {
	if v, ok := s[key]; ok {
		return v
	}
	return "-"
}

func ptrStr(s *string) string {
	if s != nil {
		return *s
	}
	return ""
}
