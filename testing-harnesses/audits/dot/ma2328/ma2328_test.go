//go:build linux

package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"
)

var ma2328Sink uint64
var ma2328Keep *remoteReadIndex

type ma2328Sample struct {
	tag string
	in  []byte
}

func TestMA2328SidecarLayouts(t *testing.T) {
	g1CDCSpecific(t, "layout")
	oldSmall, oldNative := smallObjectSegments, nativeColdRecords
	smallObjectSegments, nativeColdRecords = false, true
	defer func() {
		smallObjectSegments, nativeColdRecords = oldSmall, oldNative
		ma2328Layout.Store(0)
		ma2328Keep = nil
	}()
	rng := rand.New(rand.NewPCG(2328, 20261212))
	for _, source := range []string{"nginx-1.28.3.tar.gz", "zstd-1.5.7.tar.gz"} {
		t.Run(source, func(t *testing.T) {
			f, e := os.Open(filepath.Join(os.Getenv("LR631_CORPUS"), source))
			mustOK(t, e)
			g, e := gzip.NewReader(f)
			mustOK(t, e)
			raw, e := io.ReadAll(g)
			mustOK(t, e)
			mustOK(t, g.Close())
			mustOK(t, f.Close())
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			for i := range 32 {
				at := i * (len(raw) - (260 << 10)) / 31
				_, e := s.PutObject("b", fmt.Sprintf("k%02d", i), raw[at:at+(260<<10)], "application/octet-stream", nil)
				mustOK(t, e)
			}
			s.sealSegments()
			mustOK(t, s.Close())
			_, e = tierMove(dir, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, e)
			res, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, Tier: "cold"})
			mustOK(t, e)
			if res.PacksRewritten == 0 {
				t.Fatal("no cold packs rewritten")
			}
			backend := newDF22Remote(t)
			serving := df23Offload(t, dir, backend, "")
			var samples []ma2328Sample
			var rows []remoteReadEntry
			for _, pack := range serving.packSnap().packs {
				b := remoteBodyAt(pack.path)
				if b == nil || b.side.ReadIndexBytes == 0 {
					continue
				}
				f, e := os.Open(pack.path)
				mustOK(t, e)
				in := make([]byte, b.side.ReadIndexBytes)
				_, e = f.ReadAt(in, packHeaderSize)
				mustOK(t, e)
				mustOK(t, f.Close())
				sum := sha256.Sum256(in)
				if hex.EncodeToString(sum[:]) != b.side.ReadIndexSHA256 {
					t.Fatal("unexpected sidecar bytes")
				}
				ma2328Layout.Store(0)
				old, e := parseRemoteReadIndex(in)
				mustOK(t, e)
				rows = append(rows, old.entries...)
				samples = append(samples, ma2328Sample{fmt.Sprintf("native%02d", len(samples)), in})
			}
			mustOK(t, serving.Close())
			if len(rows) == 0 {
				t.Fatal("no genuine sidecar data")
			}
			natives := append([]ma2328Sample(nil), samples...)
			for _, n := range []int{4096, 65536} {
				const h, d = remoteReadIndexHeader, remoteReadIndexEntry
				hdr := make([]byte, h+n*d)
				copy(hdr, samples[0].in[:h])
				binary.LittleEndian.PutUint32(hdr[8:12], uint32(n))
				body := make([]byte, 0, n*80)
				for i := range n {
					row := rows[i%len(rows)]
					field := hdr[h+i*d:]
					binary.LittleEndian.PutUint64(field, 17+uint64(i)*256)
					field[8] = row.kind
					binary.LittleEndian.PutUint32(field[12:16], uint32(len(row.data)))
					body = append(body, row.data...)
				}
				samples = append(samples, ma2328Sample{fmt.Sprintf("synthetic%d", n), append(hdr, body...)})
			}
			for _, sample := range samples {
				ma2328Layout.Store(0)
				baseline, e := parseRemoteReadIndex(sample.in)
				mustOK(t, e)
				for _, mode := range []uint32{1, 3} {
					ma2328Layout.Store(mode)
					idx, e := parseRemoteReadIndex(sample.in)
					mustOK(t, e)
					for _, row := range baseline.entries {
						hit, ok := idx.find(row.off)
						if !ok || hit.off != row.off || hit.kind != row.kind || cap(hit.data) != len(hit.data) || !bytes.Equal(hit.data, row.data) {
							t.Fatalf("changed row %s %d arm %d", sample.tag, row.off, mode)
						}
					}
					if _, ok := idx.find(baseline.entries[len(baseline.entries)-1].off + 1); ok {
						t.Fatal("unexpected end hit")
					}
				}
				keys := make([]uint64, 65536)
				for i := range keys {
					keys[i] = baseline.entries[rng.IntN(len(baseline.entries))].off
					if i%3 == 0 {
						keys[i]++
					}
				}
				var want uint64
				for _, k := range keys {
					hit, ok := baseline.find(k)
					if ok {
						want += hit.off + uint64(hit.kind) + uint64(len(hit.data))
					}
				}
				for rep := range 7 {
					for pos := range 4 {
						mode := uint32((rep + pos) % 4)
						ma2328Layout.Store(mode)
						n := len(baseline.entries)
						count := max(4, min(256, 524288/n))
						var m0, m1 runtime.MemStats
						runtime.ReadMemStats(&m0)
						cpu := df72CPU()
						for range count {
							r, e := parseRemoteReadIndex(sample.in)
							mustOK(t, e)
							ma2328Keep = r
						}
						parseCPU := df72CPU() - cpu
						runtime.ReadMemStats(&m1)
						idx := ma2328Keep
						resident := uintptr(cap(idx.entries))*unsafe.Sizeof(remoteReadEntry{}) + uintptr(cap(idx.starts))*unsafe.Sizeof(int(0)) + uintptr(cap(idx.offsets))*unsafe.Sizeof(uint64(0))
						cpu = df72CPU()
						var acc uint64
						for range 4 {
							for _, k := range keys {
								hit, ok := idx.find(k)
								if ok {
									acc += hit.off + uint64(hit.kind) + uint64(len(hit.data))
								}
							}
						}
						lookCPU := df72CPU() - cpu
						if acc != 4*want {
							t.Fatal("hit/miss sequence changed", sample.tag, mode, acc, want)
						}
						ma2328Sink ^= acc
						t.Logf("MA2328 row source=%s fixture=%s entries=%d sidebytes=%d rep=%d mode=%d parse_n=%d keys=%d dirbytes=%d parsecpu=%d parsealloc=%d parsemalloc=%d lookupcpu=%d fingerprint=%d", source, sample.tag, n, len(sample.in), rep, mode, count, 4*len(keys), resident, parseCPU, m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs, lookCPU, acc)
					}
				}
			}
			for _, sample := range natives {
				for _, n := range []int{0, remoteReadIndexHeader - 1, len(sample.in) - 1} {
					for _, mode := range []uint32{0, 1, 3} {
						ma2328Layout.Store(mode)
						if _, e := parseRemoteReadIndex(sample.in[:n]); e == nil {
							t.Fatal("accepted incomplete bytes", mode, n)
						}
					}
				}
			}
		})
	}
}
