package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

type dir1661 struct {
	first, last string
	at, size    int64
	sum         [32]byte
}

func first1661(b []byte) (d dir1661, err error) {
	d.sum = sha256.Sum256(b)
	if len(b) < 5 || string(b[:4]) != protTableMagic {
		return d, fmt.Errorf("prefix")
	}
	b = b[5:]
	take := func() (uint64, error) {
		v, k := binary.Uvarint(b)
		if k <= 0 {
			return 0, fmt.Errorf("varint")
		}
		b = b[k:]
		return v, nil
	}
	shared, e := take()
	if e != nil || shared != 0 {
		return d, fmt.Errorf("first prefix")
	}
	n, e := take()
	if e != nil || n > uint64(len(b)) {
		return d, fmt.Errorf("first path")
	}
	d.first = string(b[:n])
	b = b[n:]
	a, e := take()
	if e != nil {
		return d, e
	}
	d.at = int64(a)
	_, e = take()
	if e != nil {
		return d, e
	}
	z, e := take()
	if e != nil {
		return d, e
	}
	d.size = int64(z)
	return
}
func partial1661(b []byte, d dir1661) ([]protMetaEnt, error) {
	if sha256.Sum256(b) != d.sum {
		return nil, fmt.Errorf("piece identity")
	}
	// A reference-only carry for an unrelated first continued entry. Never
	// returns a target from a synthetic preceding row; backtrack for that path.
	var prefix []protMetaEnt
	if d.at > 0 {
		prefix = []protMetaEnt{{path: d.first, kind: protEntFile, size: d.size, rows: []protMetaRow{{n: d.at}}}}
	}
	return decodeProtTable(b, prefix)
}
func lookup1661(pieces [][]byte, ds []dir1661, path string) (*protMetaEnt, int64, error) {
	ix := sort.Search(len(ds), func(i int) bool { return ds[i].last >= path })
	if ix == len(ds) {
		return nil, 0, nil
	}
	for ix > 0 && ds[ix].first == path && ds[ix].at > 0 {
		ix--
	}
	var ents []protMetaEnt
	var used int64
	for j := ix; j < len(ds); j++ {
		d, b := ds[j], pieces[j]
		used += int64(len(b))
		if j == ix {
			var e error
			ents, e = partial1661(b, d)
			if e != nil {
				return nil, used, e
			}
		} else {
			if sha256.Sum256(b) != d.sum {
				return nil, used, fmt.Errorf("piece identity")
			}
			var e error
			ents, e = decodeProtTable(b, ents)
			if e != nil {
				return nil, used, e
			}
		}
		i, yes := slices.BinarySearchFunc(ents, path, func(e protMetaEnt, p string) int { return strings.Compare(e.path, p) })
		if !yes {
			return nil, used, nil
		}
		x := &ents[i]
		if ix == j && d.first == path && d.at != 0 {
			return nil, used, fmt.Errorf("target starts on continuation")
		}
		if x.kind != protEntFile || x.covered() == x.size {
			return x, used, nil
		}
		if i+1 != len(ents) {
			return nil, used, fmt.Errorf("unexpected unfinished entry")
		}
	}
	return nil, used, fmt.Errorf("unfinished target")
}
func TestBacklogProtectedTableDirectory1661(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var ents []protMetaEnt
	base := filepath.Join(runtime.GOROOT(), "src")
	var fixtureBytes int64
	e := filepath.WalkDir(base, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		if len(ents) >= 16000 || fixtureBytes > 160<<20 {
			return fs.SkipAll
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		if !info.Mode().IsRegular() || info.Size() > 512<<10 {
			return nil
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		name, e := filepath.Rel(base, path)
		if e != nil {
			return e
		}
		x := protMetaEnt{path: "reference/" + filepath.ToSlash(name), kind: protEntFile, size: int64(len(b)), mode: uint32(info.Mode().Perm()), mtime: info.ModTime().UnixNano()}
		for off := 0; off < len(b); off += protMetaPiece {
			end := min(len(b), off+protMetaPiece)
			x.rows = append(x.rows, protMetaRow{n: int64(end - off), pack: 1, sum: sha256.Sum256(b[off:end])})
		}
		fixtureBytes += int64(len(b))
		ents = append(ents, x)
		return nil
	})
	ok(e)
	if len(ents) < 8000 {
		t.Fatal("real file corpus too small", len(ents))
	}
	// Synthetic continuation geometry from real source-derived 4KiB chunks.
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	for _, name := range []string{"reference/carry-test-a", "reference/carry-test-z"} {
		x := protMetaEnt{path: name, kind: protEntFile, size: 4096 * 4097, mode: 0600}
		for i := 0; i < 4097; i++ {
			off := (i * 1093) % (len(source) - 4096)
			x.rows = append(x.rows, protMetaRow{n: 4096, pack: 1, sum: sha256.Sum256(source[off : off+4096])})
		}
		ents = append(ents, x)
	}
	slices.SortFunc(ents, func(a, b protMetaEnt) int { return strings.Compare(a.path, b.path) })
	var pieces [][]byte
	ok(encodeProtTable(ents, func(b []byte) error { pieces = append(pieces, bytes.Clone(b)); return nil }))
	var actual []protMetaEnt
	var ds []dir1661
	var total int64
	directory := binary.AppendUvarint(nil, uint64(len(pieces)))
	for _, b := range pieces {
		d, e := first1661(b)
		ok(e)
		rows, e := partial1661(b, d)
		ok(e)
		if len(rows) == 0 {
			t.Fatal("empty piece")
		}
		d.last = rows[len(rows)-1].path
		actual, e = decodeProtTable(b, actual)
		ok(e)
		ds = append(ds, d)
		total += int64(len(b))
		for _, x := range []string{d.first, d.last} {
			directory = binary.AppendUvarint(directory, uint64(len(x)))
			directory = append(directory, x...)
		}
		directory = binary.AppendUvarint(directory, uint64(d.at))
		directory = binary.AppendUvarint(directory, uint64(d.size))
		directory = append(directory, d.sum[:]...)
	}
	if !reflect.DeepEqual(ents, actual) {
		t.Fatal("native full table mismatch")
	}
	digest := sha256.Sum256(directory)
	directory = append(directory, digest[:]...)
	decoded, e := decodeDir1661(directory, len(pieces))
	ok(e)
	if !reflect.DeepEqual(ds, decoded) {
		t.Fatal("serialized directory identity")
	}
	ds = decoded
	var names []string
	for i := 0; i < 64; i++ {
		names = append(names, ents[i*(len(ents)-1)/63].path)
	}
	names = append(names, "reference/carry-test-a", "reference/carry-test-z", "reference/does-not-exist")
	var bytesUsed int64
	start := time.Now()
	for _, name := range names {
		k, found := slices.BinarySearchFunc(actual, name, func(e protMetaEnt, p string) int { return strings.Compare(e.path, p) })
		got, b, e := lookup1661(pieces, ds, name)
		ok(e)
		bytesUsed += b
		if (got != nil) != found || found && !reflect.DeepEqual(*got, actual[k]) {
			t.Fatal("exact selected entry", name)
		}
	}
	t.Logf("table1661 files=%d fixture_bytes=%d pieces=%d total_native_table=%d directory_bytes=%d queries=%d full_cold_input=%d selected_input=%d selected_with_one_directory=%d wall_ns=%d", len(ents), fixtureBytes, len(pieces), total, len(directory), len(names), total*int64(len(names)), bytesUsed, bytesUsed+int64(len(directory)), time.Since(start).Nanoseconds())
}

func decodeDir1661(b []byte, expected int) ([]dir1661, error) {
	if len(b) < 33 {
		return nil, fmt.Errorf("directory short")
	}
	raw := b[:len(b)-32]
	h := sha256.Sum256(raw)
	if !bytes.Equal(h[:], b[len(b)-32:]) {
		return nil, fmt.Errorf("directory hash")
	}
	take := func() (uint64, error) {
		v, k := binary.Uvarint(raw)
		if k <= 0 {
			return 0, fmt.Errorf("directory varint")
		}
		raw = raw[k:]
		return v, nil
	}
	str := func() (string, error) {
		n, e := take()
		if e != nil || n > uint64(len(raw)) {
			return "", fmt.Errorf("directory path")
		}
		v := string(raw[:n])
		raw = raw[n:]
		return v, nil
	}
	n, e := take()
	if e != nil || n != uint64(expected) {
		return nil, fmt.Errorf("directory count")
	}
	out := make([]dir1661, 0, expected)
	for i := 0; i < expected; i++ {
		a, e := str()
		if e != nil {
			return nil, e
		}
		z, e := str()
		if e != nil {
			return nil, e
		}
		at, e := take()
		if e != nil {
			return nil, e
		}
		size, e := take()
		if e != nil || at > size || size > 1<<63-1 || len(raw) < 32 {
			return nil, fmt.Errorf("directory geometry")
		}
		if a > z || i > 0 && out[i-1].last > a {
			return nil, fmt.Errorf("directory order")
		}
		d := dir1661{first: a, last: z, at: int64(at), size: int64(size), sum: [32]byte(raw[:32])}
		raw = raw[32:]
		out = append(out, d)
	}
	if len(raw) != 0 {
		return nil, fmt.Errorf("directory tail")
	}
	return out, nil
}
