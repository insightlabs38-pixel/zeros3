package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func bitmapFull4038(raw []byte) []byte {
	var out []byte
	var zero [32]byte
	for p := 0; p < len(raw); p += 512 {
		row := raw[p : p+512]
		var mask uint16
		for i := range 16 {
			if !bytes.Equal(row[i*32:(i+1)*32], zero[:]) {
				mask |= 1 << i
			}
		}
		out = binary.LittleEndian.AppendUint16(out, mask)
		for i := range 16 {
			if mask&(1<<i) != 0 {
				out = append(out, row[i*32:(i+1)*32]...)
			}
		}
	}
	return out
}
func expandFull4038(b []byte, rows int) ([]byte, error) {
	out := make([]byte, rows*512)
	for i := range rows {
		if len(b) < 2 {
			return nil, io.ErrUnexpectedEOF
		}
		mask := binary.LittleEndian.Uint16(b)
		b = b[2:]
		for j := range 16 {
			if mask&(1<<j) != 0 {
				if len(b) < 32 {
					return nil, io.ErrUnexpectedEOF
				}
				copy(out[i*512+j*32:], b[:32])
				b = b[32:]
			}
		}
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("trailing")
	}
	return out, nil
}
func TestBacklogNativeProjectionBranchRepresentation4038(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := os.Getenv("ZS4038_SOURCE")
	boundary := sha256.Sum256([]byte("dots-local-projection-occupancy-v1"))
	var all []projectionRow
	must(filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		if filepath.Ext(p) != ".go" && filepath.Ext(p) != ".s" {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		key, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		all = append(all, newProjectionRow(boundary, filepath.ToSlash(key), sha256.Sum256(b)))
		return nil
	}))
	var rec struct {
		Cases []struct {
			Scope, SourceRoot, TargetRoot string
			Rows, Changed                 int
			Levels                        []struct{ Level, Queries, FullBytes, BitmapBytes, DifferentChildren, ZeroSlots int }
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4037/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rec))
	var keys []struct {
		Scope   string
		Changed int
		Keys    []string
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4038/out/witness.json")
	must(e)
	must(json.Unmarshal(b, &keys))
	if len(keys) != len(rec.Cases) {
		t.Fatal("witness count")
	}
	var gz bytes.Buffer
	zw, e := gzip.NewWriterLevel(&gz, 6)
	must(e)
	must(zw.Close())
	for i, c := range rec.Cases {
		q := keys[i]
		if q.Scope != c.Scope || q.Changed != c.Changed || len(q.Keys) != q.Changed {
			t.Fatal("case keys")
		}
		keyset := make(map[string]bool)
		for _, k := range q.Keys {
			keyset[k] = true
		}
		var rows, next []projectionRow
		for _, r := range all {
			if c.Scope != "all" && !strings.HasPrefix(r.key, c.Scope+"/") {
				continue
			}
			rows = append(rows, r)
			if keyset[r.key] {
				r = newProjectionRow(boundary, r.key, sha256.Sum256(append(r.sum[:], 1)))
			}
			next = append(next, r)
		}
		if len(rows) != c.Rows {
			t.Fatal("source rows")
		}
		src, e := newProjectionTree(boundary, rows)
		must(e)
		dst, e := newProjectionTree(boundary, next)
		must(e)
		if fmt.Sprintf("%x", src.root()) != c.SourceRoot || fmt.Sprintf("%x", dst.root()) != c.TargetRoot {
			t.Fatal("independent roots", c.Scope, c.Changed)
		}
		ids := []int{0}
		entry := &projectionCacheEntry{tree: src}
		var full, bitmap, gzipBytes, encodeNS, gzipNS int64
		for _, w := range c.Levels {
			req := binary.AppendUvarint(nil, uint64(w.Level))
			req = binary.AppendUvarint(req, 32)
			req = projectionAppendIDs(req, ids)
			raw, e := projectionQuery(entry, projectionBranchesRequest, req)
			must(e)
			if len(raw) != w.FullBytes || len(ids) != w.Queries {
				t.Fatal("actual native full response")
			}
			start := time.Now()
			enc := bitmapFull4038(raw)
			encodeNS += time.Since(start).Nanoseconds()
			if len(enc) != w.BitmapBytes {
				t.Fatal("bitmap payload", len(enc), w.BitmapBytes)
			}
			expanded, e := expandFull4038(enc, len(ids))
			must(e)
			if !bytes.Equal(expanded, raw) {
				t.Fatal("full byte proof")
			}
			gz.Reset()
			start = time.Now()
			zw.Reset(&gz)
			_, e = zw.Write(raw)
			must(e)
			must(zw.Close())
			gzipNS += time.Since(start).Nanoseconds()
			gzipBytes += int64(gz.Len())
			rd, e := gzip.NewReader(bytes.NewReader(gz.Bytes()))
			must(e)
			round, e := io.ReadAll(rd)
			must(e)
			must(rd.Close())
			if !bytes.Equal(round, raw) {
				t.Fatal("gzip")
			}
			var nextIDs []int
			for _, id := range ids {
				for j := range 16 {
					k := id*16 + j
					if src.levels[w.Level+1][k] != dst.levels[w.Level+1][k] {
						nextIDs = append(nextIDs, k)
					}
				}
			}
			if len(nextIDs) != w.DifferentChildren {
				t.Fatal("exact changed child set")
			}
			ids = nextIDs
			full += int64(len(raw))
			bitmap += int64(len(enc))
		}
		t.Logf("actual scope=%s rows=%d changes=%d full=%d bitmap=%d pooledGzip=%d bitmapNS=%d gzipNS=%d", c.Scope, c.Rows, c.Changed, full, bitmap, gzipBytes, encodeNS, gzipNS)
	}
}
