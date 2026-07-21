# RemixForge

RemixForge is a personal CLI tool for transforming existing music into new arrangements and covers.

The goal is to take an existing piece of music, extract its musical structure, transform it, and eventually generate new multi-instrument arrangements such as:

* Piano covers
* Saxophone covers
* Guitar arrangements
* Jazz versions
* Lullabies
* Lo-fi versions
* Orchestral arrangements
* Retro game-style remixes

The project is currently in the early development stage.

---

## Current Pipeline

The current pipeline is:

```text
Original Audio
    │
    ▼
Analyze
    │
    ▼
Prepare Audio
    │
    ▼
Extract Melody
    │
    ▼
MIDI
    │
    ▼
Inspect
    │
    ▼
Clean
    │
    ▼
Transform
    │
    ▼
Render
    │
    ▼
WAV Audio
```

The current working pipeline can:

1. Analyze an audio file
2. Convert source audio to WAV
3. Extract musical notes from audio into MIDI
4. Inspect MIDI files
5. Clean MIDI data
6. Transform MIDI notes
7. Change tempo
8. Transpose notes
9. Render MIDI back to audio

---

# Project Structure

The project is written in Go.

```text
remixforge/
├── cmd/
│   └── remixforge/
│       └── main.go
│
├── internal/
│   ├── analysis/
│   │   ├── audio.go
│   │   └── midi.go
│   │
│   ├── audio/
│   │   ├── prepare.go
│   │   └── ...
│   │
│   ├── cli/
│   │   └── root.go
│   │
│   ├── midi/
│   │   ├── clean.go
│   │   ├── inspect.go
│   │   └── transform.go
│   │
│   └── project/
│       └── project.go
│
├── projects/
│   └── <project-name>/
│       ├── project.json
│       │
│       ├── audio/
│       │   └── source.wav
│       │
│       ├── midi/
│       │   ├── melody.mid
│       │   ├── melody-clean.mid
│       │   └── melody-clean-transformed.mid
│       │
│       └── output/
│
├── go.mod
└── README.md
```

---

# Example Project

A project is created from a source audio file.

Example:

```text
1-02.PalletTownTheme.mp3
```

After processing:

```text
projects/
└── 1-02.PalletTownTheme/
    ├── project.json
    │
    ├── audio/
    │   └── source.wav
    │
    ├── midi/
    │   ├── melody.mid
    │   ├── melody-clean.mid
    │   └── melody-clean-transformed.mid
    │
    └── output/
```

---

# Audio Analysis

The `analyze` command extracts basic information from an audio file.

Example:

```bash
./remixforge analyze \
  "/home/zuhair/Music/1-02.PalletTownTheme.mp3"
```

Example output:

```json
{
  "version": "0.1.0",
  "source": {
    "file_name": "1-02.PalletTownTheme.mp3",
    "file_path": "/home/zuhair/Music/1-02.PalletTownTheme.mp3",
    "format": "mp3"
  },
  "audio": {
    "duration_seconds": 78.04,
    "bit_rate": 225803,
    "sample_rate": 44100,
    "channels": 2,
    "codec": "mp3"
  },
  "analyzed_at": "2026-07-21T05:55:01.114538422Z"
}
```

This creates a project representation containing the source file and audio metadata.

---

# Audio Preparation

Before musical analysis, the source audio is converted to a consistent format.

The current preparation format is:

```text
Format:      WAV
Sample rate: 44100 Hz
Channels:    2
Bit depth:   16-bit
```

Example output:

```text
projects/1-02.PalletTownTheme/audio/source.wav
```

The purpose of this step is to provide a predictable input format for audio analysis tools.

---

# Melody Extraction

RemixForge currently uses Basic Pitch for audio-to-MIDI transcription.

Example:

```bash
./remixforge extract melody \
  "projects/1-02.PalletTownTheme/audio/source.wav"
```

Output:

```text
projects/1-02.PalletTownTheme/midi/melody.mid
```

The generated MIDI contains the detected musical notes.

The current extraction process produces:

```text
Tracks:        2
Notes:         681
Lowest note:   G2
Highest note:  G6
Average pitch: 71.22
Duration ticks: 34100
```

---

# MIDI Inspection

The MIDI inspection system provides basic musical statistics.

Example:

```bash
./remixforge midi inspect \
  projects/1-02.PalletTownTheme/midi/melody.mid
```

Example output:

```text
MIDI Analysis
-------------
Tracks:        2
Notes:         681
Lowest note:   G2
Highest note:   G6
Average pitch: 71.22
Duration ticks: 34100
```

The current MIDI analysis includes:

* Number of tracks
* Number of notes
* Lowest note
* Highest note
* Average pitch
* Duration in MIDI ticks
* MIDI timing resolution

