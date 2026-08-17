package pogreb

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/akrylysov/pogreb/fs"
)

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
