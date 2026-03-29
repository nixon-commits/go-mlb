// This program exercises the GameService endpoints (Linescore, Boxscore, PlayByPlay)
// against the live MLB Stats API with a wide variety of game types, seasons, and
// query parameter combinations to verify that JSON responses are correctly captured
// by the SDK models.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	mlb "github.com/pmurley/go-mlb"
	"github.com/pmurley/go-mlb/models"
)

type testGame struct {
	Name   string
	GamePk int
}

var testGames = []testGame{
	// ── Recent / current ──
	{"2026-03-26 Pirates @ Mets (yesterday)", 823649},
	{"2026-03-26 White Sox @ Brewers (yesterday)", 823812},
	{"2026-03-27 Yankees @ Giants (today, possibly live)", 823243},
	{"2026-03-27 Rockies @ Marlins (today, possibly live)", 823893},

	// ── 2025 season ──
	{"2025 Opening Day: Brewers @ Yankees", 778557},
	{"2025 Opening Day: Phillies @ Nationals", 778555},

	// ── 2024 regular season ──
	{"2024 WSH 1, NYM 0 (low-scoring, 9 inn)", 744834},
	{"2024 COL vs TEX (high-scoring, 15-7)", 745549},

	// ── 2024 postseason ──
	{"2024 World Series Game 1 (NYY @ LAD)", 775300},
	{"2024 ALCS Game 5 (NYY @ CLE)", 775309},

	// ── Extra innings ──
	{"2023 ARI vs MIL (11 innings)", 717003},

	// ── Older seasons ──
	{"2019 CHC vs MIL", 567403},
	{"2017 WS Game 5 HOU vs LAD (13-12, 10inn)", 526517},

	// ── 2024 All-Star Game ──
	{"2024 All-Star Game", 746494},

	// ── 2025 Spring Training ──
	{"2025 Spring Training PHI vs MIN", 778877},
}

var (
	totalPassed   int
	totalFailed   int
	totalWarnings int
	failures      []string
)

func pass() { totalPassed++ }
func fail(msg string) {
	totalFailed++
	failures = append(failures, msg)
	fmt.Printf("  FAIL: %s\n", msg)
}
func warn(msg string) {
	totalWarnings++
	fmt.Printf("  WARN: %s\n", msg)
}

func main() {
	client := mlb.NewClient(mlb.WithRateLimit(5))
	ctx := context.Background()

	for _, tg := range testGames {
		header(tg.Name, tg.GamePk)
		testLinescore(ctx, client, tg)
		testBoxscore(ctx, client, tg)
		testPlayByPlay(ctx, client, tg)
	}

	// ── Query parameter experiments ──
	header("QUERY PARAM: Linescore with timecode", 744834)
	testLinescoreWithTimecode(ctx, client)

	header("QUERY PARAM: Boxscore with timecode", 744834)
	testBoxscoreWithTimecode(ctx, client)

	header("QUERY PARAM: PlayByPlay with timecode", 744834)
	testPlayByPlayWithTimecode(ctx, client)

	header("QUERY PARAM: Linescore with fields filter", 744834)
	testLinescoreWithFields(ctx, client)

	header("QUERY PARAM: Boxscore with fields filter", 744834)
	testBoxscoreWithFields(ctx, client)

	// ── Unmarshal completeness: check for unknown fields in JSON ──
	header("UNMARSHAL COMPLETENESS (2024 regular)", 744834)
	testUnmarshalCompleteness(744834)

	header("UNMARSHAL COMPLETENESS (2024 WS)", 775300)
	testUnmarshalCompleteness(775300)

	header("UNMARSHAL COMPLETENESS (2025 Opening Day)", 778557)
	testUnmarshalCompleteness(778557)

	header("UNMARSHAL COMPLETENESS (yesterday's game)", 823649)
	testUnmarshalCompleteness(823649)

	// ── Summary ──
	fmt.Println("\n" + strings.Repeat("=", 70))
	fmt.Printf("FINAL: %d passed, %d failed, %d warnings\n", totalPassed, totalFailed, totalWarnings)
	if len(failures) > 0 {
		fmt.Println("\nFailures:")
		for _, f := range failures {
			fmt.Printf("  - %s\n", f)
		}
	}
	fmt.Println(strings.Repeat("=", 70))
	if totalFailed > 0 {
		os.Exit(1)
	}
}

