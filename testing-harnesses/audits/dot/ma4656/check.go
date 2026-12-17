package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func path4656(p string) bool {
	if len(p) == 0 || len(p) > 4096 || p[0] == '/' {
		return false
	}
	start := 0
	for i := 0; i <= len(p); i++ {
		if i == len(p) || p[i] == '/' {
			switch p[start:i] {
			case "", ".", "..":
				return false
			}
			start = i + 1
		} else if b := p[i]; b <= ' ' || b > '~' || b == '\\' {
			return false
		}
	}
	return true
}

func line4656(w io.Writer, buf *[]byte, l backupInventoryLine) error {
	b := (*buf)[:0]
	if l.dir {
		b = append(b, "dir 0 "...)
	} else {
		b = hex.AppendEncode(b, l.sum[:])
		b = append(b, ' ')
		b = strconv.AppendInt(b, l.size, 10)
		b = append(b, ' ')
	}
	b = append(b, l.path...)
	b = append(b, '\n')
	*buf = b
	_, e := w.Write(b)
	return e
}

func original4656(w io.Writer, _ *[]byte, l backupInventoryLine) error {
	if l.dir {
		_, e := fmt.Fprintf(w, "dir 0 %s\n", l.path)
		return e
	}
	_, e := fmt.Fprintf(w, "%x %d %s\n", l.sum[:], l.size, l.path)
	return e
}

type failing4656 struct {
	mode, calls int
	wrote       []byte
}

var errInventoryWrite4656 = errors.New("fixture write failure")

func (f *failing4656) Write(p []byte) (int, error) {
	f.calls++
	switch f.mode {
	case 0:
		f.wrote = append(f.wrote, p...)
		return len(p), nil
	case 1:
		f.wrote = append(f.wrote, p[:len(p)/2]...)
		return len(p) / 2, nil
	default:
		return 0, errInventoryWrite4656
	}
}

func TestMA4656ExactInventoryOutput(t *testing.T) {
	var rows []backupInventoryLine
	for i := 0; i < 8192; i++ {
		id := fmt.Sprintf("b/%04x", i)
		rows = append(rows, backupInventoryLine{path: id, dir: i%61 == 0, size: int64(i) * 4097, sum: sha256.Sum256([]byte(id))})
	}
	rows = append(rows, backupInventoryLine{path: "c/" + strings.Repeat("z", 4094), size: 0, sum: sha256.Sum256(nil)})
	f := [2]func(io.Writer, *[]byte, backupInventoryLine) error{original4656, line4656}
	var golden []byte
	for arm, fn := range f {
		var b bytes.Buffer
		var scratch []byte
		b.WriteString(backupInventoryHeader)
		for _, r := range rows {
			if e := fn(&b, &scratch, r); e != nil {
				t.Fatal(e)
			}
		}
		if arm == 0 {
			golden = bytes.Clone(b.Bytes())
		} else if !bytes.Equal(golden, b.Bytes()) {
			t.Fatal("canonical wire bytes changed")
		}
		p := filepath.Join(t.TempDir(), "inventory")
		if e := os.WriteFile(p, b.Bytes(), 0600); e != nil {
			t.Fatal(e)
		}
		got := 0
		sum, n, e := readBackupInventory(p, func(l backupInventoryLine) error {
			if got >= len(rows) {
				t.Fatal("extra row")
			}
			want := rows[got]
			if want.dir {
				want.size = 0
				want.sum = [32]byte{}
			}
			if l != want {
				t.Fatal("old reader decoded different row", got)
			}
			got++
			return nil
		})
		if e != nil || n != int64(len(golden)) || sum != sha256.Sum256(golden) || got != len(rows) {
			t.Fatal("old reader proof", e, n, got)
		}
	}
	for _, r := range []backupInventoryLine{rows[0], rows[1], rows[len(rows)-1]} {
		for mode := range 3 {
			a, b := &failing4656{mode: mode}, &failing4656{mode: mode}
			var scratch []byte
			x, y := f[0](a, &scratch, r), f[1](b, &scratch, r)
			if x != y || a.calls != b.calls || a.calls != 1 || !bytes.Equal(a.wrote, b.wrote) {
				t.Fatal("changed writer behavior", mode, x, y)
			}
		}
	}
	// Formatting only: output bytes and syscall/write order are covered above;
	// use discard below to keep the storage backend from dominating the measure.
	for round := 0; round < 4; round++ {
		for k := 0; k < 2; k++ {
			arm := (k + round) % 2
			var x, y runtime.MemStats
			var scratch []byte
			runtime.ReadMemStats(&x)
			start := time.Now()
			for pass := 0; pass < 8; pass++ {
				for _, r := range rows {
					if e := f[arm](io.Discard, &scratch, r); e != nil {
						t.Fatal(e)
					}
				}
			}
			dt := time.Since(start)
			runtime.ReadMemStats(&y)
			t.Logf("MA4656 format arm=%d round=%d rows=%d alloc=%d ns=%d", arm, round, len(rows)*8, y.TotalAlloc-x.TotalAlloc, dt.Nanoseconds())
		}
	}
}

var acceptWitness4656 int

