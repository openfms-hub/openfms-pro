package runtime

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestSimulatorControlPlaneDependencyBoundary(t *testing.T) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate boundary test source")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(currentFile), "..", "..", ".."))
	roots := []string{
		filepath.Join(repoRoot, "cmd", "simulator-console"),
		filepath.Join(repoRoot, "internal", "simulator"),
	}
	banned := []string{
		"database/sql",
		"github.com/jackc/pgx",
		"github.com/openfms-hub/open-fms/internal/api",
		"github.com/openfms-hub/open-fms/internal/repository",
		"github.com/openfms-hub/open-fms/internal/service",
		"github.com/redis/go-redis",
	}

	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, spec := range file.Imports {
				importPath, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				for _, prefix := range banned {
					if importPath == prefix || strings.HasPrefix(importPath, prefix+"/") {
						t.Errorf("simulator control plane must not import %q: %s", importPath, path)
					}
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("scan simulator dependencies under %s: %v", root, err)
		}
	}
}
