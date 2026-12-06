package main

import (
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func ma185Body(shape string) []byte {
	b := make([]byte, 24<<20)
	x := uint64(0xbad9610)
	for i := range b {
		if shape == "raw" || shape == "mixed" && (i>>20)%2 == 1 || shape == "moderate" && i%64 < 32 {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			b[i] = byte(x)
		} else {
			b[i] = byte((i % 23) + (i >> 16))
		}
	}
	return b
}
func TestMA185PackedRangeOwnership(t *testing.T) {
	for _, shape := range []string{"raw", "compressed", "moderate", "mixed", "real-tar"} {
		t.Run(shape, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("read"); e != nil {
				t.Fatal(e)
			}
			b := ma185Body(shape)
			if shape == "real-tar" {
				src := os.Getenv("LR119_CORPUS")
				if src == "" {
					t.Skip("set LR119_CORPUS for real archives")
				}
				f, e := os.Open(filepath.Join(src, "curl-8.13.0.tar.gz"))
				if e != nil {
					t.Fatal(e)
				}
				zr, e := gzip.NewReader(f)
				if e != nil {
					t.Fatal(e)
				}
				raw, e := io.ReadAll(io.LimitReader(zr, int64(len(b))))
				zr.Close()
				f.Close()
				if e != nil || len(raw) == 0 {
					t.Fatal(e)
				}
				for off := 0; off < len(b); off += len(raw) {
					copy(b[off:], raw)
				}
			}

			oldMin := directPackMinBytes
			directPackMinBytes = 1 << 60
			defer func() { directPackMinBytes = oldMin }()
			if _, e = s.PutObject("read", "me", b, "application/octet-stream", nil); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if _, e = compactStore(dir, compactOptions{TargetBytes: 16 << 20, MinBytes: 256 << 10, Compress: shape != "raw", Layout: layoutLocality}); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			entry, e := s.objFind("read", "me")
			if e != nil || entry == nil {
				t.Fatal(e)
			}
			sm, e := s.loadServedManifest(entry.manifestUUID, entry.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			for _, cut := range []bool{false, true} {
				rng := byteRange{start: 0, end: int64(len(b)) - 1}
				if cut {
					rng.start = 171
					rng.end = 8<<20 + 273
				}
				truth := sha256.Sum256(b[rng.start : rng.end+1])
				// Cancel a request with verified workers already queued but no consumer yet.

				s.pipeStreams.Add(1)
				stopped := s.newPipeReader(sm, rng)
				stopped.fill()
				stopped.close()
				if stopped.inflight != 0 || s.pipeStreams.Load() != 0 {
					t.Fatal("cancelled read retained ownership")
				}

				for rep := range 6 {
					for step := range 1 {
						mode := step

						runtime.GC()
						s.pipeStreams.Add(1)
						p := s.newPipeReader(sm, rng)
						at := time.Now()
						p.fill()
						for _, task := range p.queue {
							<-task.done
						}
						firstNS := time.Since(at).Nanoseconds()
						buf, arena, rawJobs, packJobs := 0, 0, 0, 0
						for _, task := range p.queue {
							if task.pr != nil {
								hasRaw := false
								for _, loc := range task.locs {
									if loc.codec == packCodecRaw {
										hasRaw = true
										break
									}
								}
								if hasRaw && cap(task.pr.buf) == 0 {
									p.close()
									t.Fatal("raw view lost its backing buffer")
								}
								if !hasRaw && os.Getenv("MA185_SELECTED") == "1" && cap(task.pr.buf) != 0 {
									p.close()
									t.Fatal("decoded scratch was not returned")
								}

								buf += cap(task.pr.buf)
								arena += cap(task.pr.arena)
								packJobs++
								for _, loc := range task.locs {
									if loc.codec == packCodecRaw {
										rawJobs++
										break
									}
								}
							}
						}
						if (shape == "compressed" || shape == "moderate") && (rawJobs != 0 || arena == 0) {
							p.close()
							t.Fatal("compression fixture did not exercise decoded arenas", rawJobs, arena)
						}
						if packJobs == 0 {
							p.close()
							t.Fatal("no packed tasks in profile", shape)
						}
						logical := p.inflight
						whole := sha256.New()
						total := int64(0)
						for {
							data, e := p.next()
							if e == io.EOF {
								break
							}
							if e != nil {
								p.close()
								t.Fatal(e)
							}
							whole.Write(data)
							total += int64(len(data))
						}
						elapsed := time.Since(at).Nanoseconds()
						var got [32]byte
						whole.Sum(got[:0])
						p.close()
						if got != truth || total != rng.end-rng.start+1 || p.inflight != 0 || s.pipeStreams.Load() != 0 {
							t.Fatal("range or close parity failed", shape, cut, mode, logical)
						}
						fmt.Printf("MA185HOLD %s %t %d %d %d %d %d %d %d %d %d\n", shape, cut, rep, mode, packJobs, rawJobs, logical, buf, arena, firstNS, elapsed)
					}
				}
			}
		})
	}
}
