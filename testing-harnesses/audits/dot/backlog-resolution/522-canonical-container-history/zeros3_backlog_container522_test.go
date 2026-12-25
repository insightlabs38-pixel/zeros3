package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type container522Version struct {
	raw, plain, root             []byte
	rawSHA, plainSHA             [32]byte
	rawDir, plainDir, segmentDir []canon126Chunk
}

func TestBacklogContainerHistory522(t *testing.T) {
	root := filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "elf116-corpus")
	for _, panel := range []struct {
		name  string
		files []string
	}{
		{"ripgrep", []string{"ripgrep-14.1.1-x86_64-unknown-linux-musl.tar.gz", "ripgrep-15.0.0-x86_64-unknown-linux-musl.tar.gz", "ripgrep-15.1.0-x86_64-unknown-linux-musl.tar.gz"}},
		{"zstd", []string{"zstd-1.5.5.tar.gz", "zstd-1.5.6.tar.gz", "zstd-1.5.7.tar.gz"}},
	} {
		t.Run(panel.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			raw, recipe, plain, stack := map[[32]byte][]byte{}, map[[32]byte][]byte{}, map[[32]byte][]byte{}, map[[32]byte][]byte{}
			var vs []container522Version
			var rootBytes, rawDirs, plainDirs, stackDirs int64
			var analysisCPU, matcherCPU time.Duration
			for i, n := range panel.files {
				data, e := os.ReadFile(filepath.Join(root, n))
				if e != nil {
					t.Fatal(e)
				}
				v := container522Version{raw: data, rawSHA: sha256.Sum256(data)}
				v.rawDir = canon126Chunks(t, data, raw)
				rawDirs += int64(len(canon126Directory(v.rawDir, v.rawSHA)))
				man := manifestV1{ManifestUUID: "container522-" + n, ObjectSHA256: hex.EncodeToString(v.rawSHA[:]), TotalLength: int64(len(data))}
				cpu := heat93CPU()
				r, c, e := s.repConstructCanon(man, bytes.NewReader(data), 0, recipe, false)
				analysisCPU += heat93CPU() - cpu
				if e != nil {
					t.Logf("native canonical unsupported family=%s file=%s err=%v", panel.name, n, e)
					return
				}
				v.plain = make([]byte, c.Size)
				size, e := c.File.ReadAt(v.plain, 0)
				v.plainSHA = c.SHA
				c.close()
				if size != len(v.plain) || (e != nil && e != io.EOF) || sha256.Sum256(v.plain) != v.plainSHA {
					t.Fatal("plain proof")
				}
				v.root, e = r.marshal()
				if e != nil {
					t.Fatal(e)
				}
				rootBytes += int64(len(v.root))
				v.plainDir = canon126Chunks(t, v.plain, plain)
				plainDirs += int64(len(canon126Directory(v.plainDir, v.plainSHA)))
				if i == 0 {
					v.segmentDir = canon126Chunks(t, v.plain, stack)
					stackDirs += int64(len(canon126Directory(v.segmentDir, v.plainSHA)))
				} else {
					p := vs[i-1]
					cpu = heat93CPU()
					idx, e := dwDcoreBuildIndex([][]byte{p.plain}, dwDcoreDefaultParams())
					if e != nil {
						t.Fatal(e)
					}
					ops := idx.Match(v.plain)
					b := hsEncode(xdBaseRef{p.plainSHA, int64(len(p.plain))}, xdBaseRef{v.plainSHA, int64(len(v.plain))}, ops, func(b []byte) (byte, []byte) { return jhPack(b, false) })
					matcherCPU += heat93CPU() - cpu
					if len(b) == 0 {
						t.Logf("native segment outside bounds family=%s file=%s", panel.name, n)
						return
					}
					v.segmentDir = canon126Chunks(t, b, stack)
					stackDirs += int64(len(canon126Directory(v.segmentDir, sha256.Sum256(b))))
					t.Logf("family=%s file=%s raw=%d plain=%d root=%d segment=%d original_sha=%x", panel.name, n, len(data), len(v.plain), len(v.root), len(b), v.rawSHA)
				}
				vs = append(vs, v)
			}
			// Charge recipe records once in each canonical pack, not as an uncounted side channel.
			for k, v := range recipe {
				plain[k] = v
				stack[k] = v
			}
			rawR, rawSz, _, rawEnc, rawDec := canon126Pack(t, s, raw, true)
			plainR, plainSz, _, plainEnc, plainDec := canon126Pack(t, s, plain, true)
			stackR, stackSz, _, stackEnc, stackDec := canon126Pack(t, s, stack, true)
			base := canon126Join(t, vs[0].segmentDir, stackR)
			var segs []byte
			for i, v := range vs {
				if !bytes.Equal(canon126Join(t, v.rawDir, rawR), v.raw) {
					t.Fatal("raw exact")
				}
				if i > 0 {
					segs = append(segs, canon126Join(t, v.segmentDir, stackR)...)
				}
				var reconstructed []byte
				if i == 0 {
					reconstructed = base
				} else {
					h, e := hsOpenStack(hsBytes(segs), int64(len(segs)))
					if e != nil {
						t.Fatal(e)
					}
					e = h.walk(0, 0, int64(len(v.plain)), jhMaxSteps, func(lit []byte, off, n int64) {
						if lit != nil {
							reconstructed = append(reconstructed, lit...)
						} else {
							reconstructed = append(reconstructed, base[off:off+n]...)
						}
					})
					if e != nil {
						t.Fatal(e)
					}
				}
				if !bytes.Equal(reconstructed, v.plain) {
					t.Fatal("native stack plain exact")
				}
				for _, arm := range []struct {
					name    string
					records map[[32]byte][]byte
					body    []byte
				}{{"canonical-cdc", plainR, canon126Join(t, v.plainDir, plainR)}, {"canonical-stack", stackR, reconstructed}} {
					rt, e := unmarshalRepRoot(v.root)
					if e != nil {
						t.Fatal(e)
					}
					source := s.newRepSource(rt.Descs, nil)
					source.mem = arm.records
					env := &repEnv{Src: source, Limits: repProdLimits, Body: func(id [32]byte, z int64) (io.ReaderAt, error) {
						if id != v.plainSHA || z != int64(len(arm.body)) {
							return nil, errRepMissing
						}
						return bytes.NewReader(arm.body), nil
					}}
					cpu := heat93CPU()
					n, h, e := env.reconstruct(rt.Rep, io.Discard)
					if e != nil || n != int64(len(v.raw)) || h != v.rawSHA {
						t.Fatalf("%s original bytes proof %v", arm.name, e)
					}
					proof := heat93CPU() - cpu
					rng := rand.New(rand.NewPCG(522, uint64(i)))
					for range 3 {
						off := rng.Int64N(int64(len(v.raw)) - 4096 + 1)
						call, e := env.open(rt.Rep)
						if e != nil {
							t.Fatal(e)
						}
						rr, e := repRangeReader(call, off, 4096)
						if e != nil {
							t.Fatal(e)
						}
						var out bytes.Buffer
						e = rr(&out)
						if e != nil || !bytes.Equal(out.Bytes(), v.raw[off:off+4096]) {
							t.Fatalf("original range %v", e)
						}
					}
					t.Logf("family=%s version=%d arm=%s original_proofCPU=%s exact_ranges=3", panel.name, i, arm.name, proof)
				}
			}
			t.Logf("family=%s versions=%d raw_total=%d canon_cdc_total=%d canon_stack_total=%d recipes=%d root_bytes=%d raw_packCPU=%s/%s plain_packCPU=%s/%s stack_packCPU=%s/%s canonical_analysisCPU=%s match_segmentCPU=%s", panel.name, len(vs), rawSz+rawDirs, plainSz+plainDirs+rootBytes, stackSz+stackDirs+rootBytes, len(recipe), rootBytes, rawEnc, rawDec, plainEnc, plainDec, stackEnc, stackDec, analysisCPU, matcherCPU)
		})
	}
}
