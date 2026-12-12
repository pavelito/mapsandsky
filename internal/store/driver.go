//go:build !nodriver

package store

// modernc.org/sqlite is pure Go: no cgo, so `go build` works without Xcode
// command-line tools and cross-compiles cleanly.
import _ "modernc.org/sqlite"

const driverName = "sqlite"
