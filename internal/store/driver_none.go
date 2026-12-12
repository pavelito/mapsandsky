//go:build nodriver

package store

// Built with -tags nodriver the package compiles without the SQLite driver,
// for environments that cannot fetch modules. Open will fail at runtime.
const driverName = "sqlite"
