package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The inputs a test can depend on besides its binary: environment variables the sources read, external tools they
// run, and files that environment variables point at. Each is found by scanning the root sources, so a new
// os.Getenv("X") or exec.Command("tool") joins the identity without a change here. What cannot be identified by
// content (a tool binary, a large external corpus) is identified by path, size and modification time: a change
// invalidates conservatively, it never certifies.

var (
	envRef  = regexp.MustCompile(`(?:Getenv|LookupEnv|Setenv)\("([A-Za-z_][A-Za-z0-9_]*)"\)`)
	toolRef = regexp.MustCompile(`(?:exec\.LookPath|exec\.Command|exec\.CommandContext\([^,]+,)\s*\(?"([A-Za-z0-9_.+-]+)"`)
	// always part of the identity: variables of the Go runtime and toolchain and the locale
	goEnv = regexp.MustCompile(`^(GOARCH|GOOS|GOMAXPROCS|GODEBUG|GOGC|GOMEMLIMIT|GOFLAGS|GOEXPERIMENT|GOAMD64|CGO_ENABLED|TZ|LANG|LC_[A-Z]+)$`)
)

// sourceRefs returns the environment variable names and external tool names the root Go sources mention.
func sourceRefs(root string) (envs, tools []string) {
	en, tn := map[string]bool{}, map[string]bool{}
	ents, _ := os.ReadDir(root)
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, e.Name()))
		if err != nil {
			continue
		}
		for _, m := range envRef.FindAllSubmatch(b, -1) {
			en[string(m[1])] = true
		}
		for _, m := range toolRef.FindAllSubmatch(b, -1) {
			tn[string(m[1])] = true
		}
	}
	for k := range en {
		envs = append(envs, k)
	}
	for k := range tn {
		if k != "go" { // the toolchain is identified by its version
			tools = append(tools, k)
		}
	}
	sort.Strings(envs)
	sort.Strings(tools)
	return
}

// relevantEnv selects the entries of env that can change what a test does: ZEROS3_*, Go/locale variables and every
// variable the sources read. Runner plumbing (binary paths, caches, run markers, TMPDIR) is excluded.
func relevantEnv(env []string, names []string) []string {
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	var keep []string
	for _, e := range env {
		k, _, _ := strings.Cut(e, "=")
		if isRuntimeOnlyEnv(e) || strings.HasPrefix(k, "T1RUN_") || k == "TMPDIR" {
			continue
		}
		if strings.HasPrefix(k, "ZEROS3_") || goEnv.MatchString(k) || want[k] {
			keep = append(keep, e)
		}
	}
	sort.Strings(keep)
	return keep
}

// statTree identifies a file or directory by path, size and mtime of every file under it (bounded).
func statTree(p string) string {
	h := sha256.New()
	n := 0
	filepath.WalkDir(p, func(q string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Fprintf(h, "%s err\n", q)
			return nil
		}
		if n++; n > 20000 {
			fmt.Fprintf(h, "truncated\n")
			return filepath.SkipAll
		}
		if fi, e := d.Info(); e == nil && !d.IsDir() {
			fmt.Fprintf(h, "%s %d %d\n", q, fi.Size(), fi.ModTime().UnixNano())
		}
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// inputsIdentity covers the external state named by the environment (paths) and the tools the tests run.
func inputsIdentity(env []string, tools []string) (string, []string) {
	var desc []string
	for _, e := range env {
		k, v, _ := strings.Cut(e, "=")
		if filepath.IsAbs(v) {
			if _, err := os.Stat(v); err == nil {
				desc = append(desc, "path "+k+" "+statTree(v))
			}
		}
	}
	for _, t := range tools {
		p, err := exec.LookPath(t)
		if err != nil {
			desc = append(desc, "tool "+t+" absent")
			continue
		}
		if fi, err := os.Stat(p); err == nil {
			desc = append(desc, fmt.Sprintf("tool %s %s %d %d", t, p, fi.Size(), fi.ModTime().UnixNano()))
		}
	}
	h := sha256.Sum256([]byte(strings.Join(desc, "\n")))
	return hex.EncodeToString(h[:])[:24], desc
}

// envNames lists variable names with a short digest of each value: evidence records which inputs mattered
// without storing their values (which may be credentials).
func envNames(env []string) []string {
	var out []string
	for _, e := range env {
		k, v, _ := strings.Cut(e, "=")
		h := sha256.Sum256([]byte(v))
		out = append(out, k+"#"+hex.EncodeToString(h[:4]))
	}
	return out
}

// buildKey names a compiled binary: the sources plus everything in the environment that changes the compiler's
// output. A cached binary is reused only under the same key and only if its recorded SHA-256 still matches.
func buildKey(src string, extra ...string) string {
	h := sha256.New()
	fmt.Fprintln(h, src)
	for _, a := range extra {
		fmt.Fprintln(h, a)
	}
	for _, k := range []string{"GOFLAGS", "GOEXPERIMENT", "CGO_ENABLED", "GOAMD64", "GOARCH", "GOOS", "CC", "CGO_CFLAGS", "CGO_LDFLAGS"} {
		fmt.Fprintf(h, "%s=%s\n", k, os.Getenv(k))
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// testName accepts the names a Go test binary can list: an identifier starting with Test, Fuzz or Example.
var testName = regexp.MustCompile(`^(Test|Fuzz|Example)[\p{L}\p{N}_]*$`)

func digest(lines []string) string {
	h := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(h[:])
}