Timing resolution is important because it determines how MIDI ticks relate to musical time.

For example:

```text
220 ticks per quarter note
```

is different from:

```text
960 ticks per quarter note
```

---

# MIDI Cleaning

The `midi clean` command creates a cleaned version of the extracted MIDI.

Example:

```bash
./remixforge midi clean \
  projects/1-02.PalletTownTheme/midi/melody.mid
```

Output:

```text
projects/1-02.PalletTownTheme/midi/melody-clean.mid
```

The cleaning process is designed to:

* Remove unwanted MIDI data
* Normalize the note stream
* Rebuild the MIDI file
* Preserve the original musical timing

## Important Timing Issue

During development, we discovered a critical issue.

The original MIDI file used:

```text
220 ticks per quarter note
```

However, rebuilding the MIDI with:

```go
smf.New()
```

caused the output to use:

```text
960 ticks per quarter note
```

This changed how the MIDI was interpreted during playback and caused the music to play at the wrong speed.

The fix was to explicitly preserve the source MIDI timing format:

```go
output.TimeFormat = source.TimeFormat
```

The correct pipeline is:

```text
melody.mid
    │
    │ 220 PPQN
    ▼
midi clean
    │
    ▼
melody-clean.mid
    │
    │ 220 PPQN preserved
    ▼
midi transform
```

This was an important lesson: **MIDI timing resolution must be preserved when rebuilding files.**

---

# MIDI Transformation

The transform system currently supports musical transformations such as:

* Transposition
* Tempo changes

Example:

```bash
./remixforge midi transform \
  projects/1-02.PalletTownTheme/midi/melody-clean.mid \
  --tempo 70 \
  --transpose -12
```

This can:

```text
Original
    │
    ├── 120 BPM
    ├── Original pitch
    │
    ▼
Transformed
    │
    ├── 70 BPM
    └── One octave lower
```

The MIDI timing resolution is preserved during transformation.

---

# Tempo Transformation

MIDI tempo is stored as:

```text
microseconds per quarter note
```

For example:

```text
500000 microseconds
```

means:

```text
120 BPM
```

The formula is:

```text
BPM = 60,000,000 / microseconds_per_quarter_note
```

For example:

```text
60,000,000 / 857,143 ≈ 70 BPM
```

The transformed MIDI correctly writes tempo metadata.

---

# Transposition

Transposition changes the pitch of every note.

For example:

```text
Original:
G2

Transpose:
-12 semitones

Result:
G1
```

Example:

```bash
--transpose -12
```

This moves the music one octave down.

This is useful for:

* Lower, softer versions
* Lullaby arrangements
* Bass-heavy arrangements
* Instrument-specific ranges

---

# Current Working Workflow

The current workflow is:

## 1. Analyze the source

```bash
./remixforge analyze \
  "/home/zuhair/Music/1-02.PalletTownTheme.mp3"
```

## 2. Prepare the audio

```bash
./remixforge prepare \
  "/home/zuhair/Music/1-02.PalletTownTheme.mp3"
```

This creates:

```text
projects/1-02.PalletTownTheme/audio/source.wav
```

## 3. Extract the melody

```bash
./remixforge extract melody \
  projects/1-02.PalletTownTheme/audio/source.wav
```

This creates:

```text
projects/1-02.PalletTownTheme/midi/melody.mid
```

## 4. Inspect the MIDI

```bash
./remixforge midi inspect \
  projects/1-02.PalletTownTheme/midi/melody.mid
```

## 5. Clean the MIDI

```bash
./remixforge midi clean \
  projects/1-02.PalletTownTheme/midi/melody.mid
```

This creates:

```text
projects/1-02.PalletTownTheme/midi/melody-clean.mid
```

## 6. Transform the melody

```bash
./remixforge midi transform \
  projects/1-02.PalletTownTheme/midi/melody-clean.mid \
  --tempo 70 \
  --transpose -12
```

## 7. Render the MIDI

The transformed MIDI can then be rendered to WAV using a MIDI synthesizer and SoundFont.

---

# The Next Major Goal: Generate Covers

The current system transforms a melody.

The next stage is to generate actual musical arrangements.

Instead of:

```text
Original Music
      │
      ▼
One MIDI Melody
      │
      ▼
Tempo / Pitch Change
```

we want:

```text
Original Music
      │
      ▼
Extract Melody
      │
      ▼
Analyze Musical Structure
      │
      ▼
Generate Arrangement
      │
      ├── Piano
      ├── Saxophone
      ├── Guitar
      ├── Bass
      ├── Strings
      └── Drums
      │
      ▼
Multi-track MIDI
      │
      ▼
SoundFont Rendering
      │
      ▼
New Cover
```

For example:

```bash
./remixforge arrange \
  melody-clean.mid \
  --style jazz
```

