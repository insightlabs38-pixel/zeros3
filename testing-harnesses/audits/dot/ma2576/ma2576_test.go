package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path"
	"runtime"
	"strings"
	"testing"
	"time"
)

type ma2576Row struct {
	body        []byte
	prefix, ext string
}
type ma2576Archive struct {
	bySHA map[[32]byte]ma2576Row
	order [][32]byte
}

func ma2576Read(t *testing.T, name string) ma2576Archive {
	f, e := os.Open(name)
	mustOK(t, e)
	defer f.Close()
	z, e := gzip.NewReader(f)
	mustOK(t, e)
	defer z.Close()
	tr := tar.NewReader(z)
	out := ma2576Archive{bySHA: map[[32]byte]ma2576Row{}}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if h.Typeflag != tar.TypeReg || h.Size <= 0 {
			continue
		}
		name := h.Name
		if _, tail, ok := strings.Cut(name, "/"); ok {
			name = tail
		}
		top, _, ok := strings.Cut(name, "/")
		if !ok {
			top = "-"
		}
		for offset := int64(0); offset < h.Size; {
			b := make([]byte, min(int64(packPresetMaxRecord), h.Size-offset))
			_, e = io.ReadFull(tr, b)
			mustOK(t, e)
			offset += int64(len(b))
			sha := sha256.Sum256(b)
			if _, ok = out.bySHA[sha]; ok {
				continue
			}
			out.bySHA[sha] = ma2576Row{b, top, strings.ToLower(path.Ext(name))}
			out.order = append(out.order, sha)
		}
	}
	return out
}
func TestMA2576PresetWorkspaceNative(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	older, newer := ma2576Read(t, os.Getenv("MA2576_TRAIN")), ma2576Read(t, os.Getenv("MA2576_TARGET"))
	var batch []compactCandidate
	for _, sha := range newer.order {
		if _, exists := older.bySHA[sha]; exists {
			continue
		}
		v := newer.bySHA[sha]
		batch = append(batch, compactCandidate{sum: sha, size: int64(len(v.body))})
	}
	if len(batch) < 1000 {
		t.Fatal("need real changed records")
	}
	read := func(sha [32]byte) ([]byte, error) {
		v, ok := newer.bySHA[sha]
		if !ok {
			return nil, fmt.Errorf("no record %x", sha)
		}
		return v.body, nil
	}
	fail := func(_ compactCandidate, e error) error { return e }
	var chunks [][]compactCandidate
	for len(batch) > 0 {
		n, raw := 0, int64(0)
		for n < len(batch) && raw+batch[n].size+packRecordBytes <= 2<<20 {
			raw += batch[n].size + packRecordBytes
			n++
		}
		if n == 0 {
			t.Fatal("budget too small")
		}
		chunks = append(chunks, batch[:n])
		batch = batch[n:]
	}
	controls := make([][32]byte, len(chunks))
	for rep := range 3 {
		for i := range 3 {
			arm := (i + rep) % 3
			comp := newPackCompressor()
			if arm == 2 {
				comp.presetWork = &coverWorkspace{}
			}
			var begin, end runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&begin)
			var ns, allocated int64
			presets := 0
			for j, rows := range chunks {
				stamp := time.Now()
				path, staged, err := s.stagePack(tierHot, rows, read, fail, comp)
				mustOK(t, err)
				ns += time.Since(stamp).Nanoseconds()
				_, verified, err := verifyPackFile(path)
				mustOK(t, err)
				if len(verified) != len(staged) {
					t.Fatal("record compare count")
				}
				plain, err := os.ReadFile(path)
				mustOK(t, err)
				sum := sha256.Sum256(plain)
				if rep == 0 && i == 0 {
					controls[j] = sum
				} else if sum != controls[j] {
					t.Fatal("staged byte identity differs", j)
				}
				allocated += allocatedBytes(path)
				for _, en := range verified {
					if en.codec == packCodecPreset {
						presets++
					}
				}
				mustOK(t, os.Remove(path))
			}
			runtime.ReadMemStats(&end)
			if presets == 0 {
				t.Fatal("control did not exercise a preset context")
			}
			retained := 0
			if w := comp.presetWork; w != nil {
				retained = 2*(cap(w.freq)+cap(w.last)) + cap(w.joined)
			}
			t.Logf("MA2576 arm=%d rep=%d packs=%d presets=%d pack_bytes=%d alloc=%d encode_ns=%d retained=%d", arm, rep, len(chunks), presets, allocated, end.TotalAlloc-begin.TotalAlloc, ns, retained)
		}
	}
}
