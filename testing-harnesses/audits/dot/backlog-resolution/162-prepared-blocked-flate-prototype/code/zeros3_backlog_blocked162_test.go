package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Test-only prepared encoder preserving native blocked DEFLATE framing, raw
// per-block fallback and exact digest table. No changes to the decoder.
func blocked162Prepared(out []byte, data []byte, log uint8, d *packDict, e *pdEncoder) ([]byte, bool) {
	bs := 1 << log
	n := (len(data) + bs - 1) / bs
	if n < 2 || n > 0xffff {
		return nil, false
	}
	limit := len(data) - max(1, len(data)/16)
	out = slices.Grow(out[:0], packBlockHeader+n*packBlockEntry+len(data))[:packBlockHeader+n*packBlockEntry]
	out[0], out[1] = log, 0
	binary.LittleEndian.PutUint16(out[2:4], uint16(n))
	copy(out[4:36], d.sha[:])
	ctx := d.deflateContext()
	for i := range n {
		q := data[i*bs : min(len(data), (i+1)*bs)]
		at := len(out)
		z, ok := e.Encode(out, ctx, q, len(q)-1)
		var l uint32
		if !ok {
			out = append(out[:at], q...)
			l = uint32(len(q)) | packBlockRaw
		} else {
			out = z
			l = uint32(len(out) - at)
		}
		p := out[packBlockHeader+i*packBlockEntry:]
		binary.LittleEndian.PutUint32(p, l)
		h := sha256.Sum256(q)
		copy(p[4:36], h[:])
		if len(out) > limit {
			return nil, false
		}
	}
	return out, true
}
func blocked162Directory(t *testing.T, dir string) []byte {
	t.Helper()
	var b []byte
	e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		if len(b) >= 4<<20 {
			return filepath.SkipAll
		}
		q, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		b = append(b, q...)
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestBacklogBlocked162(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	for _, f := range []struct {
		name, p string
		dir     bool
	}{
		{"owner-source", "base139/zeros3.go", false},
		{"structured-holdout", "ref72-structured/cldr-numbers", true},
		{"elf-holdout", "exe71/410606201f1b97f87b007ecedd0cd6629031b185/zeros3", false},
	} {
		t.Run(f.name, func(t *testing.T) {
			var data []byte
			var e error
			if f.dir {
				data = blocked162Directory(t, filepath.Join(root, f.p))
			} else {
				data, e = os.ReadFile(filepath.Join(root, f.p))
				if e != nil {
					t.Fatal(e)
				}
			}
			if len(data) < 2<<20 {
				t.Fatalf("held fixture short %d", len(data))
			}
			data = data[:min(4<<20, len(data))]
			var rows [][]byte
			var batch []compactCandidate
			seen := map[[32]byte]bool{}
			for off := 0; off+64<<10 <= len(data); off += 64 << 10 {
				q := data[off : off+64<<10]
				h := sha256.Sum256(q)
				if !seen[h] {
					seen[h] = true
					rows = append(rows, q)
					batch = append(batch, compactCandidate{sum: h, size: int64(len(q))})
				}
			}
			if len(rows) < 24 {
				t.Fatal("distinct sample too small")
			}
			t.Logf("sample raw=%d records=%d hash=%x", len(data), len(rows), sha256.Sum256(data))
			for _, contextName := range []string{"legacy", "cover"} {
				var dict []byte
				if contextName == "legacy" {
					dict = trainPackDict(rows)
				} else {
					dict = coverPackDict(rows, packDictMaxBytes)
				}
				if dict == nil {
					t.Fatal("expected context")
				}

				// Both contexts are actual pack-local context bytes; shared index prep is included once per actual staged pack.
				for _, log := range []uint8{12, 13, 14, 15} {
					t.Run(fmt.Sprintf("%s/%d", contextName, log), func(t *testing.T) {
						for rep := 0; rep < 3; rep++ {
							for k := 0; k < 2; k++ {
								prepared := (rep+k)%2 == 1
								d := &packDict{data: dict, sha: sha256.Sum256(dict), copySHA: sha256.Sum256(append([]byte(packDictCopyMagic), dict...))}
								s, e := OpenStore(t.TempDir())
								if e != nil {
									t.Fatal(e)
								}
								comp := newPackCompressor()
								comp.blockLog = log
								comp.blk = d
								at, cpu := time.Now(), heat93CPU()
								p, e := s.newPackBuilder(tierWarm, nil, len(batch)+2)
								if e != nil {
									t.Fatal(e)
								}
								p.addEncoded(d.sha, len(d.data), d.data, packCodecDict)
								var enc pdEncoder
								var buf []byte
								var blocked int
								for i, q := range rows {
									var z []byte
									var codec byte
									if prepared {
										var ok bool
										buf, ok = blocked162Prepared(buf, q, log, d, &enc)
										if ok {
											z, codec = buf, packCodecBlocked
										} else {
											z, codec = comp.encodeAlone(q)
										}
									} else {
										z, codec = comp.encode(q)
									}
									if codec == packCodecBlocked {
										blocked++
									}
									p.addEncoded(batch[i].sum, len(q), z, codec)
								}
								p.addDictCopy(d, packCodecDict)
								path, _, e := p.Finish()
								if e != nil {
									t.Fatal(e)
								}
								wall, used := time.Since(at), heat93CPU()-cpu
								info, entries, e := verifyPackFile(path)
								if e != nil {
									t.Fatal(e)
								}
								count := 0
								for _, x := range entries {
									if !isPackDict(x.codec) {
										if !seen[x.sha] {
											t.Fatal("record identity")
										}
										count++
									}
								}
								if count != len(rows) {
									t.Fatal("record count")
								}
								t.Logf("prepared=%t rep=%d pack=%d blocked=%d CPU=%s wall=%s", prepared, rep, info.size, blocked, used, wall)
								if e = s.Close(); e != nil {
									t.Fatal(e)
								}
							}
						}
					})
				}
			}
		})
	}
}
