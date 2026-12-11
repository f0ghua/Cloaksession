package browser

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// InitTemporaryProfiles reserves the disposable root for this app instance and
// removes sessions left behind by an earlier instance, if no browser owns them.
func (m *Manager) InitTemporaryProfiles(dataDir string) error {
	root := filepath.Join(dataDir, "temporary-profiles")
	if err := os.Mkdir(root, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	if err := realDirectory(root); err != nil {
		return err
	}
	lock, err := openTemporaryRootLock(filepath.Join(root, ".owner"))
	if err != nil {
		return fmt.Errorf("cannot reserve temporary profiles: %w", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		_ = lock.Close()
		return err
	}
	m.temporaryRoot, m.temporaryLock = root, lock
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		var err error
		switch {
		case temporaryName(entry.Name(), "discard-"):
			err = os.RemoveAll(dir)
		case temporaryName(entry.Name(), "temp-"):
			// shortcut: keep pre-ready directories if Chromium might still be
			// acquiring its lock, until startup ownership is tracked separately.
			_, browserErr := os.Lstat(filepath.Join(dir, "browser"))
			if ready, statErr := os.Lstat(filepath.Join(dir, ".ready")); (statErr == nil && ready.Mode().IsRegular()) || errors.Is(browserErr, os.ErrNotExist) {
				err = discardTemporary(dir)
			}
		}
		if err != nil {
			log.Printf("temporary profile cleanup: %v", err)
		}
	}
	return nil
}

func temporaryName(name, prefix string) bool {
	suffix, ok := strings.CutPrefix(name, prefix)
	return ok && len(suffix) > 0 && strings.Trim(suffix, "0123456789") == ""
}

func realDirectory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("not a real directory: %s", path)
	}
	return nil
}

func discardTemporary(dir string) error {
	if err := realDirectory(dir); err != nil {
		return err
	}
	data := filepath.Join(dir, "browser")
	if err := realDirectory(data); err == nil {
		if err := checkTemporarySingleton(data); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// Keep an interrupted RemoveAll distinguishable from an interrupted launch.
	trash := filepath.Join(filepath.Dir(dir), "discard-"+strings.TrimPrefix(filepath.Base(dir), "temp-"))
	if err := os.Rename(dir, trash); err != nil {
		return err
	}
	return os.RemoveAll(trash)
}

// LaunchTemporary uses a configuration snapshot, never a copy of browser data.
func (m *Manager) LaunchTemporary(profile, settings map[string]any) (map[string]any, error) {
	m.operations.Lock()
	defer m.operations.Unlock()
	if err := m.ctx.Err(); err != nil {
		return nil, err
	}
	if m.temporaryLock == nil {
		return nil, errors.New("temporary profile storage is unavailable")
	}
	dir, err := os.MkdirTemp(m.temporaryRoot, "temp-")
	if err != nil {
		return nil, err
	}
	profile = clone(profile)
	profile["fingerprintProfileId"] = profile["id"]
	profile["id"] = "temporary:" + filepath.Base(dir)
	profile["name"] = str(profile, "name") + " (temporary)"
	profile["dataDir"] = filepath.Join(dir, "browser")
	profile["lastOpenedAt"] = nil
	result, err := m.launch(profile, settings, "", dir)
	if err != nil {
		return nil, errors.Join(err, discardTemporary(dir))
	}
	return result, nil
}

// TemporaryProfiles returns read-only snapshots; none are written to SQLite.
func (m *Manager) TemporaryProfiles() []map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var profiles []map[string]any
	for _, h := range m.profiles {
		if h.temporaryDir != "" {
			profiles = append(profiles, h.profile)
		}
	}
	return profiles
}
