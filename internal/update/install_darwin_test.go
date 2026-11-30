package update

import (
	"os"
	"path/filepath"
	"testing"
)

// Opt in with the real, ad-hoc or Developer ID signed distribution ZIP.
func TestMacPackagedUpdate(t *testing.T) {
	zipPath := os.Getenv("APLITE_TEST_MAC_RELEASE_ZIP")
	if zipPath == "" {
		t.Skip("set APLITE_TEST_MAC_RELEASE_ZIP to the packaged app ZIP")
	}
	archive, err := os.ReadFile(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	bundle := filepath.Join(t.TempDir(), "My AP Lite.app")
	if err = os.Mkdir(bundle, 0755); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(bundle, "old-build-marker")
	if err = os.WriteFile(sentinel, []byte("previous version"), 0600); err != nil {
		t.Fatal(err)
	}
	old := Version
	Version = "1.0.0"
	defer func() { Version = old }()
	putStaged(t, cache, "2.0.0", archive)
	archive[0] ^= 0xff
	if err = os.WriteFile(filepath.Join(cache, "update.zip"), archive, 0600); err != nil {
		t.Fatal(err)
	}
	if err = install(cache, bundle); err == nil {
		t.Fatal("modified update replaced bundle")
	}
	if _, err = os.Stat(sentinel); err != nil {
		t.Fatal("old copy lost on failure:", err)
	}
	archive[0] ^= 0xff
	if err = os.WriteFile(filepath.Join(cache, "update.zip"), archive, 0600); err != nil {
		t.Fatal(err)
	}
	if err = install(cache, bundle); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(bundle, "Contents", "MacOS", "APLite")); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(sentinel); !os.IsNotExist(err) {
		t.Fatal("previous version was not replaced")
	}
}
