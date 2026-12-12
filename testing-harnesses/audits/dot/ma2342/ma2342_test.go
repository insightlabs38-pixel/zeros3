//go:build linux

package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

type ma2338Counter struct {
	src      io.ReaderAt
	calls, n int64
}

func (f *ma2338Counter) ReadAt(p []byte, off int64) (int, error) {
	n, e := f.src.ReadAt(p, off)
	f.calls++
	f.n += int64(n)
	return n, e
}

func TestMA2342ExactSidecarArena(t *testing.T) {
	g1CDCSpecific(t, "layout")
	oldSmall, oldNative := smallObjectSegments, nativeColdRecords
	smallObjectSegments, nativeColdRecords = false, true
	defer func() { smallObjectSegments, nativeColdRecords = oldSmall, oldNative; ma2338Direct.Store(0) }()
	for _, source := range []string{"nginx-1.28.3.tar.gz", "zstd-1.5.7.tar.gz", "synthetic-raw"} {
		t.Run(source, func(t *testing.T) {
			var dir string
			if source == "synthetic-raw" {
				dir, _ = df22Store(t, 8, 1_200_000)
			} else {
				f, e := os.Open(filepath.Join(os.Getenv("LR631_CORPUS"), source))
				mustOK(t, e)
				z, e := gzip.NewReader(f)
				mustOK(t, e)
				data, e := io.ReadAll(z)
				mustOK(t, e)
				mustOK(t, z.Close())
				mustOK(t, f.Close())
				bodies := map[string][]byte{}
				for i := range 28 {
					at := i * (len(data) - (260 << 10)) / 27
					bodies[fmt.Sprintf("k%02d", i)] = data[at : at+(260<<10)]
				}
				dir = df23Native(t, bodies)
			}
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			fixture := 0
			for _, p := range s.packSnap().packs {
				if p.open || p.tier != tierCold {
					continue
				}
				f, e := os.Open(p.path)
				mustOK(t, e)
				wrapper := &ma2338Counter{src: f}
				ma2338Direct.Store(0)
				probe, e := buildRemoteReadIndex(wrapper, p.size, p.id, 0)
				mustOK(t, e)
				if len(probe) == 0 {
					mustOK(t, f.Close())
					continue
				}
				idx, e := parseRemoteReadIndex(probe)
				mustOK(t, e)
				tables, dicts, raw := 0, 0, 0
				for _, row := range idx.entries {
					switch row.kind {
					case remoteReadRaw:
						raw++
					case remoteReadTable:
						tables++
					case remoteReadRecord:
						dicts++
					}
				}
				if source != "synthetic-raw" && (tables == 0 || dicts == 0) {
					mustOK(t, f.Close())
					continue
				}
				if source == "synthetic-raw" && raw == 0 {
					mustOK(t, f.Close())
					continue
				}
				fixture++
				for _, align := range []int64{0, 12345} {
					ma2338Direct.Store(0)
					wrapper.calls, wrapper.n = 0, 0
					base, e := buildRemoteReadIndex(wrapper, p.size, p.id, align)
					mustOK(t, e)
					calls, n := wrapper.calls, wrapper.n
					for rep := range 7 {
						for arm := range 4 {
							mode := []int{0, 3, 2, 4}[(rep+arm)%4]
							ma2338Direct.Store(uint32(mode))
							wrapper.calls, wrapper.n = 0, 0
							var m0, m1 runtime.MemStats
							runtime.ReadMemStats(&m0)
							cpu := df72CPU()
							const rounds = 8
							var out []byte
							for range rounds {
								out, e = buildRemoteReadIndex(wrapper, p.size, p.id, align)
								mustOK(t, e)
								if !bytes.Equal(out, base) {
									t.Fatal("sidecar bytes changed", align, mode, fixture)
								}
							}
							cpu = df72CPU() - cpu
							runtime.ReadMemStats(&m1)
							wantCalls, wantBytes := rounds*calls, rounds*n
							if mode == 3 || mode == 4 {
								wantCalls -= int64(rounds * tables)
								wantBytes -= int64(rounds * tables * packBlockHeader)
							}
							if wrapper.calls != wantCalls || wrapper.n != wantBytes {
								t.Fatal("physical reads changed", align, mode, fixture)
							}
							t.Logf("MA2342 row source=%s fixture=%d align=%d rep=%d mode=%d tables=%d dicts=%d raw=%d output=%d rounds=%d calls=%d read=%d cpu=%d alloc=%d allocs=%d", source, fixture, align, rep, mode, tables, dicts, raw, len(out), rounds, wrapper.calls, wrapper.n, cpu, m1.TotalAlloc-m0.TotalAlloc, m1.Mallocs-m0.Mallocs)
						}
					}
				}
				mustOK(t, f.Close())
				if fixture == 2 {
					break
				}
			}
			if fixture == 0 {
				t.Fatal("failed to produce representative read-index data", source)
			}
		})
	}
}
