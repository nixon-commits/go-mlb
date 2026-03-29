package models

// UniformAssetType classifies a uniform asset (jersey, pants, or cap).
type UniformAssetType struct {
	// UniformAssetTypeID is the numeric type identifier.
	UniformAssetTypeID int `json:"uniformAssetTypeId"`
	// UniformAssetTypeCode is the single-letter code ("J", "P", "C").
	UniformAssetTypeCode string `json:"uniformAssetTypeCode"`
	// UniformAssetTypeText is the short type name ("Jersey", "Pants", "Cap").
	UniformAssetTypeText string `json:"uniformAssetTypeText"`
	// UniformAssetTypeDesc is the longer description.
	UniformAssetTypeDesc string `json:"uniformAssetTypeDesc"`
}

// UniformAsset represents a single uniform piece (jersey, pants, or cap)
// as returned by the uniform endpoints.
type UniformAsset struct {
	// UniformAssetID is the unique asset identifier.
	UniformAssetID int `json:"uniformAssetId"`
	// UniformAssetCode is the coded identifier (e.g., "147_jersey_2_2026").
	UniformAssetCode string `json:"uniformAssetCode"`
	// UniformAssetText is the human-readable description (e.g., "Yankees Away Grey Jersey").
	UniformAssetText string `json:"uniformAssetText"`
	// UniformAssetType classifies this asset as jersey, pants, or cap.
	UniformAssetType UniformAssetType `json:"uniformAssetType"`
	// Active indicates whether this asset is currently in use.
	Active bool `json:"active"`
	// StartSeason is the first season this asset is used. Only present on
	// the team endpoint, absent from game endpoint responses.
	StartSeason *string `json:"startSeason,omitempty"`
	// EndSeason is the last season this asset is used. Only present on
	// the team endpoint, absent from game endpoint responses.
	EndSeason *string `json:"endSeason,omitempty"`
}

// TeamUniforms represents the uniform assets for a single team as returned
// by the GET /uniforms/team endpoint.
type TeamUniforms struct {
	// TeamID is the team's identifier.
	TeamID int `json:"teamId"`
	// UniformAssets contains the team's uniform pieces for the requested season.
	UniformAssets []UniformAsset `json:"uniformAssets"`
}

// GameUniformTeam represents a team's uniform data for a specific game.
type GameUniformTeam struct {
	// ID is the team identifier.
	ID int `json:"id"`
	// TeamName is the short team name (e.g., "NY Yankees", "San Francisco").
	TeamName string `json:"teamName"`
	// UniformAssets contains the uniform pieces worn in this game.
	UniformAssets []UniformAsset `json:"uniformAssets"`
	// Link is the API path for the team resource.
	Link string `json:"link"`
}

// GameUniforms represents the uniform data for a single game as returned
// by the GET /uniforms/game endpoint.
type GameUniforms struct {
	// GamePk is the game's primary key.
	GamePk int `json:"gamePk"`
	// Home is the home team's uniform data. Absent for games without uniform data.
	Home *GameUniformTeam `json:"home,omitempty"`
	// Away is the away team's uniform data. Absent for games without uniform data.
	Away *GameUniformTeam `json:"away,omitempty"`
}

// TeamUniformsResponse is the top-level response wrapper for the
// GET /uniforms/team endpoint.
type TeamUniformsResponse struct {
	// Uniforms contains one entry per requested team.
	Uniforms []TeamUniforms `json:"uniforms"`
}

// GameUniformsResponse is the top-level response wrapper for the
// GET /uniforms/game endpoint.
type GameUniformsResponse struct {
	// Uniforms contains one entry per requested game.
	Uniforms []GameUniforms `json:"uniforms"`
}
