package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func snapshotNames(t *testing.T, app *App) []string {
	t.Helper()
	entries, _ := os.ReadDir(pathsFor(app.serverRoot(storedServer(app, "hy"))).Snapshots())
	var names []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "snapshot-") {
			names = append(names, e.Name())
		}
	}
	return names
}

func TestStartingWithAStagedHytaleUpdateSnapshotsTheWorldFirst(t *testing.T) {
	for _, staging := range []string{"updater/staging", "Server/updater/staging"} {
		t.Run(staging, func(t *testing.T) {
			app, _, game := installedHytale(t)
			writeFile(t, filepath.Join(game, "start.sh"), `DEFAULT_ARGS="--assets ../Assets.zip"`)
			writeFile(t, filepath.Join(game, filepath.FromSlash(staging), "Server", "HytaleServer.jar"), "new jar")
			if _, err := (HytaleAdapter{}).PrepareLaunch(app, storedServer(app, "hy")); err != nil {
				t.Fatal(err)
			}
			if got := snapshotNames(t, app); len(got) != 1 {
				t.Fatalf("snapshots = %v, want one", got)
			}
		})
	}
}

func TestStartingWithoutAStagedHytaleUpdateTakesNoSnapshot(t *testing.T) {
	app, _, game := installedHytale(t)
	writeFile(t, filepath.Join(game, "start.sh"), `DEFAULT_ARGS="--assets ../Assets.zip"`)
	// An empty staging folder is what start.sh leaves behind after applying.
	if err := os.MkdirAll(filepath.Join(game, "updater", "staging"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := (HytaleAdapter{}).PrepareLaunch(app, storedServer(app, "hy")); err != nil {
		t.Fatal(err)
	}
	if got := snapshotNames(t, app); len(got) != 0 {
		t.Fatalf("snapshots = %v, want none", got)
	}
}
