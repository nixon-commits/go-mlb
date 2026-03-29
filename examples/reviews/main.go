// Reviews: fetch 2026 ABS (Automated Ball-Strike) challenges and summarize
// the new pitch challenge system introduced in 2026.
package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	mlb "github.com/pmurley/go-mlb"
	"github.com/pmurley/go-mlb/models"
)

func main() {
	client := mlb.NewClient()
	ctx := context.Background()

	// Build a team ID → abbreviation lookup
	teams, err := client.Teams.List(ctx, mlb.WithSportID(models.SportMLB))
	if err != nil {
		log.Fatal(err)
	}
	teamAbbr := make(map[int]string, len(teams))
	for _, t := range teams {
		teamAbbr[t.ID] = t.Abbreviation
	}

	reviews, err := client.Reviews.Get(ctx,
		models.SportMLB, 2026, models.GameTypeRegularSeason,
	)
	if err != nil {
		log.Fatal(err)
	}

	// Separate ABS pitch challenges from traditional replay reviews
	var abs, traditional []models.ReviewSplit
	for _, split := range reviews.Splits {
		desc := strings.ToLower(split.Stat.Play.Details.Description)
		if strings.Contains(desc, "pitch result") {
			abs = append(abs, split)
		} else {
			traditional = append(traditional, split)
		}
	}

	absOverturned := countOverturned(abs)
	fmt.Println("2026 ABS (Automated Ball-Strike) Challenges")
	fmt.Println("--------------------------------------------")
	fmt.Printf("  Total:      %d\n", len(abs))
	fmt.Printf("  Overturned: %d (%.0f%%)\n", absOverturned, pct(absOverturned, len(abs)))
	fmt.Printf("  Confirmed:  %d (%.0f%%)\n", len(abs)-absOverturned, pct(len(abs)-absOverturned, len(abs)))

	tradOverturned := countOverturned(traditional)
	fmt.Printf("\nTraditional Replay Reviews: %d (%d overturned)\n", len(traditional), tradOverturned)

	// Per-team challenge summary
	type teamStats struct {
		challenges, overturned int
	}
	byTeam := map[string]*teamStats{}
	for _, s := range abs {
		id := 0
		if s.Stat.Play.ReviewDetails.ChallengeTeamID != nil {
			id = *s.Stat.Play.ReviewDetails.ChallengeTeamID
		}
		abbr := teamAbbr[id]
		ts, ok := byTeam[abbr]
		if !ok {
			ts = &teamStats{}
			byTeam[abbr] = ts
		}
		ts.challenges++
		if s.Stat.Play.ReviewDetails.IsOverturned {
			ts.overturned++
		}
	}

	fmt.Println("\nChallenges by Team:")
	fmt.Printf("  %-5s  %s  %s  %s\n", "Team", "Tot", "Won", "Win%")
	fmt.Println("  ----------------------------")
	for abbr, ts := range byTeam {
		fmt.Printf("  %-5s  %3d  %3d   %3.0f%%\n",
			abbr, ts.challenges, ts.overturned, pct(ts.overturned, ts.challenges))
	}

	// Show recent individual challenges
	fmt.Println("\nRecent ABS Challenges:")
	fmt.Printf("  %-12s  %-11s  %-7s  %-7s  %-10s  %s\n",
		"Date", "Game", "Ump", "ABS", "Result", "By")
	fmt.Println("  -----------------------------------------------------------------")
	limit := 15
	if len(abs) < limit {
		limit = len(abs)
	}
	for _, split := range abs[:limit] {
		rd := split.Stat.Play.ReviewDetails

		// Parse original call from description (text after last ": ")
		umpCall := "Ball"
		desc := split.Stat.Play.Details.Description
		if i := strings.LastIndex(desc, ": "); i >= 0 {
			orig := strings.ToLower(strings.TrimSuffix(desc[i+2:], "."))
			if strings.Contains(orig, "strike") {
				umpCall = "Strike"
			}
		}

		absCall := umpCall
		if rd.IsOverturned {
			if umpCall == "Ball" {
				absCall = "Strike"
			} else {
				absCall = "Ball"
			}
		}

		verdict := "Confirmed"
		if rd.IsOverturned {
			verdict = "OVERTURNED"
		}

		away := teamAbbr[split.AwayTeam.ID]
		home := teamAbbr[split.HomeTeam.ID]
		challenger := ""
		if rd.ChallengeTeamID != nil {
			challenger = teamAbbr[*rd.ChallengeTeamID]
		}

		fmt.Printf("  %-12s  %3s @ %-3s  %-7s  %-7s  %-10s  %s\n",
			split.Date, away, home, umpCall, absCall, verdict, challenger)
	}
}

func countOverturned(splits []models.ReviewSplit) int {
	n := 0
	for _, s := range splits {
		if s.Stat.Play.ReviewDetails.IsOverturned {
			n++
		}
	}
	return n
}

func pct(num, denom int) float64 {
	if denom == 0 {
		return 0
	}
	return float64(num) / float64(denom) * 100
}
