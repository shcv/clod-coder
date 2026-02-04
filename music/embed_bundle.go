//go:build bundle

package music

import (
	"embed"
	"io/fs"
)

//go:embed *.mp3
var tracks embed.FS

// Tracks provides access to the embedded mp3 files.
var Tracks fs.FS = tracks
