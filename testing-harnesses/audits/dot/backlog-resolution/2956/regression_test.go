package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestBacklogTileDBZlibNativeProxy2956(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		Path, File string
		Wire       int64
	}
	var a struct{ Tiles []row }
	b, e := os.ReadFile("/tmp/zs-resume/studies/2930/out/result.json")
	must(e)
	must(json.Unmarshal(b, &a))
	var scale []row
	b, e = os.ReadFile("/tmp/zs-resume/studies/2939/out/result.json")
	must(e)
	must(json.Unmarshal(b, &scale))
	var paths []string
	for _, v := range a.Tiles {
		paths = append(paths, filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-generic2929", v.Path))
	}
	for _, v := range scale {
		paths = append(paths, filepath.Join("/workspace/scratch/59970b1bf780/zs-tiledb-metascale2939/__meta", v.File))
	}
	mk := func() *Store { s, e := OpenStore(t.TempDir()); must(e); must(s.CreateBucket("family")); return s }
	full, raw, model := mk(), mk(), mk()
	defer full.Close()
	defer raw.Close()
	defer model.Close()
	put := func(s *Store, k string, b []byte) manifestV1 {
		n, e := s.PutObject("family", k, b, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
		must(e)
		return m
	}
	type item struct {
		z, g       []byte
		raw, model manifestV1
	}
	var items []item
	seen := map[[32]byte]bool{}
	accepted, fallback := 0, 0
	var wire, decoded int64
	for i, p := range paths {
		tile, e := os.ReadFile(p)
		must(e)
		put(full, fmt.Sprint(i), tile)
		n := int(binary.LittleEndian.Uint32(tile[30:34]))
		count := binary.LittleEndian.Uint64(tile[34+n:])
		pos := 42 + n
		var opaque []byte
		opaque = append(opaque, tile[:pos]...)
		for j := uint64(0); j < count; j++ {
			size := int(binary.LittleEndian.Uint32(tile[pos+4:]))
			meta := int(binary.LittleEndian.Uint32(tile[pos+8:]))
			opaque = append(opaque, tile[pos:pos+12+meta]...)
			pos += 12 + meta
			z := tile[pos : pos+size]
			pos += size
			rd, e := zlib.NewReader(bytes.NewReader(z))
			must(e)
			plain, e := io.ReadAll(rd)
			must(e)
			must(rd.Close())
			g := append([]byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255}, z[2:len(z)-4]...)
			g = binary.LittleEndian.AppendUint32(g, crc32.ChecksumIEEE(plain))
			g = binary.LittleEndian.AppendUint32(g, uint32(len(plain)))
			// These wrapper bytes are not an original producer file; this prices
			// existing native gzip capability as a conservative structural proxy.
			opaque = append(opaque, z[:2]...)
			opaque = append(opaque, z[len(z)-4:]...)
			key := fmt.Sprintf("%d/%d", i, j)
			rm, mm := put(raw, key, z), put(model, key, g)
			hash := sha256.Sum256(g)
			if !seen[hash] {
				seen[hash] = true
				if e = model.repBuild(mm); e != nil {
					if !errors.Is(e, errRepUnsupported) {
						t.Fatal(e)
					}
					fallback++
				} else {
					rt, e := model.loadRepRoot(mm.ManifestUUID)
					must(e)
					ar := &authRecord{SHA: hash, Size: int64(len(g)), Gen: 1, Form: authFormRep, Root: rt}
					_, _, e = model.authProve(ar, 4)
					must(e)
					must(model.authPublish(ar))
					accepted++
				}
			}
			wire += int64(len(z))
			decoded += int64(len(plain))
			items = append(items, item{z, g, rm, mm})
		}
		if pos != len(tile) {
			t.Fatal("tile geometry")
		}
		put(raw, fmt.Sprintf("%d/opaque", i), opaque)
		put(model, fmt.Sprintf("%d/opaque", i), opaque)
	}
	measure := func(s *Store) (pack, whole int64) {
		s.sealSegments()
		rr, e := s.reachabilityScan(false, nil)
		must(e)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		_, e = s.repack(&rr, repackOptions{TargetBytes: 512 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
		must(e)
		must(filepath.WalkDir(s.root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				v, e := d.Info()
				if e != nil {
					return e
				}
				x := v.Sys().(*syscall.Stat_t).Blocks * 512
				whole += x
				if filepath.Ext(p) == ".pack" {
					pack += x
				}
			}
			return nil
		}))
		return
	}
	f, w := measure(full)
	r, rw := measure(raw)
	m, mw := measure(model)
	for _, x := range items {
		get := func(s *Store, man manifestV1, n int64) []byte {
			rd := s.openObjectReader(man, byteRange{0, n - 1})
			var out bytes.Buffer
			for {
				p, e := rd.next()
				out.Write(p)
				if e == io.EOF {
					break
				}
				must(e)
			}
			rd.close()
			return out.Bytes()
		}
		z, g := get(raw, x.raw, int64(len(x.z))), get(model, x.model, int64(len(x.g)))
		if !bytes.Equal(z, x.z) || !bytes.Equal(g, x.g) || !bytes.Equal(g[10:len(g)-8], z[2:len(z)-4]) {
			t.Fatal("exact source wire proxy")
		}
	}
	for _, s := range []*Store{full, raw, model} {
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	t.Logf("actual tiles=%d zlib streams=%d unique=%d native gzip accepted=%d/%d fallback=%d zlib wire=%d decoded=%d full tile pack/store=%d/%d raw frame pack/store=%d/%d gzip proxy pack/store=%d/%d", len(paths), len(items), len(seen), accepted, len(seen), fallback, wire, decoded, f, w, r, rw, m, mw)
}
