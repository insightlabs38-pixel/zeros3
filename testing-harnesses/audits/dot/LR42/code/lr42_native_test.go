package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

type lr42File struct {
	name           string
	method         uint16
	plain, encoded []byte
}

func lr42ZIP(t *testing.T, in []lr42File) ([]byte, []int64) {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, f := range in {
		w, e := z.CreateRaw(&zip.FileHeader{Name: f.name, Method: f.method, CRC32: crc32.ChecksumIEEE(f.plain), CompressedSize64: uint64(len(f.encoded)), UncompressedSize64: uint64(len(f.plain))})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(f.encoded); e != nil {
			t.Fatal(e)
		}
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	zipBytes := b.Bytes()
	ref, e := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if e != nil {
		t.Fatal(e)
	}
	offsets := make([]int64, 0, len(in))
	for i, f := range ref.File {
		off, e := f.DataOffset()
		if e != nil {
			t.Fatal(e)
		}
		offsets = append(offsets, off)
		if !bytes.Equal(zipBytes[off:off+int64(len(in[i].encoded))], in[i].encoded) {
			t.Fatalf("%s: wrong ZIP payload", f.Name)
		}
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		want, e := io.ReadAll(r)
		r.Close()
		if e != nil || !bytes.Equal(want, in[i].plain) {
			t.Fatalf("%s: invalid fixture: %v", f.Name, e)
		}
	}
	return zipBytes, offsets
}

type lr42Meter struct {
	io.ReaderAt
	calls, n       atomic.Int64
	delay          time.Duration
	bytesPerSecond int64
}

func (m *lr42Meter) ReadAt(p []byte, off int64) (int, error) {
	d := m.delay
	if m.bytesPerSecond > 0 {
		d += time.Duration(int64(len(p)) * int64(time.Second) / m.bytesPerSecond)
	}
	if d > 0 {
		time.Sleep(d)
	}
	n, e := m.ReaderAt.ReadAt(p, off)
	m.calls.Add(1)
	m.n.Add(int64(n))
	return n, e
}
func lr42NativeCase(t *testing.T, label string, files []lr42File) {
	zipBytes, starts := lr42ZIP(t, files)
	var queries []lr42Query
	for i, f := range files {
		off, sz := starts[i], int64(len(f.encoded))
		if sz < 1 {
			continue
		}
		for _, n := range []int64{4096, 65536} {
			for _, pct := range []int64{0, 33, 66, 99} {
				a := off + max(0, sz-n)*pct/100
				queries = append(queries, lr42Query{a, min(off+sz, a+n), fmt.Sprintf("%s-%d-%d", f.name, n, pct)})
			}
		}
		queries = append(queries, lr42Query{max(0, off-77), min(int64(len(zipBytes)), off+77), f.name + "-header"})
		queries = append(queries, lr42Query{off + sz - min(sz, 11), min(int64(len(zipBytes)), off+sz+53), f.name + "-tail"})
	}
	queries = append(queries, lr42Query{0, int64(len(zipBytes)), "whole"})
	modes := []string{"legacy", "predict", "explicit", "explicit-ahead"}
	if m := os.Getenv("LR42_NATIVE_MODE"); m != "" {
		modes = []string{m}
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			actualMode := mode
			if mode == "explicit-coalesce" {
				actualMode = "explicit"
				t.Setenv("ZEROS3_ZIP_SEEK_AHEAD_LAB", "coalesce")
			} else if mode == "explicit-ahead" {
				actualMode = "explicit"
				t.Setenv("ZEROS3_ZIP_SEEK_AHEAD_LAB", "1")
			} else {
				t.Setenv("ZEROS3_ZIP_SEEK_AHEAD_LAB", "0")
			}
			t.Setenv("ZEROS3_ZIP_SEEK_LAB", actualMode)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			manifest := manifestV1{ManifestUUID: "lr42-" + label, TotalLength: int64(len(zipBytes)), ObjectSHA256: fmt.Sprintf("%x", sha256.Sum256(zipBytes))}
			start := time.Now()
			root, canon, e := s.repConstructCanon(manifest, bytes.NewReader(zipBytes), 0, nil, false)
			build := time.Since(start).Nanoseconds()
			if e != nil {
				t.Fatal(e)
			}
			defer canon.close()
			delayUS, _ := strconv.ParseInt(os.Getenv("LR42_DELAY_US"), 10, 64)
			bandwidth, _ := strconv.ParseInt(os.Getenv("LR42_BANDWIDTH_MIB"), 10, 64)
			meter := &lr42Meter{ReaderAt: canon.File, delay: time.Duration(delayUS) * time.Microsecond, bytesPerSecond: bandwidth * (1 << 20)}
			env := &repEnv{Src: s.newRepSource(root.Descs, nil), Limits: repProdLimits, Cache: newRepReadCache(64 << 20), Body: func(sha [32]byte, size int64) (io.ReaderAt, error) {
				if sha != canon.SHA || size != canon.Size {
					return nil, errRepMissing
				}
				return meter, nil
			}}
			call, e := env.open(root.Rep)
			if e != nil {
				t.Fatal(e)
			}
			segs, e := zipParse(call)
			if e != nil {
				t.Fatal(e)
			}
			nTable, n := binary.Uvarint(call.Rep.Recipe)
			tagged := n < len(call.Rep.Recipe)
			if tagged != (mode != "legacy") && os.Getenv("LR42_TAGGED") == "1" {
				t.Fatalf("mode %s recipe %x", mode, call.Rep.Recipe)
			}
			var tableBytes int64
			for _, m := range call.Rep.Members[:nTable] {
				tableBytes += m.Size
			}
			stats := map[string]any{"type": "native_case", "case": label, "mode": mode, "table_B": tableBytes, "zip_B": len(zipBytes), "plain_B": canon.Size, "build_ns": build, "recipe": fmt.Sprintf("%x", root.Rep), "tagged": tagged, "segments": len(segs), "delay_us": delayUS, "bandwidth_mib": bandwidth}
			lr42Log(t, stats)
			var samples []int64
			for _, q := range queries {
				if q.b <= q.a {
					continue
				}
				p := q
				goBody := func() (int64, int64, int64) {
					meter.calls.Store(0)
					meter.n.Store(0)
					var out bytes.Buffer
					call.work = nil
					t0 := time.Now()
					e := zipReadRange(call, p.a, p.b-p.a, &out)
					ns := time.Since(t0).Nanoseconds()
					if e != nil || !bytes.Equal(out.Bytes(), zipBytes[p.a:p.b]) {
						t.Fatalf("%s %s %d:%d reconstructed: %v", mode, p.class, p.a, p.b, e)
					}
					return ns, meter.calls.Load(), meter.n.Load()
				}
				samples = samples[:0]
				var c, b int64
				reps := 3
				if p.class == "whole" {
					reps = 1
				}
				for range reps {
					d, cc, bb := goBody()
					samples = append(samples, d)
					c, b = cc, bb
				}
				slices.Sort(samples)
				lr42Log(t, map[string]any{"type": "native_range", "case": label, "mode": mode, "range": p.class, "n": p.b - p.a, "ns": samples[len(samples)/2], "body_B": b, "calls": c})
			}
			got, sha, e := env.reconstruct(root.Rep, io.Discard)
			if e != nil || got != int64(len(zipBytes)) || sha != sha256.Sum256(zipBytes) {
				t.Fatalf("post-range whole proof %d %x %v", got, sha, e)
			}
		})
	}
}
func TestLR42NativeZIP(t *testing.T) {
	dir, cases := lr42Cases(t)
	var mix []lr42File
	want := os.Getenv("LR42_NATIVE_CASE")
	for _, ca := range cases {
		if want != "" && want != ca.Name && want != "mixed-zip" {
			continue
		}
		if want == "" && (ca.Name == "json-fast" || ca.Name == "fixed-codes" || ca.Name == "random") {
			continue
		}
		plain, comp := lr42Files(t, dir, ca.Name)
		f := lr42File{ca.Name, zip.Deflate, plain, comp}
		if ca.Name == "narrow-text" || ca.Name == "json-default" || ca.Name == "mixed-entropy" {
			mix = append(mix, f)
		}
		if want == "mixed-zip" {
			continue
		}
		t.Run(ca.Name, func(t *testing.T) { lr42NativeCase(t, ca.Name, []lr42File{f}) })
	}
	if want == "" || want == "mixed-zip" {
		raw := make([]byte, 512<<10)
		for i := range raw {
			raw[i] = byte(i)
		}
		t.Run("mixed-zip", func(t *testing.T) {
			lr42NativeCase(t, "mixed-zip", append([]lr42File{{"stored", zip.Store, raw, raw}}, mix...))
		})
	}
}
