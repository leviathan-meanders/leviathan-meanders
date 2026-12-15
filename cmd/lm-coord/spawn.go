// SPDX-License-Identifier: Apache-2.0
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// mainRoot finds the main checkout for root: root itself when its
// folder is named leviathan-meanders, or the sibling of that name
// when root is a leviathan-meanders-AGENT clone.
func mainRoot(root string) (string, error) {
	abs, err := absFn(root)
	if err != nil {
		return "", fmt.Errorf("cannot resolve --root %s: %v; fix: "+
			"pass your checkout folder with --root", root, err)
	}
	abs = filepath.Clean(abs)
	base := filepath.Base(abs)
	switch {
	case base == mainName:
		return abs, nil
	case strings.HasPrefix(base, clonePrefix):
		return filepath.Join(abs, "..", mainName), nil
	}
	return "", fmt.Errorf("%s is neither %s nor a %sAGENT clone; "+
		"fix: pass --root with your checkout, or start lm-coord "+
		"serve in the main checkout", base, mainName, clonePrefix)
}

// startServer starts this same program as "lm-coord serve" in the
// main checkout, detached, logging to .cache/coord/serve.log there.
// If another agent started one first, the second fails to bind and
// exits; the clients just retry.
func startServer(o opts) error {
	mainDir, err := mainRoot(o.root)
	if err != nil {
		return err
	}
	vault, err := absFn(o.vault)
	if err != nil {
		return fmt.Errorf("cannot resolve --vault %s: %v; fix: pass "+
			"the vault folder with --vault", o.vault, err)
	}
	exe, err := exeFn()
	if err != nil {
		return fmt.Errorf("cannot find the lm-coord program: %v; "+
			"fix: start lm-coord serve in the main checkout", err)
	}
	argv := []string{exe, "serve", "--root", mainDir, "--vault", vault,
		"--addr", o.addr}
	log := filepath.Join(mainDir, ".cache", "coord", "serve.log")
	return spawnFn(argv, log, mainDir)
}

// spawn starts argv in dir, detached from this process, with its
// output written to logPath, which each start empties. It does not
// wait for the child.
func spawn(argv []string, logPath, dir string) error {
	if err := os.MkdirAll(filepath.Dir(logPath), 0o700); err != nil {
		return fmt.Errorf("cannot make the log folder for %s: %v; "+
			"fix: check the folder permissions", logPath, err)
	}
	f, err := os.OpenFile(logPath,
		os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("cannot open the log %s: %v; fix: check "+
			"the folder permissions", logPath, err)
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = f, f
	cmd.SysProcAttr = detachAttr()
	err = cmd.Start()
	if err == nil {
		err = cmd.Process.Release()
	}
	if cerr := f.Close(); cerr != nil {
		err = errors.Join(err, cerr)
	}
	if err != nil {
		return fmt.Errorf("cannot start %s: %v; fix: start lm-coord "+
			"serve in the main checkout by hand", argv[0], err)
	}
	return nil
}
