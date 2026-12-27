package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestBacklogNativeGitPhysicalRange2059(t *testing.T) {
	for _, format := range []struct {
		id      int
		algo    repGTAlgo
		trailer int
	}{{2053, repGTSHA1, 20}, {2054, repGTSHA256, 32}} {
		t.Run(fmt.Sprint(format.id), func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			var m []struct {
				Mode, File, SHA256 string
				Bytes, Objects     int
				DeltaObjects       int `json:"delta_objects"`
			}
			b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-resume/studies/%d/manifest.json", format.id))
			must(e)
			must(json.Unmarshal(b, &m))
			if len(m) != 2 {
				t.Fatal("two actual native Git producer configurations")
			}
			for _, x := range m {
				t.Run(x.Mode, func(t *testing.T) {
					raw, e := os.ReadFile(x.File)
					must(e)
					sha := sha256.Sum256(raw)
					if len(raw) != x.Bytes || fmt.Sprintf("%x", sha) != x.SHA256 || x.Objects != 565 {
						t.Fatal("actual Git input")
					}
					p, e := repGTParsePackAt(bytes.NewReader(raw), int64(len(raw)), format.algo, repGitLimits())
					must(e)
					_, e = p.Resolve()
					must(e)
					delta := 0
					for _, q := range p.Entries {
						if q.Kind == repGTofsDelta || q.Kind == repGTrefDelta {
							delta++
						}
					}
					if delta != x.DeltaObjects {
						t.Fatal("actual Git delta count")
					}
					s, e := OpenStore(t.TempDir())
					must(e)
					defer s.Close()
					builder := s.newRepBuilder(int64(len(raw)), nil, nil)
					defer builder.close()
					rep, e := builder.encodeGit(bytes.NewReader(raw), int64(len(raw)))
					must(e)
					id, e := builder.finishRep(rep)
					must(e)
					must(builder.flush())
					must(builder.proof(id, int64(len(raw)), sha))
					// Native whole reconstruction control through independent fresh physical source.
					source := s.newRepSource(builder.descs, nil)
					env := &repEnv{Src: source, Limits: repProdLimits}
					var full bytes.Buffer
					n, sum, e := env.reconstruct(id, &full)
					must(e)
					source.close()
					if n != int64(len(raw)) || sum != sha || !bytes.Equal(full.Bytes(), raw) {
						t.Fatal("complete native exact proof")
					}
					t.Logf("actual mode=%s objects=%d delta=%d pack=%d whole-physical-decoded=%d whole-records=%d", x.Mode, x.Objects, delta, len(raw), source.stats.LogicalBytes, source.stats.Chunks)
					for _, shape := range []string{"cold", "warm"} {
						var shared *storeRepSource
						if shape == "warm" {
							shared = s.newRepSource(builder.descs, nil)
						}
						var fetched, records int64
						var fullFetched, fullRecords int64
						for i := 0; i < 64; i++ {
							src := shared
							if src == nil {
								src = s.newRepSource(builder.descs, nil)
							}
							en := &repEnv{Src: src, Limits: repProdLimits}
							call, e := en.open(id)
							must(e)
							off := int64(i*104729+17) % int64(len(raw)-format.trailer-4096)
							if i == 0 {
								off = 0
							}
							if i == 1 {
								off = 8
							}
							if i == 2 {
								off = int64(len(raw) - format.trailer - 4096)
							}
							native, e := repRangeReader(call, off, 4096)
							must(e)
							if native == nil {
								t.Fatal("native direct range absent")
							}
							var out bytes.Buffer
							must(native(&out))
							// Separately price representative complete stock reads
							// against the same exact range; do not mix counters.
							if i < 4 && shape == "cold" {
								stock := s.newRepSource(builder.descs, nil)
								env := &repEnv{Src: stock, Limits: repProdLimits}
								var whole bytes.Buffer
								nn, ss, e := env.reconstruct(id, &whole)
								must(e)
								if nn != int64(len(raw)) || ss != sha || !bytes.Equal(whole.Bytes()[off:off+4096], out.Bytes()) {
									t.Fatal("stock full control")
								}
								stock.close()
								fullFetched += stock.stats.LogicalBytes
								fullRecords += stock.stats.Chunks
							}
							if !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
								t.Fatal("actual exact original PACK range")
							}
							if shared == nil {
								src.close()
								fetched += src.stats.LogicalBytes
								records += src.stats.Chunks
							}
						}
						if shared != nil {
							shared.close()
							fetched = shared.stats.LogicalBytes
							records = shared.stats.Chunks
						}
						t.Logf("actual mode=%s shape=%s requests=64 logical-output=%d fetched-decoded=%d records=%d stock-full-sample-bytes=%d stock-full-sample-records=%d", x.Mode, shape, 64*4096, fetched, records, fullFetched, fullRecords)
					}
					src := s.newRepSource(builder.descs, nil)
					env = &repEnv{Src: src, Limits: repProdLimits}
					c, e := env.open(id)
					must(e)
					for _, q := range [][2]int64{{int64(len(raw) - 1), 1}, {int64(len(raw) - format.trailer - 1), 2}} {
						native, e := repRangeReader(c, q[0], q[1])
						must(e)
						if native != nil {
							t.Fatal("checksum must fall back to whole proof")
						}
					}
					var reconstructed bytes.Buffer
					nn, ss, e := env.reconstruct(id, &reconstructed)
					must(e)
					if nn != int64(len(raw)) || ss != sha || !bytes.Equal(reconstructed.Bytes(), raw) {
						t.Fatal("exact trailer fallback proof")
					}
					// Exact shape corruption is detected before any output. We
					// mutate only this private local loaded descriptor, never CAS.
					originalSize := c.Rep.Size
					c.Rep.Size++
					native, e := repRangeReader(c, 0, 12)
					if e == nil || native != nil {
						t.Fatal("malformed complete physical geometry accepted")
					}
					c.Rep.Size = originalSize
					native, e = repRangeReader(c, 0, 12)
					must(e)
					if native == nil {
						t.Fatal("header range absent")
					}
					if e = native(shortGitWriter2059{}); e != io.ErrShortWrite {
						t.Fatal("short writer", e)
					}
					src.close()
				})
			}
		})
	}
}

type shortGitWriter2059 struct{}

func (shortGitWriter2059) Write(p []byte) (int, error) { return len(p) - 1, nil }
