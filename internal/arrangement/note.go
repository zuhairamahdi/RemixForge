package arrangement

// Note represents a musical note in an arrangement.
type Note struct {
	Pitch    uint8
	Velocity uint8

	Start uint64
	End   uint64
}
