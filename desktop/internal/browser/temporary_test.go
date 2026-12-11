package browser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTemporaryRecoveryOnlyRemovesInactiveSessions(t *testing.T) {
	data := t.TempDir()
	root := filepath.Join(data, "temporary-profiles")
	for _, name := range []string{"temp-1", "temp-2", "temp-3", "unknown", "discard-4"} {
		if err := os.MkdirAll(filepath.Join(root, name, "browser"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"temp-1", "temp-2"} {
		if err := os.WriteFile(filepath.Join(root, name, ".ready"), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	release := holdBrowserSingleton(t, filepath.Join(root, "temp-2", "browser"))
	defer release()
	m := New("", nil)
	defer m.Shutdown()
	if err := m.InitTemporaryProfiles(data); err != nil {
		t.Fatal(err)
	}
	second := New("", nil)
	defer second.Shutdown()
	if err := second.InitTemporaryProfiles(data); err == nil {
		t.Fatal("another instance can sweep an active manager's directories")
	}
	for _, name := range []string{"temp-1", "discard-4"} {
		if _, err := os.Lstat(filepath.Join(root, name)); !os.IsNotExist(err) {
			t.Fatalf("inactive directory %s was not cleaned: %v", name, err)
		}
	}
	for _, name := range []string{"temp-2", "temp-3", "unknown"} {
		if _, err := os.Stat(filepath.Join(root, name, "browser")); err != nil {
			t.Fatalf("active, unconfirmed, or unrelated directory %s was removed: %v", name, err)
		}
	}
	release()
	m.Shutdown()
	if err := second.InitTemporaryProfiles(data); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(root, "temp-2")); !os.IsNotExist(err) {
		t.Fatalf("formerly active directory was not cleaned: %v", err)
	}
}
