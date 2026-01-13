package models

// Playlist represents a parsed HLS playlist
type Playlist struct {
	TargetDuration int
	Segments       []Segment
}

// Segment represents a single video segment
type Segment struct {
	URI      string
	Duration float64
}

// ValidationResult holds validation outcome
type ValidationResult struct {
	Valid    bool
	Errors   []string
	Warnings []string
}
