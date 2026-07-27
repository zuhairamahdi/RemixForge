package arrangement

// Role describes the musical purpose of a track.
type Role string

const (
	RoleMelody        Role = "melody"
	RoleChords        Role = "chords"
	RoleBass          Role = "bass"
	RoleCountermelody Role = "countermelody"
	RoleDrums         Role = "drums"
)
