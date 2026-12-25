package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

const ex381Block = 4096
const ex381Blocks = 96 << 20 / ex381Block
const ex381Inodes = 2048
const ex381InodeSize = 128

type ex381Node struct {
	path, name   string
	ino, parent  uint32
	dir          bool
	mode         uint16
	size         int64
	children     []*ex381Node
	first, count uint32
	pointers     [15]uint32
	sectors      uint32
}
type ex381Image struct {
	next  uint32
	meta  map[uint32][]byte
	nodes []*ex381Node
}

func ex381U16(b []byte, o int, v uint16) { binary.LittleEndian.PutUint16(b[o:], v) }
func ex381U32(b []byte, o int, v uint32) { binary.LittleEndian.PutUint32(b[o:], v) }
func (x *ex381Image) block(n uint32) []byte {
	if x.meta[n] == nil {
		x.meta[n] = make([]byte, ex381Block)
	}
	return x.meta[n]
}
func (x *ex381Image) alloc(t *testing.T, n uint32) uint32 {
	f := x.next
	if n > ex381Blocks-f {
		t.Fatal("one-group reference image too small")
	}
	x.next += n
	return f
}
func (x *ex381Image) ptr(t *testing.T, n *ex381Node) {
	count := n.count
	for i := uint32(0); i < min(count, 12); i++ {
		n.pointers[i] = n.first + i
	}
	ind := uint32(0)
	if count > 12 {
		b := x.alloc(t, 1)
		ind++
		n.pointers[12] = b
		p := x.block(b)
		for i := uint32(12); i < min(count, 12+1024); i++ {
			ex381U32(p, int(i-12)*4, n.first+i)
		}
	}
	if count > 12+1024 {
		b := x.alloc(t, 1)
		ind++
		n.pointers[13] = b
		p := x.block(b)
		at := uint32(12 + 1024)
		for i := 0; at < count; i++ {
			if i >= 1024 {
				t.Fatal("triple indirect outside reference")
			}
			q := x.alloc(t, 1)
			ind++
			ex381U32(p, i*4, q)
			qb := x.block(q)
			for j := 0; j < 1024 && at < count; j++ {
				ex381U32(qb, j*4, n.first+at)
				at++
			}
		}
	}
	n.sectors = (count + ind) * 8
}

type ex381Entry struct {
	ino  uint32
	name string
}

