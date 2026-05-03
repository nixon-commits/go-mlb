package models

import (
	"encoding/json"
	"testing"
)

// TestTeamReference_AbbreviationFromHydratedTeam verifies that when a caller
// uses hydrate=team and the embedded "team" object expands to its full form,
// TeamReference picks up the abbreviation field rather than dropping it.
func TestTeamReference_AbbreviationFromHydratedTeam(t *testing.T) {
	// Trimmed sample of teams.away.team from /api/v1/schedule?hydrate=team
	hydrated := []byte(`{
		"id": 114,
		"name": "Cleveland Guardians",
		"link": "/api/v1/teams/114",
		"abbreviation": "CLE",
		"teamCode": "cle"
	}`)

	var ref TeamReference
	if err := json.Unmarshal(hydrated, &ref); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if ref.Abbreviation != "CLE" {
		t.Errorf("Abbreviation = %q, want %q", ref.Abbreviation, "CLE")
	}
	if ref.Name != "Cleveland Guardians" {
		t.Errorf("Name = %q, want %q", ref.Name, "Cleveland Guardians")
	}
}

// TestTeamReference_OmitsAbbreviationWhenAbsent confirms that an unhydrated
// team reference (id/name/link only) leaves Abbreviation empty rather than
// failing to unmarshal — the omitempty/optional contract callers rely on.
func TestTeamReference_OmitsAbbreviationWhenAbsent(t *testing.T) {
	unhydrated := []byte(`{
		"id": 114,
		"name": "Cleveland Guardians",
		"link": "/api/v1/teams/114"
	}`)

	var ref TeamReference
	if err := json.Unmarshal(unhydrated, &ref); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if ref.Abbreviation != "" {
		t.Errorf("Abbreviation = %q, want empty", ref.Abbreviation)
	}
}

// TestSportReference_AbbreviationFromStatSplit verifies that the sport block
// in a People stats split (used to identify level for minor-league game
// logs) populates Abbreviation. The MLB API returns "AAA"/"AA"/"A+"/"A" via
// this field for affiliated minors and "MLB" for the majors.
func TestSportReference_AbbreviationFromStatSplit(t *testing.T) {
	split := []byte(`{
		"id": 11,
		"name": "Triple-A",
		"link": "/api/v1/sports/11",
		"abbreviation": "AAA"
	}`)

	var ref SportReference
	if err := json.Unmarshal(split, &ref); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if ref.Abbreviation != "AAA" {
		t.Errorf("Abbreviation = %q, want %q", ref.Abbreviation, "AAA")
	}
}
