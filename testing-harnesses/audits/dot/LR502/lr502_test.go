package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
)

func lr502Templates(train []manifestV1, limit int) []byte {
	freq := map[string]int{}
	for _, m := range train {
		chunks := make([][]byte, len(m.Metadata))
		for i, item := range m.Metadata {
			chunks[i] = appendManifestString(appendManifestString(nil, item.Key), item.Value)
		}
		seen := map[string]bool{}
		for i := range chunks {
			set := []byte{}
			for j := i; j < min(i+3, len(chunks)); j++ {
				set = append(set, chunks[j]...)
				seen[string(set)] = true
			}
		}
		for k := range seen {
			freq[k]++
		}
	}
	type pair struct {
		k string
		s int
	}
	var rank []pair
	for k, n := range freq {
		if n >= 3 {
			rank = append(rank, pair{k, len(k) * (n - 2)})
		}
	}
	sort.Slice(rank, func(i, j int) bool {
		if rank[i].s == rank[j].s {
			return rank[i].k < rank[j].k
		}
		return rank[i].s > rank[j].s
	})
	var dst []byte
	for _, x := range rank {
		if len(x.k) <= limit-len(dst) && !bytes.Contains(dst, []byte(x.k)) {
			dst = append([]byte(x.k), dst...)
		}
	}
	return dst
}

func lr502Real(t *testing.T) []manifestV1 {
	d := os.Getenv("LR502_WORKSPACE")
	fn := filepath.Join(d, "lr442/inputs/libpng-1.6.51.tar.gz")
	raw, e := os.ReadFile(fn)
	mustOK(t, e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "b1872484c1c5c70acc79cbb15fb366df954fa8d5dacbe7f729d858902d17933c" {
		t.Fatal("wrong release archive")
	}
	z, e := gzip.NewReader(bytes.NewReader(raw))
	mustOK(t, e)
	defer z.Close()
	tr := tar.NewReader(z)
	var out []manifestV1
	have := map[[32]byte]bool{}
	for {
		f, e := tr.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if !f.FileInfo().Mode().IsRegular() || f.Size < 16 || f.Size > cdcMaxChunkSize {
			continue
		}
		b, e := io.ReadAll(tr)
		mustOK(t, e)
		sum := sha256.Sum256(b)
		if have[sum] {
			continue
		}
		have[sum] = true
		m := lr501Manifest(len(out), "lean")
		m.ETag = fmt.Sprintf("%x", md5.Sum(b))
		m.ObjectSHA256 = fmt.Sprintf("%x", sum)
		m.Chunks = []chunkRef{{SHA256: m.ObjectSHA256, Length: f.Size}}
		m.TotalLength = f.Size
		file := strings.TrimPrefix(f.Name, "libpng-1.6.51/")
		ext := filepath.Ext(file)
		switch ext {
		case ".c", ".h":
			m.ContentType = "text/x-c"
		case ".png":
			m.ContentType = "image/png"
		case ".txt":
			m.ContentType = "text/plain"
		}
		m.Metadata = sortedMetadataKV(map[string]string{
			"archive-family": "libpng", "release-vintage": "1.6.51",
			"member-extension": ext, "member-parent": filepath.Dir(file),
			"source-kind": "pinned-release-archive",
		})
		out = append(out, m)
	}
	return out
}

func TestLR502SmallExistingPresetDictionaries(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	for _, name := range []string{"repeated", "mixed", "lean", "shifted", "libpng-derived"} {
		var train []manifestV1
		var real []manifestV1
		trainName := name
		if name == "shifted" {
			trainName = "repeated"
		}
		if name == "libpng-derived" {
			real = lr502Real(t)
			if len(real) < 384 {
				t.Fatal("insufficient real source records")
			}
			train = real[:128]
		} else {
			for i := 0; i < 256; i++ {
				train = append(train, lr501Manifest(i, trainName))
			}
		}
		var trainRaw [][]byte
		for _, m := range train {
			d, e := encodeCompactManifest(m)
			mustOK(t, e)
			trainRaw = append(trainRaw, d)
		}
		var words []byte
		for _, v := range lr501Table(train) {
			words = append(bytes.Clone(v), words...)
		}
		ctxs := [][]byte{nil, words, lr502Templates(train, 768), coverPackDict(trainRaw, 4096)}
		for _, n := range []int{128, 512, 2048} {
			if real != nil && n > len(real)-128 {
				continue
			}
			records := map[[32]byte][]byte{}
			var cs []compactCandidate
			for i := 0; i < n; i++ {
				var m manifestV1
				if real != nil {
					m = real[128+i*(len(real)-128)/n]
				} else {
					m = lr501Manifest(i+4096, name)
				}
				b, e := encodeCompactManifest(m)
				mustOK(t, e)
				h := sha256.Sum256(b)
				records[h] = b
				cs = append(cs, compactCandidate{sum: h, size: int64(len(b))})
			}
			read := func(h [32]byte) ([]byte, error) {
				b := records[h]
				if b == nil {
					return nil, errors.New("missing encoded input")
				}
				return b, nil
			}
			var stable [4][32]byte
			for r := 0; r < 3; r++ {
				for j := 0; j < 4; j++ {
					arm := (r + j) % 4
					c := newBlockCompressor(true, 0)
					c.prefix = ctxs[arm]
					start := time.Now()
					p, es, e := s.stagePack(tierHot, cs, read, func(_ compactCandidate, e error) error { return e }, c)
					elapsed := time.Since(start)
					mustOK(t, e)
					b, e := os.ReadFile(p)
					mustOK(t, e)
					id := sha256.Sum256(b)
					if r == 0 {
						stable[arm] = id
					} else if stable[arm] != id {
						t.Fatal("same arm selected a different native pack")
					}
					proof, pe, e := verifyPackFile(p)
					mustOK(t, e)
					if len(es) != len(pe) || proof.size != int64(len(b)) {
						t.Fatal("incomplete native verification")
					}
					emit, count, dict := 0, 0, 0
					for _, e := range pe {
						if e.codec == packCodecPreset {
							emit++
						}
						if e.codec == packCodecPresetDict && dict == 0 {
							dict = int(e.logical)
						}
						if !isPackDict(e.codec) {
							if data, ok := records[e.sha]; !ok || len(data) != int(e.logical) {
								t.Fatal("inexact manifest identity")
							}
							count++
						}
					}
					if count != n {
						t.Fatal("not all manifests retained")
					}
					st, e := os.Stat(p)
					mustOK(t, e)
					fs, ok := st.Sys().(*syscall.Stat_t)
					if !ok {
						t.Fatal("no file allocation receipt")
					}
					mustOK(t, os.Remove(p))
					t.Logf("LR502 cohort=%s n=%d pair=%d arm=%d offered=%d dict=%d presets=%d file=%d blocks=%d ns=%d id=%x",
						name, n, r, arm, len(ctxs[arm]), dict, emit, len(b), fs.Blocks*512, elapsed.Nanoseconds(), id[:8])
				}
			}
		}
	}
}