func TestMA4656ExactPathScanner(t *testing.T) {
	var paths []string
	tree := filepath.Join(runtime.GOROOT(), "src")
	if e := filepath.WalkDir(tree, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() && filepath.Ext(path) == ".go" && len(paths) < 4096 {
			rel, e := filepath.Rel(tree, path)
			if e != nil {
				return e
			}
			paths = append(paths, filepath.ToSlash(rel))
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if len(paths) < 1024 {
		t.Fatal("missing real path corpus", len(paths))
	}
	for _, p := range paths {
		if !path4656(p) || !backupPathOK(p) {
			t.Fatal("public source path not accepted", p)
		}
	}
	candidates := []string{"", "a/", ".", "..", "/", "/foo", "foo//bar", "x\\y", "x\tb", "x a", "∅", strings.Repeat("a", 4096), strings.Repeat("b", 4097)}
	rng := rand.New(rand.NewPCG(4656, 19))
	for i := 0; i < 65536; i++ {
		b := make([]byte, rng.IntN(48))
		const alphabet = "abc.CZ~012_-/\\\\\x00\x20\x7f\xff"
		for j := range b {
			b[j] = alphabet[rng.IntN(len(alphabet))]
		}
		candidates = append(candidates, string(b))
	}
	for i, p := range candidates {
		if a, b := backupPathOK(p), path4656(p); a != b {
			t.Fatal("different canonical path classification", i, a, b)
		}
	}
	f := [2]func(string) bool{backupPathOK, path4656}
	for round := 0; round < 4; round++ {
		for k := 0; k < 2; k++ {
			arm := (round + k) % 2
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			start := time.Now()
			n := 0
			for pass := 0; pass < 32; pass++ {
				for _, p := range paths {
					if f[arm](p) {
						n++
					}
				}
			}
			dt := time.Since(start)
			runtime.ReadMemStats(&b)
			acceptWitness4656 = n
			if n != len(paths)*32 {
				t.Fatal("fewer real sources", n)
			}
			t.Logf("MA4656 path arm=%d round=%d checks=%d alloc=%d ns=%d", arm, round, n, b.TotalAlloc-a.TotalAlloc, dt.Nanoseconds())
		}
	}
}

// Only valid inventory names, which never contain NUL, admit this ordering.
func compare4656(a, b string) int {
	n := min(len(a), len(b))
	for i := 0; i < n; i++ {
		x, y := a[i], b[i]
		if x == y {
			continue
		}
		if x == '/' {
			return -1
		}
		if y == '/' {
			return 1
		}
		if x < y {
			return -1
		}
		return 1
	}
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	return 0
}

func TestMA4656ExactPathOrder(t *testing.T) {
	paths := []string{"a", "a/b", "a.b", "a-b", "a0", "a0/foo", "a/b.c", "a/b/c", "a/b-1", "a/b_1"}
	tree := filepath.Join(runtime.GOROOT(), "src")
	if e := filepath.WalkDir(tree, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() && filepath.Ext(path) == ".go" && len(paths) < 4096 {
			rel, e := filepath.Rel(tree, path)
			if e != nil {
				return e
			}
			paths = append(paths, filepath.ToSlash(rel))
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	for _, p := range paths {
		if !backupPathOK(p) {
			t.Fatal("unexpected corpus grammar", p)
		}
	}
	slices.SortFunc(paths, backupPathCompare)
	check := func(a, b string) {
		t.Helper()
		if want, got := backupPathCompare(a, b), compare4656(a, b); want != got {
			t.Fatal("inventory order changed", a, b, want, got)
		}
	}
	rng := rand.New(rand.NewPCG(4656, 31))
	for range 65536 {
		check(paths[rng.IntN(len(paths))], paths[rng.IntN(len(paths))])
	}
	for i := 1; i < len(paths); i++ {
		check(paths[i-1], paths[i])
		check(paths[i], paths[i-1])
		check(paths[i], paths[i])
	}
	var deep []string
	prefix := strings.Repeat("behind/same/", 318)
	for i := range 1024 {
		deep = append(deep, fmt.Sprintf("%s%04x", prefix, i))
	}
	for i := 1; i < len(deep); i++ {
		check(deep[i-1], deep[i])
		check(deep[i], deep[i])
	}
	f := [2]func(string, string) int{backupPathCompare, compare4656}
	for _, group := range []struct {
		name   string
		root   []string
		passes int
	}{{"go-distribution", paths, 16}, {"long-common", deep, 4}} {
		for round := 0; round < 4; round++ {
			for k := 0; k < 2; k++ {
				arm := (k + round) % 2
				n := 0
				start := time.Now()
				for range group.passes {
					for i := 1; i < len(group.root); i++ {
						n += f[arm](group.root[i-1], group.root[i])
					}
				}
				dt := time.Since(start)
				want := 0
				for i := 1; i < len(group.root); i++ {
					want += backupPathCompare(group.root[i-1], group.root[i]) * group.passes
				}
				// Sorted corpus may contain repeated values only if deliberately seeded twice.
				if n != want {
					t.Fatal("bench order changed", n, want)
				}
				t.Logf("MA4656 order group=%s arm=%d round=%d checks=%d ns=%d", group.name, arm, round, (len(group.root)-1)*group.passes, dt.Nanoseconds())
			}
		}
	}
}
