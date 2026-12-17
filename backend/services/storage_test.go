package services

import (
	"os"
	"path/filepath"
	"testing"
)

// A path part taken from a URL can hold "../" once the router has decoded
// %2f. FindFile must refuse it instead of resolving outside the storage root.
func TestFindFileStaysInsideStorageRoot(t *testing.T) {
	root := t.TempDir()
	uploads := filepath.Join(root, "uploads")
	dataDir := filepath.Join(root, "data")
	storage := NewStorageService(StorageConfig{UploadsDir: uploads, DataDir: dataDir})

	if err := os.MkdirAll(filepath.Join(uploads, "col", "rec"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(uploads, "col", "rec", "a_thumb.jpg"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dataDir, "secret_thumb"), []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, found := storage.FindFile("col", "rec", "a_thumb.jpg"); !found {
		t.Fatal("a stored file should be found")
	}

	escapes := [][3]string{
		{"col", "rec", "_thumb/../../../../data/secret_thumb"},
		{"col", "rec", "../../../data/secret_thumb"},
		{"col", "..", "../data/secret_thumb"},
		{"../data", ".", "secret_thumb"},
		{"col", "rec", `..\..\data\secret_thumb`},
		{"col", "rec", ".."},
		{"col", "rec", ""},
	}
	for _, parts := range escapes {
		if path, found := storage.FindFile(parts[0], parts[1], parts[2]); found {
			t.Errorf("FindFile(%q, %q, %q) resolved to %s", parts[0], parts[1], parts[2], path)
		}
	}
	if path, found := storage.FindFileDir("..", "data"); found {
		t.Errorf("FindFileDir escaped the storage root: %s", path)
	}
}
