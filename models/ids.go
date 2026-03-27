package models

// Well-known MLB team IDs. These are stable identifiers assigned by the
// MLB Stats API. Use these instead of raw integer IDs for readability:
//
//	client.Teams.Get(ctx, models.TeamYankees)
const (
	TeamAngels        = 108
	TeamDiamondbacks  = 109
	TeamOrioles       = 110
	TeamRedSox        = 111
	TeamCubs          = 112
	TeamReds          = 113
	TeamGuardians     = 114
	TeamRockies       = 115
	TeamTigers        = 116
	TeamAstros        = 117
	TeamRoyals        = 118
	TeamDodgers       = 119
	TeamNationals     = 120
	TeamMets          = 121
	TeamAthletics     = 133
	TeamPirates       = 134
	TeamPadres        = 135
	TeamMariners      = 136
	TeamGiants        = 137
	TeamCardinals     = 138
	TeamRays          = 139
	TeamRangers       = 140
	TeamBlueJays      = 141
	TeamTwins         = 142
	TeamPhillies      = 143
	TeamBraves        = 144
	TeamWhiteSox      = 145
	TeamMarlins       = 146
	TeamYankees       = 147
	TeamBrewers       = 158
)

// Well-known sport IDs for active sport levels tracked by the MLB Stats API.
const (
	SportMLB            = 1
	SportTripleA        = 11
	SportDoubleA        = 12
	SportHighA          = 13
	SportSingleA        = 14
	SportRookie         = 16
	SportWinterLeagues  = 17
	SportMinorLeagues   = 21
	SportCollege        = 22
	SportIndependent    = 23
	SportNPB            = 31  // Nippon Professional Baseball
	SportKBO            = 32  // Korean Baseball Organization
	SportInternational  = 51
	SportOlympic        = 52
	SportNegroLeagues   = 61
	SportHighSchool     = 586
	SportInternational18U = 509
	SportInternational16U = 510
	SportWomensSoftball = 576
	SportInternationalAmateur = 6005
)

// Well-known league IDs.
const (
	LeagueAmerican   = 103
	LeagueNational   = 104
	LeagueCactus     = 114 // Spring training (Arizona)
	LeagueGrapefruit = 115 // Spring training (Florida)
)

// Well-known division IDs for the six current MLB divisions.
const (
	DivisionALEast    = 201
	DivisionALCentral = 202
	DivisionALWest    = 200
	DivisionNLEast    = 204
	DivisionNLCentral = 205
	DivisionNLWest    = 203
)
