package arrangement

// Arrangement represents a complete multi-track musical arrangement.
type Arrangement struct {
	Name   string
	Tracks []Track
}

// Track represents one instrument or musical role in an arrangement.
type Track struct {
	Name       string
	Role       Role
	Instrument Instrument
	Notes      []Note
}
