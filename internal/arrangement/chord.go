package arrangement

// Chord represents a musical chord.
type Chord struct {
	Name  string
	Root  uint8
	Minor bool
	Notes []uint8
}