func header(name string, gamePk int) {
	fmt.Printf("\n%s\nGAME: %s (gamePk=%d)\n%s\n",
		strings.Repeat("=", 70), name, gamePk, strings.Repeat("=", 70))
}

// ── Linescore ──

func testLinescore(ctx context.Context, client *mlb.Client, tg testGame) {
	fmt.Printf("\n  ── Linescore ──\n")
	ls, err := client.Game.Linescore(ctx, tg.GamePk)
	if err != nil {
		fail(fmt.Sprintf("[%s] Linescore error: %v", tg.Name, err))
		return
	}

	check := func(name string, ok bool) {
		if ok {
			pass()
		} else {
			warn(fmt.Sprintf("[%s] Linescore: %s", tg.Name, name))
		}
	}

	check("CurrentInning", ls.CurrentInning != nil)
	check("CurrentInningOrdinal", ls.CurrentInningOrdinal != nil)
	check("ScheduledInnings", ls.ScheduledInnings != nil)
	check("Innings non-empty", len(ls.Innings) > 0)
	check("Teams.Home", ls.Teams.Home != nil)
	check("Teams.Away", ls.Teams.Away != nil)

	if len(ls.Innings) > 0 {
		for _, inn := range ls.Innings {
			if inn.OrdinalNum == "" {
				fail(fmt.Sprintf("[%s] Inning %d missing OrdinalNum", tg.Name, inn.Num))
			}
		}
		pass()
	}

	if ls.Teams.Home != nil && ls.Teams.Away != nil {
		fmt.Printf("  Score: Away %d, Home %d (%d innings)\n",
			pInt(ls.Teams.Away.Runs), pInt(ls.Teams.Home.Runs), len(ls.Innings))
		if ls.Teams.Home.IsWinner != nil {
			fmt.Printf("  Home isWinner: %v\n", *ls.Teams.Home.IsWinner)
			pass()
		}
	}

	if ls.Defense != nil {
		if ls.Defense.Pitcher != nil {
			fmt.Printf("  Defense pitcher: %s\n", ls.Defense.Pitcher.FullName)
			pass()
		}
		if ls.Defense.Team != nil {
			fmt.Printf("  Defense team: %s\n", ls.Defense.Team.Name)
			pass()
		}
	}
	if ls.Offense != nil && ls.Offense.Team != nil {
		fmt.Printf("  Offense team: %s\n", ls.Offense.Team.Name)
		pass()
	}
}

// ── Boxscore ──