Could generate:

```text
Track 1: Saxophone  → Main melody
Track 2: Piano      → Chords
Track 3: Bass       → Bass line
Track 4: Drums      → Rhythm
```

A different arrangement:

```bash
./remixforge arrange \
  melody-clean.mid \
  --style acoustic
```

Could generate:

```text
Track 1: Acoustic Guitar → Melody
Track 2: Piano           → Harmony
Track 3: Bass            → Bass
Track 4: Strings         → Background
```

And:

```bash
./remixforge arrange \
  melody-clean.mid \
  --style lullaby
```

Could generate:

```text
Track 1: Soft Piano
Track 2: Music Box
Track 3: Soft Strings
```

---

# Planned Arrangement Engine

The future arrangement engine will be based on musical roles:

```text
Melody
  │
  ├── Lead
  │
  ├── Harmony
  │
  ├── Chords
  │
  ├── Bass
  │
  ├── Countermelody
  │
  └── Rhythm
```

The melody can then be assigned to different instruments.

For example:

```text
Jazz:

Lead       → Tenor Saxophone
Chords     → Piano
Bass       → Acoustic Bass
Rhythm     → Jazz Drums
```

```text
Acoustic:

Lead       → Acoustic Guitar
Chords     → Piano
Bass       → Acoustic Bass
Background → Strings
```

```text
Lullaby:

Lead       → Soft Piano
Harmony    → Music Box
Background → Strings
```

---

# Planned Chord Generation

One of the most important future features is automatic chord generation.

The planned process is:

```text
Extracted Melody
      │
      ▼
Analyze Notes
      │
      ▼
Detect Key
      │
      ▼
Generate Chord Candidates
      │
      ▼
Choose Chord Progression
      │
      ▼
Generate Piano/Guitar Chords
```

For example:

```text
Key: G Major
```

Possible diatonic chords:

```text
I       G Major
ii      A Minor
iii     B Minor
IV      C Major
V       D Major
vi      E Minor
vii°    F# Diminished
```

A simple progression could be:

```text
G → D → Em → C
```

The generated chords can then be played by:

```text
Piano
Guitar
Strings
Organ
```

while the original melody can be assigned to:

```text
Saxophone
Flute
Trumpet
Violin
Piano
```

---

# Long-Term Vision

RemixForge should eventually become a personal music transformation pipeline:

```text
Game Music
    │
    ▼
Audio Analysis
    │
    ▼
Melody Extraction
    │
    ▼
Musical Analysis
    │
    ├── Key
    ├── Tempo
    ├── Melody
    ├── Chords
    └── Structure
    │
    ▼
Arrangement Engine
    │
    ├── Jazz
    ├── Lullaby
    ├── Lo-fi
    ├── Acoustic
    ├── Orchestral
    ├── Rock
    └── Retro
    │
    ▼
Multi-track MIDI
    │
    ▼
Virtual Instruments
    │
    ▼
Final Audio
```

The end goal is to take music that is meaningful to you and create personal versions for different situations:

```text
Morning commute
    → Jazz / Lo-fi

Working
    → Focus / Ambient

Relaxing
    → Piano / Acoustic

Kids sleeping
    → Lullaby / Soft Piano

Nostalgia
    → Retro / Orchestral
```

---

# Current Status

## Completed

* [x] Go CLI project
* [x] Project creation
* [x] Audio analysis
* [x] Audio preparation
* [x] MP3 to WAV conversion
* [x] Melody extraction using Basic Pitch
* [x] MIDI inspection
* [x] Note-level MIDI analysis
* [x] MIDI statistics
* [x] MIDI cleaning
* [x] MIDI timing preservation
* [x] MIDI transposition
* [x] MIDI tempo transformation
* [x] MIDI rendering workflow

## In Progress

* [ ] Arrangement engine
* [ ] Chord generation
* [ ] Multi-track MIDI generation
* [ ] Instrument assignment
* [ ] Style profiles
* [ ] Arrangement presets

## Planned

* [ ] Jazz arrangements
* [ ] Acoustic arrangements
* [ ] Lullaby arrangements
* [ ] Lo-fi arrangements
* [ ] Orchestral arrangements
* [ ] Rock arrangements
* [ ] Automatic key detection
* [ ] Automatic chord progression generation
* [ ] Countermelody generation
* [ ] Humanization
* [ ] Dynamic velocity generation
* [ ] Audio effects
* [ ] Custom arrangement configuration

---

# Philosophy

RemixForge is being developed as a personal tool first.

The goal is not to automatically reproduce a song perfectly.

The goal is to:

> Take music you enjoy and reinterpret it in a completely different musical style.

The most important principle is to preserve the recognizable musical identity of the original while changing the arrangement, instrumentation, mood, and sound.
