//go:build !bundle

package music

import "io/fs"

// Tracks is nil when built without the bundle tag (no embedded music).
var Tracks fs.FS