func testBoxscore(ctx context.Context, client *mlb.Client, tg testGame) {
	fmt.Printf("\n  ── Boxscore ──\n")
	bs, err := client.Game.Boxscore(ctx, tg.GamePk)
	if err != nil {
		fail(fmt.Sprintf("[%s] Boxscore error: %v", tg.Name, err))
		return
	}

	for _, side := range []struct {
		name string
		team *models.TeamBoxscore
	}{
		{"Home", bs.Teams.Home},
		{"Away", bs.Teams.Away},
	} {
		if side.team == nil {
			fail(fmt.Sprintf("[%s] %s team nil", tg.Name, side.name))
			continue
		}
		t := side.team

		if t.Team != nil && t.Team.Name != "" {
			fmt.Printf("  %s: %s\n", side.name, t.Team.Name)
			pass()
		} else {
			warn(fmt.Sprintf("[%s] %s team name missing", tg.Name, side.name))
		}

		if len(t.Players) > 0 {
			fmt.Printf("  %s players: %d\n", side.name, len(t.Players))
			pass()

			// Check all players have names and check for various stat types
			hasBatting, hasPitching, hasFielding := false, false, false
			hasSeasonStats := false
			hasJerseyNum := false
			hasPosition := false
			hasGameStatus := false
			for _, p := range t.Players {
				if p.Person.FullName == "" {
					fail(fmt.Sprintf("[%s] %s player ID %d missing name", tg.Name, side.name, p.Person.ID))
				}
				if p.Stats.Batting != nil {
					hasBatting = true
				}
				if p.Stats.Pitching != nil {
					hasPitching = true
				}
				if p.Stats.Fielding != nil {
					hasFielding = true
				}
				if p.SeasonStats.Batting != nil || p.SeasonStats.Pitching != nil {
					hasSeasonStats = true
				}
				if p.JerseyNumber != nil {
					hasJerseyNum = true
				}
				if p.Position != nil {
					hasPosition = true
				}
				if p.GameStatus != nil {
					hasGameStatus = true
				}
			}
			if hasBatting {
				pass()
			} else {
				warn(fmt.Sprintf("[%s] %s no batting stats", tg.Name, side.name))
			}
			if hasPitching {
				pass()
			} else {
				warn(fmt.Sprintf("[%s] %s no pitching stats", tg.Name, side.name))
			}
			if hasFielding {
				pass()
			} else {
				warn(fmt.Sprintf("[%s] %s no fielding stats", tg.Name, side.name))
			}
			if hasSeasonStats {
				pass()
			} else {
				warn(fmt.Sprintf("[%s] %s no season stats", tg.Name, side.name))
			}
			if hasJerseyNum {
				pass()
			}
			if hasPosition {
				pass()
			}
			if hasGameStatus {
				pass()
			}
		} else {
			fail(fmt.Sprintf("[%s] %s no players", tg.Name, side.name))
		}

		// Team stats
		if t.TeamStats.Batting != nil && t.TeamStats.Batting.Hits != nil {
			fmt.Printf("  %s batting: %d H, %d R\n", side.name,
				pInt(t.TeamStats.Batting.Hits), pInt(t.TeamStats.Batting.Runs))
			pass()
		}
		if t.TeamStats.Pitching != nil && t.TeamStats.Pitching.StrikeOuts != nil {
			fmt.Printf("  %s pitching: %d K, %s ERA\n", side.name,
				pInt(t.TeamStats.Pitching.StrikeOuts), pStr(t.TeamStats.Pitching.ERA))
			pass()
		}
		if t.TeamStats.Fielding != nil && t.TeamStats.Fielding.Errors != nil {
			fmt.Printf("  %s fielding: %d E\n", side.name, pInt(t.TeamStats.Fielding.Errors))
			pass()
		}

		if len(t.BattingOrder) > 0 {
			pass()
		}
		if len(t.Info) > 0 {
			pass()
		}
	}

	if len(bs.Officials) > 0 {
		pass()
		for _, o := range bs.Officials {
			if o.Official.FullName == "" {
				fail(fmt.Sprintf("[%s] Official missing name", tg.Name))
			}
		}
	}
	if len(bs.TopPerformers) > 0 {
		pass()
	}
}

// ── PlayByPlay ──

func testPlayByPlay(ctx context.Context, client *mlb.Client, tg testGame) {
	fmt.Printf("\n  ── PlayByPlay ──\n")
	pbp, err := client.Game.PlayByPlay(ctx, tg.GamePk)
	if err != nil {
		fail(fmt.Sprintf("[%s] PlayByPlay error: %v", tg.Name, err))
		return
	}

	if len(pbp.AllPlays) == 0 {
		fail(fmt.Sprintf("[%s] AllPlays empty", tg.Name))
		return
	}
	fmt.Printf("  AllPlays: %d, ScoringPlays: %d, PlaysByInning: %d\n",
		len(pbp.AllPlays), len(pbp.ScoringPlays), len(pbp.PlaysByInning))
	pass()

	// Validate scoring play indices
	for _, idx := range pbp.ScoringPlays {
		if idx < 0 || idx >= len(pbp.AllPlays) {
			fail(fmt.Sprintf("[%s] ScoringPlay index %d out of range [0,%d)", tg.Name, idx, len(pbp.AllPlays)))
		}
	}
	pass()

	// Count event types and check data
	stats := struct {
		pitch, action, pickoff, stepoff, noPitch int
		hasStatcast, hasHitData, hasReview        bool
		unknownTypes                              []string
	}{}

	for _, play := range pbp.AllPlays {
		if play.Matchup.Batter.ID == 0 {
			warn(fmt.Sprintf("[%s] Play %d has no batter", tg.Name, play.AtBatIndex))
		}

		for _, evt := range play.PlayEvents {
			switch evt.Type {
			case "pitch":
				stats.pitch++
				if evt.PitchData != nil && evt.PitchData.StartSpeed != nil {
					stats.hasStatcast = true
				}
				if evt.HitData != nil {
					stats.hasHitData = true
				}
			case "action":
				stats.action++
			case "pickoff":
				stats.pickoff++
			case "stepoff":
				stats.stepoff++
			case "no_pitch":
				stats.noPitch++
			default:
				stats.unknownTypes = append(stats.unknownTypes, evt.Type)
			}
		}
		if play.ReviewDetails != nil {
			stats.hasReview = true
		}
	}

	fmt.Printf("  Events: pitch=%d action=%d pickoff=%d stepoff=%d no_pitch=%d\n",
		stats.pitch, stats.action, stats.pickoff, stats.stepoff, stats.noPitch)
	fmt.Printf("  hasStatcast=%v hasHitData=%v hasReview=%v\n",
		stats.hasStatcast, stats.hasHitData, stats.hasReview)

	if len(stats.unknownTypes) > 0 {
		warn(fmt.Sprintf("[%s] Unknown event types: %v", tg.Name, stats.unknownTypes))
	}
	if stats.pitch > 0 {
		pass()
	} else {
		fail(fmt.Sprintf("[%s] No pitch events", tg.Name))
	}

	// Check runners
	runnerCount := 0
	scoringRunners := 0
	for _, play := range pbp.AllPlays {
		for _, r := range play.Runners {
			runnerCount++
			if r.Details.IsScoringEvent {
				scoringRunners++
			}
		}
	}
	fmt.Printf("  Runner movements: %d (scoring: %d)\n", runnerCount, scoringRunners)
	if runnerCount > 0 {
		pass()
	}

	// Check playsByInning hit data
	hitEntries := 0
	for _, pbi := range pbp.PlaysByInning {
		if pbi.Hits != nil {
			hitEntries += len(pbi.Hits.Home) + len(pbi.Hits.Away)
		}
	}
	if hitEntries > 0 {
		fmt.Printf("  PlaysByInning hit entries: %d\n", hitEntries)
		pass()
	}
}

