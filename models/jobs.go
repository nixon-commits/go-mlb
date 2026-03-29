package models

// JobEntry represents a non-player personnel roster entry returned by the
// Jobs endpoints. Each entry pairs a person with their job metadata.
type JobEntry struct {
	// Person is a reference to the person holding this job.
	Person PersonReference `json:"person"`
	// JerseyNumber is the person's jersey number. May be empty for
	// non-field personnel (e.g., official scorers, datacasters).
	JerseyNumber string `json:"jerseyNumber"`
	// Job is the human-readable job name (e.g., "Umpire", "Manager").
	Job string `json:"job"`
	// JobID is the job type code (e.g., "UMPR", "MNGR", "SCOR").
	JobID string `json:"jobId"`
	// Title is the person's title, usually the same as Job but can differ
	// (e.g., "Applied Physiologist" for a Physician job).
	Title string `json:"title"`
}

// JobsResponse is the top-level response wrapper for jobs endpoints.
type JobsResponse struct {
	// Copyright is the MLB copyright string returned in API responses.
	Copyright *string `json:"copyright,omitempty"`
	// Roster contains the list of job entries returned by the API.
	Roster []JobEntry `json:"roster"`
}
