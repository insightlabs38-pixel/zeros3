package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"testing"
)

func TestBacklogNativeNARChunkEconomics3611(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var panel struct {
		Rows []struct {
			Name, Source  string
			Wire, Logical int64
			WireSHA       string `json:"wire_sha"`
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3543/out/result.json")
	must(e)
	must(json.Unmarshal(b, &panel))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	type summary struct {
		Paths, UniqueInodes              int
		Logical, Inline, Holes, RefBytes int64
		Refs, Unique                     int
		UniqueBytes                      int64
	}
	type item struct {
		h [32]byte
		n int64
	}
	union := map[[32]byte]int64{}
	var order []item
	rootSets := map[string]map[[32]byte]int64{}
	for _, x := range panel.Rows {
		if x.Name != "original" && x.Name != "holdout" {
			continue
		}
		w, e := s.fileTreeNew()
		must(e)
		_, e = w.SyncDir(x.Source, "/", FileTreeSyncOptions{Checksum: true})
		must(e)
		root, e := w.Commit()
		must(e)
		must(w.Close())
		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		out, e := r.WriteNAR("/", io.Discard)
		must(e)
		if out.Wire != x.Wire || out.Logical != x.Logical || fmt.Sprintf("%x", out.SHA256) != x.WireSHA {
			t.Fatal("exact NAR", x.Name)
		}
		files := []FileTreeInfo{}
		must(r.Walk("/", func(info FileTreeInfo) error {
			if info.Type == fs.FileMode(0) {
				files = append(files, info)
			}
			return nil
		}))
		z := summary{Paths: len(files)}
		inos := map[uint64]bool{}
		set := map[[32]byte]int64{}
		for _, f := range files {
			if inos[f.Ino] {
				continue
			}
			inos[f.Ino] = true
			z.UniqueInodes++
			z.Logical += f.Size
			ext, e := r.st.view.extents(f.Ino, 0, f.Size)
			must(e)
			var covered int64
			for _, q := range ext {
				covered += q.n
				if q.flags == ftInline {
					z.Inline += q.n
				}
				q.chunks(func(h [32]byte, n int64) {
					if old, ok := set[h]; ok && old != n {
						t.Fatal("chunk size in tree")
					}
					set[h] = n
					z.Refs++
					z.RefBytes += n
					if old, ok := union[h]; ok {
						if old != n {
							t.Fatal("union chunk size")
						}
					} else {
						union[h] = n
						order = append(order, item{h, n})
					}
				})
			}
			if covered > f.Size {
				t.Fatal("extent coverage")
			}
			z.Holes += f.Size - covered
		}
		for _, n := range set {
			z.Unique++
			z.UniqueBytes += n
		}
		rootSets[x.Name] = set
		must(r.Close())
		t.Logf("actual %s native FileTree extent economics %+v", x.Name, z)
	}
	s.sealSegments()
	type codecStat struct {
		Count             int
		Raw, Stored, Zstd int64
	}
	stats := map[byte]codecStat{}
	var rawBytes, storedBytes, zbytes int64
	var packed bytes.Buffer
	for _, x := range order {
		loc, ok := s.packLookup(x.h)
		var b []byte
		var codec byte
		var stored int64
		if ok {
			b, e = s.readPacked(x.h, loc)
			codec = loc.codec
			stored = int64(loc.stored)
		} else {
			b, e = s.readLoose(x.h)
			codec = 255
			stored = int64(len(b))
		}
		must(e)
		if int64(len(b)) != x.n || sha256.Sum256(b) != x.h {
			t.Fatal("native exact chunk")
		}
		cmd := exec.Command("zstd", "-q", "-3", "--check", "-c")
		cmd.Stdin = bytes.NewReader(b)
		z, e := cmd.Output()
		must(e)
		check := exec.Command("zstd", "-q", "-dc")
		check.Stdin = bytes.NewReader(z)
		p, e := check.Output()
		must(e)
		if !bytes.Equal(b, p) {
			t.Fatal("independent compressed chunk")
		}
		a := stats[codec]
		a.Count++
		a.Raw += x.n
		a.Stored += stored
		a.Zstd += int64(len(z))
		stats[codec] = a
		rawBytes += x.n
		storedBytes += stored
		zbytes += int64(len(z))
		packed.Write(x.h[:])
		var q [8]byte
		binary.LittleEndian.PutUint64(q[:], uint64(x.n))
		packed.Write(q[:])
		packed.Write(b)
	}
	cmd := exec.Command("zstd", "-q", "-3", "--check", "-c")
	cmd.Stdin = bytes.NewReader(packed.Bytes())
	z, e := cmd.Output()
	must(e)
	check := exec.Command("zstd", "-q", "-dc")
	check.Stdin = bytes.NewReader(z)
	p, e := check.Output()
	must(e)
	if !bytes.Equal(p, packed.Bytes()) {
		t.Fatal("grouped native payload pack")
	}
	shared := 0
	var sharedBytes int64
	for h, n := range rootSets["original"] {
		if m, ok := rootSets["holdout"][h]; ok && m == n {
			shared++
			sharedBytes += n
		}
	}
	q, e := s.Verify(true)
	must(e)
	if !q.OK() {
		t.Fatal(q.Issues)
	}
	j, e := json.Marshal(stats)
	must(e)
	t.Logf("actual native physical record payload-only accounting unique=%d raw=%d stored=%d zstd_per_chunk=%d zstd_group_with_hash_length=%d shared=%d/%d codecs=%s", len(order), rawBytes, storedBytes, zbytes, len(z), shared, sharedBytes, j)
}