func ex381Dir(t *testing.T, n *ex381Node) [][]byte {
	es := []ex381Entry{{n.ino, "."}, {n.parent, ".."}}
	for _, c := range n.children {
		es = append(es, ex381Entry{c.ino, c.name})
	}
	var out [][]byte
	p := make([]byte, ex381Block)
	at, last := 0, -1
	finish := func() {
		if last < 0 {
			t.Fatal("empty directory block")
		}
		ex381U16(p, last+4, uint16(ex381Block-last))
		out = append(out, p)
		p = make([]byte, ex381Block)
		at, last = 0, -1
	}
	for _, v := range es {
		if len(v.name) == 0 || len(v.name) > 255 {
			t.Fatal("directory name bound")
		}
		k := (8 + len(v.name) + 3) &^ 3
		if at+k > ex381Block {
			finish()
		}
		ex381U32(p, at, v.ino)
		ex381U16(p, at+4, uint16(k))
		ex381U16(p, at+6, uint16(len(v.name)))
		copy(p[at+8:], v.name)
		last = at
		at += k
	}
	finish()
	return out
}
func ex381Make(t *testing.T, root string, files []en370File) *ex381Image {
	t.Helper()
	x := &ex381Image{next: 4 + ex381Inodes*ex381InodeSize/ex381Block, meta: map[uint32][]byte{}}
	by := map[string]*ex381Node{}
	nextIno := uint32(11)
	var dirs uint16
	e := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		info, e := d.Info()
		if e != nil {
			return e
		}
		n := &ex381Node{path: rel, name: filepath.Base(p), dir: d.IsDir(), size: info.Size(), mode: uint16(info.Mode().Perm())}
		if rel == "." {
			n.ino, n.parent = 2, 2
		} else {
			if nextIno > ex381Inodes {
				return fmt.Errorf("reference inode table full")
			}
			n.ino = nextIno
			nextIno++
			par := by[filepath.Dir(rel)]
			if par == nil || !par.dir {
				return fmt.Errorf("parent missing")
			}
			n.parent = par.ino
			par.children = append(par.children, n)
		}
		if n.dir {
			dirs++
			n.mode |= 0x4000
		} else if info.Mode().IsRegular() {
			n.mode |= 0x8000
		} else {
			return fmt.Errorf("unsupported reference file type")
		}
		by[rel] = n
		x.nodes = append(x.nodes, n)
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if by["lost+found"] == nil {
		if nextIno > ex381Inodes {
			t.Fatal("reference inode table full")
		}
		n := &ex381Node{path: "lost+found", name: "lost+found", ino: nextIno, parent: 2, dir: true, mode: 0x4000 | 0700}
		nextIno++
		dirs++
		by["."].children = append(by["."].children, n)
		x.nodes = append(x.nodes, n)
	}
	// Deterministic directory ordering. All file bodies are still outside
	// this metadata-only model, represented by native object names and spans.
	fileNames := map[string]bool{}
	for _, f := range files {
		fileNames[f.name] = true
	}
	for _, n := range x.nodes {
		if n.dir {
			slices.SortFunc(n.children, func(a, b *ex381Node) int {
				if a.name < b.name {
					return -1
				}
				if a.name > b.name {
					return 1
				}
				return 0
			})
			pages := ex381Dir(t, n)
			n.count = uint32(len(pages))
			n.size = int64(n.count) * ex381Block
			n.first = x.alloc(t, n.count)
			for i, p := range pages {
				x.meta[n.first+uint32(i)] = p
			}
		} else {
			if !fileNames[n.path] {
				t.Fatal("object file missing", n.path)
			}
			n.count = uint32((n.size + ex381Block - 1) / ex381Block)
			n.first = x.alloc(t, n.count)
		}
		x.ptr(t, n)
		block := uint32(4) + (n.ino-1)*ex381InodeSize/ex381Block
		at := int((n.ino - 1) * ex381InodeSize % ex381Block)
		b := x.block(block)[at : at+ex381InodeSize]
		ex381U16(b, 0, n.mode)
		ex381U32(b, 4, uint32(n.size))
		ex381U32(b, 8, 1767225600)
		ex381U32(b, 12, 1767225600)
		ex381U32(b, 16, 1767225600)
		links := uint16(1)
		if n.dir {
			links = 2
			for _, child := range n.children {
				if child.dir {
					links++
				}
			}
		}
		ex381U16(b, 26, links)
		ex381U32(b, 28, n.sectors)
		for i, p := range n.pointers {
			ex381U32(b, 40+i*4, p)
		}
	}
	// Full one-group ext2 metadata, revision 1 without optional features.
	usedInodes := 10 + nextIno - 11
	freeInodes := uint32(ex381Inodes) - usedInodes
	freeBlocks := uint32(ex381Blocks) - x.next
	sb := x.block(0)[1024:2048]
	ex381U32(sb, 0, ex381Inodes)
	ex381U32(sb, 4, ex381Blocks)
	ex381U32(sb, 12, freeBlocks)
	ex381U32(sb, 16, freeInodes)
	ex381U32(sb, 20, 0)
	ex381U32(sb, 24, 2)
	ex381U32(sb, 28, 2)
	ex381U32(sb, 32, 32768)
	ex381U32(sb, 36, 32768)
	ex381U32(sb, 40, ex381Inodes)
	ex381U32(sb, 48, 1767225600)
	ex381U16(sb, 54, 0xffff)
	ex381U16(sb, 56, 0xef53)
	ex381U16(sb, 58, 1)
	ex381U16(sb, 60, 1)
	ex381U32(sb, 64, 1767225600)
	ex381U32(sb, 76, 1)
	ex381U32(sb, 84, 11)
	ex381U16(sb, 88, ex381InodeSize)
	copy(sb[104:120], []byte{1, 2, 3, 4, 5, 6, 0x47, 8, 0x89, 10, 11, 12, 13, 14, 15, 16})
	copy(sb[120:136], "ZEROS3-REF")
	gd := x.block(1)
	ex381U32(gd, 0, 2)
	ex381U32(gd, 4, 3)
	ex381U32(gd, 8, 4)
	ex381U16(gd, 12, uint16(freeBlocks))
	ex381U16(gd, 14, uint16(freeInodes))
	ex381U16(gd, 16, dirs)
	bb, ib := x.block(2), x.block(3)
	mark := func(b []byte, i uint32) { b[i/8] |= 1 << uint(i%8) }
	for i := uint32(0); i < 32768; i++ {
		if i < x.next || i >= ex381Blocks {
			mark(bb, i)
		}
		if i < usedInodes || i >= ex381Inodes {
			mark(ib, i)
		}
	}
	return x
}
func ex381Native(t *testing.T, s *Store, x *ex381Image, man map[string]*servedManifest) (*VolumeRoot, int64, int64) {
	t.Helper()
	release := s.beginOp()
	defer release()
	w, e := s.volumeCreateWriter(int64(ex381Blocks)*ex381Block, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	var keys []uint32
	for b := range x.meta {
		keys = append(keys, b)
	}
	slices.Sort(keys)
	for _, b := range keys {
		if _, e = w.WriteAt(x.meta[b], int64(b)*ex381Block); e != nil {
			t.Fatal(e)
		}
	}
	var shared, copied int64
	for _, n := range x.nodes {
		if n.dir || n.size == 0 {
			continue
		}
		sm := man[n.path]
		if sm == nil || sm.man.TotalLength != n.size {
			t.Fatal("native source manifest", n.path)
		}
		at := int64(0)
		dest := int64(n.first) * ex381Block
		copyGap := func(to int64) {
			for at < to {
				end := min(to, at+1<<20)
				b, e := s.readServedRange(sm, at, end)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = w.WriteAt(b, dest+at); e != nil {
					t.Fatal(e)
				}
				copied += end - at
				at = end
			}
		}
		for i := range sm.chunkCount() {
			lo, hi := sm.start(i), sm.start(i+1)
			a, b := (lo+4095)/4096, hi/4096
			if a >= b || !s.knownPresent(sm.sum(i), int(hi-lo)) {
				continue
			}
			copyGap(a * 4096)
			row := volRow{start: uint64(n.first) + uint64(a), n: uint64(b - a), kind: volData, sum: sm.sum(i), clen: uint32(hi - lo), off: uint32(a*4096 - lo), log: 12}
			w.mu.Lock()
			e = w.splice(row)
			w.mu.Unlock()
			if e != nil {
				t.Fatal(e)
			}
			shared += (b - a) * 4096
			at = b * 4096
		}
		copyGap(n.size)
	}
	r, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	return r, shared, copied
}
func ex381FileHash(t *testing.T, path string) [32]byte {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		t.Fatal(e)
	}
	return [32]byte(h.Sum(nil))
}
func TestBacklogExt2Create381(t *testing.T) {
	root := filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "ext94")
	tree := filepath.Join(root, "treeA")
	var files []en370File
	en370Lines(t, filepath.Join(root, "filesA.tsv"), func(z []string) {
		if len(z) != 3 {
			t.Fatal(z)
		}
		sum, e := hex.DecodeString(z[1])
		if e != nil || len(sum) != 32 {
			t.Fatal(e)
		}
		files = append(files, en370File{z[2], en370Int(t, z[0]), [32]byte(sum)})
	})
	x := ex381Make(t, tree, files)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	man := en370Seed(t, s, tree, files)
	before := en370Disk(t, s.root)
	at := time.Now()
	r, shared, copied := ex381Native(t, s, x, man)
	wall := time.Since(at)
	after := en370Disk(t, s.root)
	if shared < 50<<20 {
		t.Fatal("expected real cross-domain sharing", shared)
	}
	dir := t.TempDir()
	ref := filepath.Join(dir, "reference.ext2")
	f, e := os.Create(ref)
	if e != nil {
		t.Fatal(e)
	}
	if e = f.Truncate(int64(ex381Blocks) * ex381Block); e != nil {
		t.Fatal(e)
	}
	for b, p := range x.meta {
		if _, e = f.WriteAt(p, int64(b)*ex381Block); e != nil {
			t.Fatal(e)
		}
	}
	for _, n := range x.nodes {
		if n.dir {
			continue
		}
		p, e := os.ReadFile(filepath.Join(tree, n.path))
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.WriteAt(p, int64(n.first)*ex381Block); e != nil {
			t.Fatal(e)
		}
	}
	f.Close()
	sum, _, e := s.VolumeDigest(r.Volume, r.Gen)
	if e != nil || sum != ex381FileHash(t, ref) {
		t.Fatal("native exact independently populated ext2 image", e)
	}
	out := filepath.Join(dir, "native.ext2")
	if _, _, e = s.VolumeExportRaw(r.Volume, r.Gen, out); e != nil {
		t.Fatal(e)
	}
	if ex381FileHash(t, out) != sum {
		t.Fatal("exact native export")
	}
	tool := filepath.Join(root, "tool", "usr", "sbin")
	run := func(name string, args ...string) []byte {
		cmd := exec.Command(filepath.Join(tool, name), args...)
		cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+filepath.Join(root, "tool", "usr", "lib", "x86_64-linux-gnu"))
		b, e := cmd.CombinedOutput()
		t.Logf("%s: %s", name, b)
		if e != nil {
			t.Fatal(name, e)
		}
		return b
	}
	run("e2fsck", "-f", "-n", out)
	extracted := filepath.Join(dir, "extracted")
	if e = os.Mkdir(extracted, 0700); e != nil {
		t.Fatal(e)
	}
	run("debugfs", "-R", "rdump / "+extracted, out)
	for _, file := range files {
		p := filepath.Join(extracted, file.name)
		if ex381FileHash(t, p) != file.sum {
			t.Fatal("independent filesystem file hash", file.name, hex.EncodeToString(file.sum[:]))
		}
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
	t.Logf("actual ext2 objects=%d metadata_blocks=%d used_blocks=%d shared_bytes=%d copied_boundary_bytes=%d physical_incremental=%d native_create_wall=%s exact_native_sha=%x independent_fsck_and_all_file_hashes=pass", len(files), len(x.meta), x.next, shared, copied, after.physical-before.physical, wall, sum)
}
