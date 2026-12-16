package main

import (
	"os"
	"path/filepath"
)

// The Hytale server downloads an update into updater/staging and start.sh
// copies it into place the next time it launches. Some updates migrate world
// data in a way older servers cannot read (Update 8 moves global event state
// to universe/resources/GlobalWorldEvents.json), so going back needs a copy
// of the world from before the first boot on the new version.
//
// "/update apply" on a running server takes the server's own update backup
// before it restarts, but a server that is stopped with an update staged and
// started later does not, so Realmkeeper snapshots it before that launch.

// hytaleStagedUpdate reports whether an update is waiting in updater/staging.
func hytaleStagedUpdate(root string) bool {
	game := pathsFor(root).Game()
	for _, dir := range []string{
		filepath.Join(game, "updater", "staging"),
		filepath.Join(game, "Server", "updater", "staging"),
	} {
		if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
			return true
		}
	}
	return false
}

// snapshotBeforeHytaleUpdate takes a snapshot of a stopped Hytale server that
// has an update staged. A failed snapshot is logged, not fatal: the update
// files are already downloaded and start.sh will apply them either way.
func (a *App) snapshotBeforeHytaleUpdate(s ServerSettings) {
	root := a.serverRoot(s)
	if !hytaleStagedUpdate(root) {
		return
	}
	m, _, err := a.serverByID(s.ID)
	if err != nil || m.IsRunning() {
		return
	}
	if !fileExists(filepath.Join(pathsFor(root).Game(), "Server", "universe")) {
		return // nothing to protect yet
	}
	m.appendLog("controller", "A Hytale update is staged and will be applied on this start; taking a snapshot first")
	name, _, err := a.createSnapshot(m, s)
	if err != nil {
		m.appendLog("controller", "Warning: the pre-update snapshot failed ("+err.Error()+"); the update will still be applied")
		return
	}
	m.appendLog("controller", "Pre-update snapshot saved as "+name+"; restore it from Backups to go back to the previous version")
}
