// Package config resolves runtime settings from environment variables with
// defaults suited to a single-user Mac mini.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Config holds paths and tool locations. All media lives under Root.
type Config struct {
	Root  string // media root, default ~/MapsAndSky
	Album string // Photos album that acts as the submission trigger

	OsxphotosBin string
	FFmpegBin    string
	FFprobeBin   string
	SipsBin      string

	// ExportFlags are passed to `osxphotos export` after --uuid arguments.
	ExportFlags []string

	VideoEncoder string // h264_videotoolbox on macOS, libx264 elsewhere
	ExportBatch  int    // UUIDs per osxphotos export call
}

// DefaultExportFlags download iCloud originals through PhotoKit, export the
// edited rendition when one exists, skip the video half of Live Photos and
// name files by Photos UUID so they can be matched back to their records.
var DefaultExportFlags = []string{
	"--download-missing",
	"--use-photokit",
	"--skip-original-if-edited",
	"--skip-live",
	"--filename", "{uuid}",
}

// Load reads MAS_* environment variables.
func Load() (Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Config{}, fmt.Errorf("home dir: %w", err)
	}
	enc := "libx264"
	if runtime.GOOS == "darwin" {
		enc = "h264_videotoolbox"
	}
	c := Config{
		Root:         env("MAS_ROOT", filepath.Join(home, "MapsAndSky")),
		Album:        env("MAS_ALBUM", "Maps & Sky"),
		OsxphotosBin: env("MAS_OSXPHOTOS", "osxphotos"),
		FFmpegBin:    env("MAS_FFMPEG", "ffmpeg"),
		FFprobeBin:   env("MAS_FFPROBE", "ffprobe"),
		SipsBin:      env("MAS_SIPS", "sips"),
		ExportFlags:  DefaultExportFlags,
		VideoEncoder: env("MAS_VIDEO_ENCODER", enc),
		ExportBatch:  25,
	}
	if v := os.Getenv("MAS_OSXPHOTOS_EXPORT_FLAGS"); v != "" {
		c.ExportFlags = strings.Fields(v)
	}
	if strings.HasPrefix(c.Root, "~/") {
		c.Root = filepath.Join(home, c.Root[2:])
	}
	return c, nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func (c Config) DBPath() string       { return filepath.Join(c.Root, "mas.db") }
func (c Config) OriginalsDir() string { return filepath.Join(c.Root, "originals") }
func (c Config) ProxiesDir() string   { return filepath.Join(c.Root, "proxies") }
func (c Config) StagingDir() string   { return filepath.Join(c.Root, "staging") }

// Abs turns a path stored relative to Root into an absolute path.
func (c Config) Abs(rel string) string { return filepath.Join(c.Root, rel) }

// Rel turns an absolute path under Root into the relative form stored in the DB.
func (c Config) Rel(abs string) (string, error) { return filepath.Rel(c.Root, abs) }

// EnsureDirs creates the media tree.
func (c Config) EnsureDirs() error {
	for _, d := range []string{c.Root, c.OriginalsDir(), c.ProxiesDir(), c.StagingDir()} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}
