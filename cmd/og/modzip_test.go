package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	modzip "golang.org/x/mod/zip"
)

// Builds that resolve Oganesson by version, not from a checkout, compile the
// module zip the Go proxy serves: the slim runtime of og build -o, native
// modules, and ejected modules. That zip is made from the committed files, and
// golang.org/x/mod/zip leaves some of them out: anything below a directory
// named vendor, nested modules (a directory with its own go.mod), and files
// with invalid names. A file a package embeds must survive, or the module does
// not compile (a //go:embed pattern that matches nothing) or, for a pattern
// over a directory, loses files at run time. This test applies the zip rules to
// the tracked files and checks every embedded file against the result.
func TestModuleZipKeepsEmbeddedFiles(t *testing.T) {
	root, err := filepath.EvalSymlinks(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached").Output()
	if err != nil {
		t.Skipf("not a git checkout (%v)", err)
	}
	tracked := map[string]bool{}
	var files []modzip.File
	for _, p := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		// Deleted in the working tree but still in the index: not in the
		// next commit either.
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(p))); err != nil {
			continue
		}
		tracked[p] = true
		files = append(files, zipFile{root: root, path: p})
	}
	checked, _ := modzip.CheckFiles(files)
	if checked.SizeError != nil {
		t.Errorf("the module zip is too large: %v", checked.SizeError)
	}
	valid := map[string]bool{}
	for _, p := range checked.Valid {
		valid[p] = true
	}
	why := map[string]error{}
	for _, fe := range append(checked.Omitted, checked.Invalid...) {
		why[fe.Path] = fe.Err
	}

	embedded := embeddedFiles(t, root)
	if len(embedded) == 0 {
		t.Fatal("go list reported no embedded files; the check would pass vacuously")
	}
	var lost []string
	for _, f := range embedded {
		switch {
		case valid[f]:
		case !tracked[f]:
			lost = append(lost, f+": not tracked by git")
		case why[f] != nil:
			lost = append(lost, f+": "+why[f].Error())
		default:
			lost = append(lost, f+": not in the module zip")
		}
	}
	if len(lost) > 0 {
		const max = 20
		n, more := len(lost), ""
		if n > max {
			more = "\n  ..."
			lost = lost[:max]
		}
		t.Errorf("%d embedded file(s) would be missing from the module zip:\n  %s%s", n, strings.Join(lost, "\n  "), more)
	}
}

// embeddedFiles lists, module-relative and slash-separated, every file a
// package of the main module embeds, as go list resolves the patterns.
func embeddedFiles(t *testing.T, root string) []string {
	t.Helper()
	cmd := exec.Command("go", "list", "-e", "-tags", "nodynamic", "-json=ImportPath,Dir,EmbedFiles,TestEmbedFiles,XTestEmbedFiles", "./...")
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, stderr.String())
	}
	var all []string
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var pkg struct {
			ImportPath, Dir                             string
			EmbedFiles, TestEmbedFiles, XTestEmbedFiles []string
		}
		if err := dec.Decode(&pkg); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		dir, err := filepath.EvalSymlinks(pkg.Dir)
		if err != nil {
			t.Fatal(err)
		}
		rel, err := filepath.Rel(root, dir)
		if err != nil || strings.HasPrefix(rel, "..") {
			t.Fatalf("package %s is outside the module root: %s", pkg.ImportPath, pkg.Dir)
		}
		// Test embeds stay in the zip too: go test of a dependency needs them.
		for _, f := range append(append(pkg.EmbedFiles, pkg.TestEmbedFiles...), pkg.XTestEmbedFiles...) {
			all = append(all, path.Join(filepath.ToSlash(rel), f))
		}
	}
	sort.Strings(all)
	return all
}

// zipFile is a working-tree file as golang.org/x/mod/zip sees it.
type zipFile struct{ root, path string }

func (f zipFile) Path() string { return f.path }

func (f zipFile) Lstat() (os.FileInfo, error) {
	return os.Lstat(filepath.Join(f.root, filepath.FromSlash(f.path)))
}

func (f zipFile) Open() (io.ReadCloser, error) {
	return os.Open(filepath.Join(f.root, filepath.FromSlash(f.path)))
}
