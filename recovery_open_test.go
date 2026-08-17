package pogreb

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/akrylysov/pogreb/fs"
)

var errInjectedIndexOpen = errors.New("injected index open failure")

type failIndexOpenFS struct {
	fs.FileSystem
}

func (f *failIndexOpenFS) OpenFile(name string, flag int, perm os.FileMode) (fs.File, error) {
	if filepath.Base(name) == indexMainName {
		return nil, errInjectedIndexOpen
	}
	return f.FileSystem.OpenFile(name, flag, perm)
}

func TestRecoveryReadMissingMetadataDoesNotCreateFiles(t *testing.T) {
	metadataFiles := []string{
		dbMetaName,
		indexMetaName,
		segmentMetaName(7, 11),
	}

	for _, name := range metadataFiles {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), name)
			var metadata interface{}
			switch name {
			case dbMetaName:
				metadata = &dbMeta{}
			case indexMetaName:
				metadata = &indexMeta{}
			default:
				metadata = &segmentMeta{}
			}

			if err := readGobFile(fs.OS, path, metadata); err == nil {
				t.Fatal("reading missing recovery metadata unexpectedly succeeded")
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("reading missing recovery metadata created %q: %v", path, err)
			}
		})
	}
}

func TestRecoveryKeepsLockAfterOpenFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "db")
	fileSystem := &failIndexOpenFS{FileSystem: fs.Mem}

	if _, err := Open(path, &Options{FileSystem: fileSystem}); !errors.Is(err, errInjectedIndexOpen) {
		t.Fatalf("Open() error = %v, want %v", err, errInjectedIndexOpen)
	}

	lockPath := filepath.Join(path, lockName)
	if _, err := fileSystem.Stat(lockPath); err != nil {
		t.Fatalf("failed recovery removed crash lock %q: %v", lockPath, err)
	}
	if err := fileSystem.Remove(lockPath); err != nil {
		t.Fatalf("remove recovery lock: %v", err)
	}
}
