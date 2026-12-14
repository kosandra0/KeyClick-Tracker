//go:build windows

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeBackupAt(t *testing.T, name string, keys uint64, at time.Time) {
	t.Helper()
	b, _ := json.Marshal(&Store{Version: storeVersion, Buckets: map[string]*HourBucket{"2026-12-01T10": {Keys: map[string]uint64{"KeyA": keys}}}})
	p := filepath.Join(backupDir(), name)
	if err := os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, at, at); err != nil {
		t.Fatal(err)
	}
}

// v2.6.1: a data file full of zero bytes must be replaced by the newest backup, not by the one
// whose name sorts last.
func TestDamagedFileRestoresNewestBackup(t *testing.T) {
	setupTestStore(t)
	t.Setenv("KEYCLICK_DATA_DIR", dataDir)
	writeBackupAt(t, "activity-pre-KeyClickTracker-20261114-033712.json", 5, time.Now().Add(-30*24*time.Hour))
	writeBackupAt(t, "activity-daily-2026-12-10.json", 500, time.Now().Add(-time.Hour))
	if err := os.WriteFile(dataPath, make([]byte, 4096), 0600); err != nil {
		t.Fatal(err)
	}
	loadStore()
	t.Cleanup(func() { // loadStore opens a log file in the temporary folder
		if f, ok := logger.Writer().(*os.File); ok {
			_ = f.Close()
		}
	})
	if got := store.Buckets["2026-12-01T10"].Keys["KeyA"]; got != 500 {
		t.Fatalf("restored %d keys, want 500 from the newest backup", got)
	}
	var onDisk Store
	b, err := os.ReadFile(dataPath)
	if err != nil || json.Unmarshal(b, &onDisk) != nil || onDisk.Buckets == nil {
		t.Fatal("the damaged data file was not replaced on disk")
	}
}

// v2.6.1: the logo is re-applied to a new program file once, never in a loop.
func TestIconAttemptIsMadeOnce(t *testing.T) {
	p := filepath.Join(t.TempDir(), "exe-icon-tried.txt")
	first := exeIconMarker{"01_Copper_Bronze.png", 100, 200}
	if !noteIconAttempt(p, first) {
		t.Fatal("the first attempt was refused")
	}
	if noteIconAttempt(p, first) {
		t.Fatal("the same attempt was allowed twice")
	}
	if !noteIconAttempt(p, exeIconMarker{"01_Copper_Bronze.png", 101, 300}) {
		t.Fatal("a new program file was refused")
	}
}
