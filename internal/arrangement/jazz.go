package arrangement

// Jazz creates a basic jazz arrangement structure.
func Jazz() Arrangement {
	return Arrangement{
		Name: "jazz",
		Tracks: []Track{
			{
				Name:       "Lead Saxophone",
				Role:       RoleMelody,
				Instrument: Saxophone,
			},
			{
				Name:       "Piano",
				Role:       RoleChords,
				Instrument: Piano,
			},
			{
				Name:       "Bass",
				Role:       RoleBass,
				Instrument: AcousticBass,
			},
		},
	}
}