// ── Query Parameter Tests ──

func testLinescoreWithTimecode(ctx context.Context, client *mlb.Client) {
	fmt.Printf("\n  ── Linescore with timecode (mid-game snapshot) ──\n")
	// 2024-07-04 game, timecode from ~5th inning
	ls, err := client.Game.Linescore(ctx, 744834, mlb.WithTimecode("20240705_000000"))
	if err != nil {
		fail(fmt.Sprintf("Linescore+timecode error: %v", err))
		return
	}
	fmt.Printf("  Innings at timecode: %d\n", len(ls.Innings))
	if ls.CurrentInning != nil {
		fmt.Printf("  CurrentInning: %d\n", *ls.CurrentInning)
	}
	pass()

	// Try a very early timecode (before game starts or early)
	ls2, err := client.Game.Linescore(ctx, 744834, mlb.WithTimecode("20240704_200000"))
	if err != nil {
		fail(fmt.Sprintf("Linescore+early timecode error: %v", err))
		return
	}
	fmt.Printf("  Early timecode innings: %d\n", len(ls2.Innings))
	pass()
}

func testBoxscoreWithTimecode(ctx context.Context, client *mlb.Client) {
	fmt.Printf("\n  ── Boxscore with timecode ──\n")
	bs, err := client.Game.Boxscore(ctx, 744834, mlb.WithTimecode("20240705_000000"))
	if err != nil {
		fail(fmt.Sprintf("Boxscore+timecode error: %v", err))
		return
	}
	if bs.Teams.Home != nil && bs.Teams.Home.Team != nil {
		fmt.Printf("  Home: %s, players: %d\n", bs.Teams.Home.Team.Name, len(bs.Teams.Home.Players))
		pass()
	}
}

func testPlayByPlayWithTimecode(ctx context.Context, client *mlb.Client) {
	fmt.Printf("\n  ── PlayByPlay with timecode ──\n")
	pbp, err := client.Game.PlayByPlay(ctx, 744834, mlb.WithTimecode("20240705_000000"))
	if err != nil {
		fail(fmt.Sprintf("PlayByPlay+timecode error: %v", err))
		return
	}
	fmt.Printf("  AllPlays at timecode: %d\n", len(pbp.AllPlays))
	if pbp.CurrentPlay != nil && pbp.CurrentPlay.Result.Event != nil {
		fmt.Printf("  Current play event: %s\n", *pbp.CurrentPlay.Result.Event)
	}
	pass()
}

func testLinescoreWithFields(ctx context.Context, client *mlb.Client) {
	fmt.Printf("\n  ── Linescore with fields filter ──\n")
	ls, err := client.Game.Linescore(ctx, 744834,
		mlb.WithFields("currentInning", "teams", "innings"))
	if err != nil {
		fail(fmt.Sprintf("Linescore+fields error: %v", err))
		return
	}
	// With fields filter, some fields should be present and others nil
	fmt.Printf("  CurrentInning: %v (should be present)\n", ls.CurrentInning != nil)
	fmt.Printf("  Defense: %v (should be absent with field filter)\n", ls.Defense != nil)
	pass()
}

