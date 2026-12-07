package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"
)

type lr202Row struct {
	key   string
	value objectEntry
}

func lr202Rows(shape int) []lr202Row {
	r := make([]lr202Row, 16384)
	for i := range r {
		k := fmt.Sprintf("tree/%04d/object-%08d", i/64, i)
		if shape != 0 {
			k += "/" + strings.Repeat("path-", i%21)
		}
		m := i
		if shape == 0 {
			m %= 128
		}
		r[i] = lr202Row{k, objectEntry{manifestUUID: fmt.Sprintf("00000000-0000-7000-8000-%012x", m), manifestSHA256: sha256.Sum256([]byte(fmt.Sprint(m))),
			size: int64(i%8+1) * 4096, contentType: "application/octet-stream", etag: "opaque"}}
	}
	return r
}

func lr202Edit(src []lr202Row, kind int) []lr202Row {
	r := slices.Clone(src)
	switch kind {
	case 0:
		for i := 4; i < len(r); i += 997 {
			r[i].value.size++
		}
	case 1:
		for i := 0; i < 128; i++ {
			d := src[i]
			d.key = fmt.Sprintf("insert/%08d", i)
			r = append(r, d)
		}
	case 2:
		for i := 8192; i < 8356; i++ {
			r[i].value.etag = "changed-size-across-chunk"
		}
	case 3:
		for i := 53; i < len(r); i += 233 {
			r[i].key = strings.Replace(r[i].key, "tree/", "moved/", 1)
		}
	}
	slices.SortFunc(r, func(a, b lr202Row) int { return strings.Compare(a.key, b.key) })
	return r
}

func lr202Build(t *testing.T, seed [32]byte, rows []lr202Row) (map[[32]byte][]byte, int64, int64, uint8) {
	t.Helper()
	p := make(map[[32]byte][]byte)
	b := newMetadataTree(seed, func(h [32]byte, v []byte) error { p[h] = bytes.Clone(v); return nil })
	st := time.Now()
	for _, r := range rows {
		if e := b.add([]byte(r.key), &r.value); e != nil {
			t.Fatal(e)
		}
	}
	root, e := b.finish()
	if e != nil {
		t.Fatal(e)
	}
	wall := time.Since(st).Microseconds()
	count := 0
	n, _, e := walkMetadataTree(root.sum, func(h [32]byte) ([]byte, error) {
		if v := p[h]; v != nil {
			return v, nil
		}
		return nil, fs.ErrNotExist
	}, func(k []byte, e *objectEntry) error {
		if count >= len(rows) || string(k) != rows[count].key || *e != rows[count].value {
			return fmt.Errorf("page row %d differs", count)
		}
		count++
		return nil
	})
	if e != nil || n != uint64(len(rows)) || count != len(rows) {
		t.Fatal(e, n, count)
	}
	var z int64
	for _, v := range p {
		z += int64(len(v))
	}
	return p, z, wall, p[root.sum][4]
}

func TestLR202NativeGeometry(t *testing.T) {
	defer func() { lr202Cut = 0 }()
	for shape := range 2 {
		orig := lr202Rows(shape)
		for seedID := range 2 {
			seed := sha256.Sum256([]byte(fmt.Sprintf("deterministic geometry fixture %d", seedID)))
			for arm := range 6 {
				lr202Cut = arm
				baseline, initial, w, depth := lr202Build(t, seed, orig)
				for kind := range 4 {
					after, logical, u, newDepth := lr202Build(t, seed, lr202Edit(orig, kind))
					var baseBlocks, newBlocks, newBytes int
					for _, v := range baseline {
						baseBlocks += (len(v) + 4095) / 4096
					}
					for h, v := range after {
						if p := baseline[h]; p != nil {
							if !bytes.Equal(v, p) {
								t.Fatal("shared identity bytes differ")
							}
							continue
						}
						newBytes += len(v)
						newBlocks += (len(v) + 4095) / 4096
					}
					t.Logf("LR202 %d %d %d %d pages %d %d logical %d %d blocks %d %d new_B %d depth %d %d elapsed_us %d %d",
						shape, seedID, arm, kind, len(baseline), len(after), initial, logical, baseBlocks, newBlocks, newBytes, depth, newDepth, w, u)
				}
			}
		}
	}
}
