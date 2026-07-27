package arrangement

import midipkg "github.com/zuhairamahdi/remixforge/internal/midi"

// ConvertNotes converts MIDI inspection notes into arrangement notes.
func ConvertNotes(notes []midipkg.NoteInfo) []Note {
	result := make([]Note, 0, len(notes))

	for _, note := range notes {
		result = append(result, Note{
			Pitch:    note.Pitch,
			Velocity: note.Velocity,
			Start:    note.Start,
			End:      note.End,
		})
	}

	return result
}