func testBoxscoreWithFields(ctx context.Context, client *mlb.Client) {
	fmt.Printf("\n  ── Boxscore with fields filter ──\n")
	bs, err := client.Game.Boxscore(ctx, 744834,
		mlb.WithFields("teams", "officials"))
	if err != nil {
		fail(fmt.Sprintf("Boxscore+fields error: %v", err))
		return
	}
	fmt.Printf("  Teams present: %v\n", bs.Teams.Home != nil)
	fmt.Printf("  Officials: %d\n", len(bs.Officials))
	pass()
}

// ── Unmarshal Completeness ──

func testUnmarshalCompleteness(gamePk int) {
	httpClient := &http.Client{Timeout: 30 * time.Second}
	endpoints := []struct {
		name string
		path string
	}{
		{"Linescore", fmt.Sprintf("https://statsapi.mlb.com/api/v1/game/%d/linescore", gamePk)},
		{"Boxscore", fmt.Sprintf("https://statsapi.mlb.com/api/v1/game/%d/boxscore", gamePk)},
		{"PlayByPlay", fmt.Sprintf("https://statsapi.mlb.com/api/v1/game/%d/playByPlay", gamePk)},
	}

	for _, ep := range endpoints {
		fmt.Printf("\n  ── %s strict unmarshal ──\n", ep.name)
		resp, err := httpClient.Get(ep.path)
		if err != nil {
			fail(fmt.Sprintf("HTTP %s: %v", ep.name, err))
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			fail(fmt.Sprintf("Read %s: %v", ep.name, err))
			continue
		}
		if resp.StatusCode != 200 {
			fail(fmt.Sprintf("%s HTTP %d", ep.name, resp.StatusCode))
			continue
		}

		// Parse into raw map to count total fields
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(body, &raw); err != nil {
			fail(fmt.Sprintf("%s raw parse: %v", ep.name, err))
			continue
		}
		fmt.Printf("  Top-level keys: %v\n", mapKeys(raw))

		// Try strict unmarshal with DisallowUnknownFields
		var strictErr error
		switch ep.name {
		case "Linescore":
			strictErr = strictDecode[linescoreWrapper](body)
		case "Boxscore":
			strictErr = strictDecode[boxscoreWrapper](body)
		case "PlayByPlay":
			strictErr = strictDecode[playByPlayWrapper](body)
		}

		if strictErr != nil {
			warn(fmt.Sprintf("%s unknown fields: %v", ep.name, strictErr))
			// Verify regular unmarshal still works
			switch ep.name {
			case "Linescore":
				var v linescoreWrapper
				if e2 := json.Unmarshal(body, &v); e2 != nil {
					fail(fmt.Sprintf("%s regular unmarshal: %v", ep.name, e2))
				} else {
					fmt.Printf("  Regular unmarshal OK\n")
					pass()
				}
			case "Boxscore":
				var v boxscoreWrapper
				if e2 := json.Unmarshal(body, &v); e2 != nil {
					fail(fmt.Sprintf("%s regular unmarshal: %v", ep.name, e2))
				} else {
					fmt.Printf("  Regular unmarshal OK\n")
					pass()
				}
			case "PlayByPlay":
				var v playByPlayWrapper
				if e2 := json.Unmarshal(body, &v); e2 != nil {
					fail(fmt.Sprintf("%s regular unmarshal: %v", ep.name, e2))
				} else {
					fmt.Printf("  Regular unmarshal OK\n")
					pass()
				}
			}
		} else {
			fmt.Printf("  Strict unmarshal OK (no unknown fields)\n")
			pass()
		}
	}
}

func strictDecode[T any](data []byte) error {
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	var v T
	return dec.Decode(&v)
}

type linescoreWrapper struct {
	Copyright *string `json:"copyright,omitempty"`
	models.Linescore
}

type boxscoreWrapper struct {
	Copyright *string `json:"copyright,omitempty"`
	models.Boxscore
}

type playByPlayWrapper struct {
	Copyright *string `json:"copyright,omitempty"`
	models.PlayByPlayResponse
}

// ── Helpers ──

func pInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func pStr(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

func mapKeys(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func init() {
	// Suppress unused import warnings
	_ = log.Println
}
