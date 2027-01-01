package tutorial_test

import (
	"bytes"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

var update = flag.Bool("update", false, "update golden files in testdata/")

// Each entry matches the documented invocation in the Makefile.
var lessons = []struct {
	name string
	args []string
}{
	{"01-setup-and-parsing", nil},
	{"02-parsing-directories", nil},
	{"03-walking-and-inspecting", nil},
	{"04-printing-and-formatting", nil},
	{"05-building-from-scratch", nil},
	{"06-modifying-existing-ast", nil},
	{"07-comments-and-comment-map", nil},
	{"08-ast-objects-and-scopes", nil},
	{"09-combined-tool-rename", []string{"examples/input.go", "debug", "verbose"}},
	{"10-combined-tool-deadcode", []string{"examples/multi"}},
	{"11-combined-tool-codegen", []string{"examples/input.go", "Circle"}},
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot determine test file location")
	}
	return filepath.Dir(file)
}

func TestLessons(t *testing.T) {
	root := repoRoot(t)
	// The lessons run in subprocesses, whose file access is invisible to Go's
	// test cache. Read their inputs here so edits to lessons/ or examples/
	// invalidate cached test results.
	for _, dir := range []string{"lessons", "examples"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			_, err = os.ReadFile(path)
			return err
		})
		if err != nil {
			t.Fatalf("read inputs: %v", err)
		}
	}

	goBin := filepath.Join(runtime.GOROOT(), "bin", "go")
	if _, err := os.Stat(goBin); err != nil {
		goBin = "go"
	}

	for _, lesson := range lessons {
		lesson := lesson
		t.Run(lesson.name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), lesson.name)

			build := exec.Command(goBin, "build", "-o", bin, "./lessons/"+lesson.name)
			build.Dir = root
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("build failed: %v\n%s", err, out)
			}

			cmd := exec.Command(bin, lesson.args...)
			cmd.Dir = root
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("run failed: %v\nstderr:\n%s", err, stderr.String())
			}
			if stderr.Len() != 0 {
				t.Fatalf("unexpected stderr:\n%s", stderr.String())
			}

			goldenPath := filepath.Join(root, "testdata", lesson.name+".golden")
			if *update {
				if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(goldenPath, stdout.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("read golden: %v (run `go test ./... -update` to create it)", err)
			}
			if stdout.String() != string(want) {
				t.Fatalf("output mismatch for %s\n--- want ---\n%s\n--- got ---\n%s",
					lesson.name, want, stdout.String())
			}
		})
	}
}
