// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// goPackages lists every folder with a tracked Go file, as "./a/b",
// and the in-module folders each one imports. Build lines are ignored,
// so every platform's imports count: a larger scope, never a smaller
// one. Test files count too, because a test that imports a changed
// package must run again.
func goPackages(root string) ([]string, map[string][]string, error) {
	mod, err := goModulePath(root)
	if err != nil {
		return nil, nil, err
	}
	out, err := git(root, "-c", "core.quotePath=false", "ls-files",
		"-z", "--", "*.go")
	if err != nil {
		return nil, nil, err
	}
	imports := map[string][]string{}
	for _, rel := range strings.Split(out, "\x00") {
		if !strings.HasSuffix(rel, ".go") {
			continue
		}
		dir := "./" + path.Dir(rel)
		if path.Dir(rel) == "." {
			dir = "."
		}
		if skippedDir(dir) {
			continue
		}
		if !safePackageDir(dir) {
			return nil, nil, fmt.Errorf("package folder %s has a "+
				"character the heavy run cannot pass safely; rename it "+
				"with letters, digits, '.', '_', '-', and '/'",
				showPath(dir))
		}
		deps, err := fileImports(root, rel, mod)
		if err != nil {
			return nil, nil, err
		}
		imports[dir] = append(imports[dir], deps...)
	}
	dirs := make([]string, 0, len(imports))
	for d := range imports {
		dirs = append(dirs, d)
	}
	slices.Sort(dirs)
	return dirs, imports, nil
}

// fileImports returns the in-module folders one Go file imports.
// A file over the size limit is refused before parsing, so a large
// or deeply nested file cannot exhaust memory (spec 00 §3.4).
func fileImports(root, rel, mod string) ([]string, error) {
	abs := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("cannot read the imports of %s: %v",
			showPath(rel), err)
	}
	if limit := sizeLimit(rel); info.Size() > limit {
		return nil, fmt.Errorf("cannot read the imports of %s: "+
			"file is %d bytes; limit is %d bytes",
			showPath(rel), info.Size(), limit)
	}
	f, err := parser.ParseFile(token.NewFileSet(), abs, nil,
		parser.ImportsOnly)
	if err != nil {
		return nil, fmt.Errorf("cannot read the imports of %s: %v",
			showPath(rel), err)
	}
	var deps []string
	for _, im := range f.Imports {
		p, err := strconv.Unquote(im.Path.Value)
		if err != nil {
			return nil, fmt.Errorf("cannot read the import %s of %s",
				showPath(im.Path.Value), showPath(rel))
		}
		if p == mod {
			deps = append(deps, ".")
		} else if rest, ok := strings.CutPrefix(p, mod+"/"); ok {
			deps = append(deps, "./"+rest)
		}
	}
	return deps, nil
}

// skippedDir reports a folder the Go tools never build as a package:
// testdata, vendor, and any segment that starts with "." or "_".
func skippedDir(d string) bool {
	if d == "." {
		return false
	}
	for _, seg := range strings.Split(strings.TrimPrefix(d, "./"), "/") {
		if seg == "testdata" || seg == "vendor" ||
			strings.HasPrefix(seg, ".") || strings.HasPrefix(seg, "_") {
			return true
		}
	}
	return false
}

// safePackageDir reports a folder the workflow may pass to go test as
// one word: letters, digits, '.', '_', '-', and '/'. Every folder
// starts with "./" or is ".", so none can read as an option.
func safePackageDir(d string) bool {
	if d == "" {
		return false
	}
	for _, c := range d {
		ok := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
			c >= '0' && c <= '9' || strings.ContainsRune("._-/", c)
		if !ok {
			return false
		}
	}
	return true
}

// GoTestsIn keeps the expected tests whose package is one of dirs, the
// package folders a heavy run tests ("./a/b" or ".").
func GoTestsIn(root string, want, dirs []string) ([]string, error) {
	mod, err := goModulePath(root)
	if err != nil {
		return nil, err
	}
	keep := map[string]bool{}
	for _, d := range dirs {
		d = strings.TrimSuffix(d, "/")
		if d == "." {
			keep[mod] = true
		} else {
			keep[mod+"/"+strings.TrimPrefix(d, "./")] = true
		}
	}
	var out []string
	for _, w := range want {
		pkg, _, _ := strings.Cut(w, " ")
		if keep[pkg] {
			out = append(out, w)
		}
	}
	return out, nil
}

// CheckPackageDirs reports the first folder that is not a tracked Go
// package folder, so --only cannot filter every test away unseen.
func CheckPackageDirs(root string, dirs []string) error {
	known, _, err := goPackages(root)
	if err != nil {
		return err
	}
	for _, d := range dirs {
		d = strings.TrimSuffix(d, "/")
		if !slices.Contains(known, d) {
			return fmt.Errorf("package folder %s is not a tracked "+
				"Go package", showPath(d))
		}
	}
	return nil
}
