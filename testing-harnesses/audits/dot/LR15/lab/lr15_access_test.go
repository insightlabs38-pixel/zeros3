package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLR15AccessAttribution(t *testing.T) {
	for _, fam := range []string{"go", "kube", "python"} {
		t.Run(fam, func(t *testing.T) {
			rows := lr15Corpus(t, fam)
			rows = rows[:min(len(rows), 16384)]
			s, e := lr15Build(lr15Desc(rows))
			if e != nil {
				t.Fatal(e)
			}
			p := lr15Join(s.pages, false)
			tmp := t.TempDir()
			files := make(map[lr15Digest]*os.File, len(s.pages))
			phys := lr15Round(len(s.index))
			logical := len(s.index)
			for k, data := range s.pages {
				name := filepath.Join(tmp, hex.EncodeToString(k[:]))
				if e := os.WriteFile(name, data, 0600); e != nil {
					t.Fatal(e)
				}
				f, e := os.Open(name)
				if e != nil {
					t.Fatal(e)
				}
				t.Cleanup(func() { f.Close() })
				files[k] = f
				b, ph := lr15Stat(t, name)
				logical += b
				phys += ph
			}
			packedPath := filepath.Join(tmp, "pack")
			prefix := append(bytes.Clone(s.index), p.root[:]...)
			prefix = append(prefix, p.directory...)
			if e := os.WriteFile(packedPath, append(prefix, p.body...), 0600); e != nil {
				t.Fatal(e)
			}
			store, e := os.Open(packedPath)
			if e != nil {
				t.Fatal(e)
			}
			defer store.Close()
			expectedTop := make([]byte, len(prefix))
			if _, e := store.ReadAt(expectedTop, 0); e != nil || !bytes.Equal(prefix, expectedTop) {
				t.Fatal(e)
			}
			packLogical, packPhys := lr15Stat(t, packedPath)
			var memoryRaw, memoryPack, diskIndividual, diskKeep, diskPack lr15Tally
			rMem := lr15PageReader(s.pages, false, &memoryRaw)
			_, e = lr15OpenIndex(p.directory, p.root, bytes.NewReader(p.body), len(p.body), &memoryPack)
			if e != nil {
				t.Fatal(e)
			}
			slots := make(map[lr15Digest]lr15Span, len(s.pages))
			for i := 0; i < len(s.pages); i++ {
				rec := p.directory[9+i*44 : 9+(i+1)*44]
				var h lr15Digest
				copy(h[:], rec[:32])
				slots[h] = lr15Span{at: int64(binary.BigEndian.Uint64(rec[32:40])), n: int(binary.BigEndian.Uint32(rec[40:44]))}
			}
			rView := func(h lr15Digest) ([]byte, error) {
				x := slots[h]
				b := p.body[int(x.at) : int(x.at)+x.n]
				memoryPack.bytes += len(b)
				memoryPack.reads++
				return b, nil
			}
			rFile := func(h lr15Digest) ([]byte, error) {
				v, e := readBoundedFile(filepath.Join(tmp, hex.EncodeToString(h[:])), metaPageLimit)
				diskIndividual.bytes += len(v)
				diskIndividual.reads++
				return v, e
			}
			rKeep := func(h lr15Digest) ([]byte, error) {
				size := slots[h].n
				b := make([]byte, size)
				_, e := files[h].ReadAt(b, 0)
				diskKeep.bytes += size
				diskKeep.reads++
				return b, e
			}
			rPack, e := lr15OpenIndex(expectedTop[len(s.index)+32:], p.root, io.NewSectionReader(store, int64(len(prefix)), int64(len(p.body))), len(p.body), &diskPack)
			if e != nil {
				t.Fatal(e)
			}
			shapes := []struct {
				tag                 string
				fd, bytes, physical int
				read                lr15Read
				tally               *lr15Tally
			}{
				{"native-memory", 0, logical, phys, rMem, &memoryRaw},
				{"packed-memory-view", 0, packLogical, packPhys, rView, &memoryPack},
				{"native-files", 0, logical, phys, rFile, &diskIndividual},
				{"native-files-open", len(files), logical, phys, rKeep, &diskKeep},
				{"packed-file", 1, packLogical, packPhys, rPack, &diskPack},
			}
			// Verify initially before benchmarking warmed local file reads.
			keys := lr15Points(rows, 257)
			for _, a := range shapes {
				v, e := lr15Full(s.index, a.read)
				if e != nil || !(sha256.Sum256(v) == sha256.Sum256(s.plain)) {
					t.Fatal("full access control", a.tag, e)
				}
			}
			for rep := 0; rep < 5; rep++ {
				for i := range shapes {
					if rep%2 != 0 {
						i = len(shapes) - 1 - i
					}
					a := shapes[i]
					*a.tally = lr15Tally{}
					at := time.Now()
					for _, key := range keys {
						got, ok, e := lr15Point(s.root, []byte(key), a.read)
						want, found, _ := lr15BSearch(rows, key)
						if e != nil || ok != found || got != want {
							t.Fatalf("access exact %s %v", a.tag, e)
						}
					}
					t.Logf("ACCESS,%s,%d,%s,%d,%d,%d,%d,%d,%d,%d", fam, len(rows), a.tag, rep, a.fd, a.bytes, a.physical, a.tally.bytes, a.tally.reads, time.Since(at).Nanoseconds())
				}
			}
		})
	}
}
