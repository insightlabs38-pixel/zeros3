package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestAPFSCheckpoint4561(t *testing.T) {
	type mapping struct {
		Block, OID, FSOID uint64
		Type, Subtype     uint32
		SHA               string
	}
	type cmap struct {
		Block    uint64
		Flags    uint32
		SHA      string
		Mappings []mapping
	}
	type ck struct {
		Block, XID, DescBase, DescCount, DataBase, DataBlocks, Omap, VolumeOID uint64
		DescActive, DataActive                                                 []uint64
		SHA                                                                    string
		Maps                                                                   []cmap
	}
	type om struct {
		Block, Tree  uint64
		SHA, TreeSHA string
		Records      []APFSObjectMapRecord
	}
	var q struct {
		FileSHA                 string
		BlockBytes              int64
		BlockCount              uint64
		Bootstrap, Chosen       ck
		Candidates              []ck
		ContainerMap, VolumeMap om
		VolumeBlock, FSBlock    uint64
		VolumeSHA, FSSHA        string
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4560/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &q); e != nil {
		t.Fatal(e)
	}
	id := func(s string) [32]byte {
		b, e := hex.DecodeString(s)
		if e != nil || len(b) != 32 {
			t.Fatal("digest")
		}
		return [32]byte(b)
	}
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4553_INPUT"), "apfs.raw"))
	if e != nil {
		t.Fatal(e)
	}
	wh := id(q.FileSHA)
	if sha256.Sum256(b) != wh {
		t.Fatal("source")
	}
	r := bytes.NewReader(b)
	ctx := context.Background()
	d, e := BuildAPFSCheckpointDirectory(ctx, r, int64(len(b)), wh, int64(len(b)), 1<<20, 1000, 100, 1000, 1000)
	if e != nil {
		t.Fatal(e)
	}
	if d.SourceSHA != wh || d.BlockBytes != q.BlockBytes || d.BlockCount != q.BlockCount || d.Bootstrap.XID != q.Bootstrap.XID || d.Chosen.XID != q.Chosen.XID || d.VolumeBlock != q.VolumeBlock || d.FSBlock != q.FSBlock || d.VolumeSHA != id(q.VolumeSHA) || d.FSSHA != id(q.FSSHA) || len(d.Candidates) != len(q.Candidates) {
		t.Fatal("checkpoint identity")
	}
	eq := func(a, b []uint64) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	maps := 0
	for i, v := range q.Candidates {
		x := d.Candidates[i]
		if x.Block != v.Block || x.XID != v.XID || x.DescBase != v.DescBase || x.DescCount != v.DescCount || x.DataBase != v.DataBase || x.DataBlocks != v.DataBlocks || x.Omap != v.Omap || x.VolumeOID != v.VolumeOID || x.SHA != id(v.SHA) || !eq(x.DescActive, v.DescActive) || !eq(x.DataActive, v.DataActive) || len(x.Maps) != len(v.Maps) {
			t.Fatal("checkpoint ring receipt")
		}
		for j, m := range v.Maps {
			a := x.Maps[j]
			if a.Block != m.Block || a.Flags != m.Flags || a.SHA != id(m.SHA) || len(a.Mappings) != len(m.Mappings) {
				t.Fatal("mapping receipt")
			}
			for k, p := range m.Mappings {
				z := a.Mappings[k]
				if z.Block != p.Block || z.OID != p.OID || z.FSOID != p.FSOID || z.Type != p.Type || z.Subtype != p.Subtype || z.SHA != id(p.SHA) {
					t.Fatal("physical mapping")
				}
				maps++
			}
		}
	}
	for _, pair := range []struct {
		a APFSObjectMapReceipt
		b om
	}{{d.ContainerMap, q.ContainerMap}, {d.VolumeMap, q.VolumeMap}} {
		if pair.a.Block != pair.b.Block || pair.a.Tree != pair.b.Tree || pair.a.SHA != id(pair.b.SHA) || pair.a.TreeSHA != id(pair.b.TreeSHA) || len(pair.a.Records) != len(pair.b.Records) {
			t.Fatal("object map")
		}
		for i, x := range pair.a.Records {
			if x != pair.b.Records[i] {
				t.Fatal("object map record")
			}
		}
	}
	if maps != 14 || len(d.Candidates) != 4 || d.Chosen.XID != 4 || d.FSBlock != 101 {
		t.Fatal("actual checkpoint inventory")
	}
	if x, e := BuildAPFSCheckpointDirectory(ctx, r, int64(len(b)), wh, int64(len(b)), 1<<20, 1000, 3, 1000, 1000); e == nil || x != nil {
		t.Fatal("checkpoint budget")
	}
	if x, e := BuildAPFSCheckpointDirectory(ctx, r, int64(len(b)), wh, int64(len(b)), 1<<20, 1000, 100, 13, 1000); e == nil || x != nil {
		t.Fatal("mapping budget")
	}
	if x, e := BuildAPFSCheckpointDirectory(ctx, r, int64(len(b)), wh, int64(len(b)), 64, 1000, 100, 1000, 1000); e == nil || x != nil {
		t.Fatal("metadata budget")
	}
	t.Logf("actual checkpoint candidates=%d physical mappings=%d filesystem root block=%d original xid=%d metadata bytes=%d", len(d.Candidates), maps, d.FSBlock, d.Chosen.XID, d.MetadataBytes)
}

type apfs4562Read struct {
	r    *bytes.Reader
	read int64
}

func (a *apfs4562Read) ReadAt(p []byte, o int64) (int, error) {
	n, e := a.r.ReadAt(p, o)
	a.read += int64(n)
	return n, e
}
func TestAPFSLeafDirectory4562(t *testing.T) {
	type extent struct {
		Logical, Offset, Bytes int64
		SHA                    string
	}
	type attr struct {
		Name, SHA, PhysicalStatus string
		Size                      int64
		Extents                   []extent
	}
	type row struct {
		Path, SHA     string
		Inode, Parent uint64
		Mode          uint16
		Size          int64
		Extents       []extent
		Xattrs        []attr
	}
	var m struct {
		FileSHA string
		Rows    []row
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4558/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &m); e != nil {
		t.Fatal(e)
	}
	id := func(s string) [32]byte {
		b, e := hex.DecodeString(s)
		if e != nil || len(b) != 32 {
			t.Fatal("digest")
		}
		return [32]byte(b)
	}
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4553_INPUT"), "apfs.raw"))
	if e != nil {
		t.Fatal(e)
	}
	wh := id(m.FileSHA)
	if sha256.Sum256(b) != wh {
		t.Fatal("source")
	}
	r := bytes.NewReader(b)
	ctx := context.Background()
	d, e := BuildAPFSCheckpointDirectory(ctx, r, int64(len(b)), wh, int64(len(b)), 1<<20, 1000, 100, 1000, 1000)
	if e != nil {
		t.Fatal(e)
	}
	v, e := BuildAPFSSingleLeafDirectory(ctx, r, d, 1<<20, 1<<20, 4096, 1000, 1000, 1000, 20)
	if e != nil {
		t.Fatal(e)
	}
	if len(v.Rows) != len(m.Rows) || v.RecordCount != 41 {
		t.Fatal("directory")
	}
	by := map[string]APFSFileReceipt{}
	for _, x := range v.Rows {
		by[x.Path] = x
	}
	var logical int64
	values, xattrs, queries := 0, 0, 0
	check := func(p *APFSValueReceipt, size int64, sum string, ext []extent, embedded bool) {
		if p == nil || p.Size != size || p.SHA != id(sum) || p.Embedded != embedded || len(p.Pages) != len(ext) {
			t.Fatal("value receipt", size)
		}
		for i, w := range ext {
			x := p.Pages[i]
			if x.Logical != w.Logical || x.Offset != w.Offset || x.Bytes != w.Bytes || x.SHA != id(w.SHA) {
				t.Fatal("physical extent")
			}
		}
		full, e := ReadAPFSValueRange(ctx, r, v, p, 0, size, size, 4096)
		if e != nil || sha256.Sum256(full) != id(sum) {
			t.Fatal("full value", e)
		}
		for j := int64(0); j < 12 && size > 0; j++ {
			off := (j*13 + j*j*3) % size
			n := min(int64(11+j), size-off)
			a := &apfs4562Read{r: bytes.NewReader(b)}
			z, e := ReadAPFSValueRange(ctx, a, v, p, off, n, n, 4096)
			if e != nil || !bytes.Equal(z, full[off:off+n]) {
				t.Fatal("selected value", e)
			}
			if a.read > 0 {
				deny := &apfs4562Read{r: bytes.NewReader(b)}
				if z, e := ReadAPFSValueRange(ctx, deny, v, p, off, n, n, a.read-1); e == nil || z != nil || deny.read != 0 {
					t.Fatal("physical budget")
				}
			}
			queries++
		}
		if len(p.Pages) > 0 {
			a := p.Pages[0]
			bad := append([]byte(nil), b...)
			bad[a.Offset] ^= 1
			if z, e := ReadAPFSValueRange(ctx, bytes.NewReader(bad), v, p, 0, 1, 1, a.Bytes); e == nil || z != nil {
				t.Fatal("changed extent")
			}
		}
		logical += size
		values++
	}
	for _, q := range m.Rows {
		x, ok := by[q.Path]
		if !ok || x.Inode != q.Inode || x.Parent != q.Parent || x.Mode != q.Mode || len(x.Xattrs) != len(q.Xattrs) {
			t.Fatal("namespace identity", q.Path)
		}
		if q.SHA != "" {
			check(x.Value, q.Size, q.SHA, q.Extents, false)
		} else if x.Value != nil {
			t.Fatal("fabricated file data")
		}
		for _, a := range q.Xattrs {
			found := false
			for _, p := range x.Xattrs {
				if p.Name == a.Name {
					check(&p.Value, a.Size, a.SHA, a.Extents, a.PhysicalStatus == "inline-logical")
					xattrs++
					found = true
				}
			}
			if !found {
				t.Fatal("xattr absent", a.Name)
			}
		}
	}
	if logical != v.LogicalBytes || xattrs != 4 || v.PageCount != 7 || values != 11 {
		t.Fatal("inventory", logical, v.LogicalBytes, xattrs, v.PageCount, values)
	}
	if z, e := BuildAPFSSingleLeafDirectory(ctx, r, d, 1<<20, logical-1, 4096, 1000, 1000, 1000, 20); e == nil || z != nil {
		t.Fatal("logical budget")
	}
	if z, e := BuildAPFSSingleLeafDirectory(ctx, r, d, 1<<20, 1<<20, 4096, 1000, 1000, 6, 20); e == nil || z != nil {
		t.Fatal("page budget")
	}
	t.Logf("actual tree rows=%d record count=%d values=%d xattrs=%d pages=%d logical=%d selected=%d", len(v.Rows), v.RecordCount, values, xattrs, v.PageCount, logical, queries)
}

func TestAPFSHistorical4565(t *testing.T) {
	type row struct {
		Path, SHA     string
		Inode, Parent uint64
		Mode          uint16
		Size          int64
		Xattrs        []struct {
			Name, SHA string
			Size      int64
		}
	}
	read := func(path string) []byte {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	id := func(s string) [32]byte {
		b, e := hex.DecodeString(s)
		if e != nil || len(b) != 32 {
			t.Fatal("digest")
		}
		return [32]byte(b)
	}
	b := read(filepath.Join(os.Getenv("ZS4553_INPUT"), "apfs.raw"))
	ctx := context.Background()
	wh := sha256.Sum256(b)
	r := bytes.NewReader(b)
	var rows, values int
	for _, xid := range []uint64{2, 3, 4} {
		var q struct {
			FileSHA              string
			VolumeBlock, FSBlock uint64
			VolumeSHA, FSSHA     string
			Rows                 []row
		}
		raw := read(fmt.Sprintf("/tmp/zs-resume/studies/4564/out/xid%d.json", xid))
		if e := json.Unmarshal(raw, &q); e != nil {
			t.Fatal(e)
		}
		if wh != id(q.FileSHA) {
			t.Fatal("source identity")
		}
		d, e := BuildAPFSCheckpointDirectoryAt(ctx, r, int64(len(b)), wh, xid, int64(len(b)), 1<<20, 1000, 100, 1000, 1000)
		if e != nil {
			t.Fatal(xid, e)
		}
		if d.Bootstrap.XID != 4 || d.Chosen.XID != xid || d.VolumeBlock != q.VolumeBlock || d.FSBlock != q.FSBlock || d.VolumeSHA != id(q.VolumeSHA) || d.FSSHA != id(q.FSSHA) {
			t.Fatal("historical root identity", xid)
		}
		fs, e := BuildAPFSSingleLeafDirectory(ctx, r, d, 1<<20, 1<<20, 4096, 1000, 1000, 1000, 20)
		if e != nil || len(fs.Rows) != len(q.Rows) {
			t.Fatal("historical tree", xid, e)
		}
		by := map[string]APFSFileReceipt{}
		for _, v := range fs.Rows {
			by[v.Path] = v
		}
		check := func(v *APFSValueReceipt, n int64, hash string) {
			if v == nil || v.Size != n || v.SHA != id(hash) {
				t.Fatal("historical value proof")
			}
			z, e := ReadAPFSValueRange(ctx, r, fs, v, 0, n, n, 4096)
			if e != nil || sha256.Sum256(z) != id(hash) {
				t.Fatal("historical external value", e)
			}
			values++
		}
		for _, v := range q.Rows {
			a, ok := by[v.Path]
			if !ok || a.Inode != v.Inode || a.Parent != v.Parent || a.Mode != v.Mode || len(a.Xattrs) != len(v.Xattrs) {
				t.Fatal("historical name or identity", xid, v.Path)
			}
			if v.SHA != "" {
				check(a.Value, v.Size, v.SHA)
			}
			for _, x := range v.Xattrs {
				found := false
				for _, y := range a.Xattrs {
					if x.Name == y.Name {
						check(&y.Value, x.Size, x.SHA)
						found = true
					}
				}
				if !found {
					t.Fatal("historical xattr")
				}
			}
			rows++
		}
	}
	for _, xid := range []uint64{0, 1, 5, 100} {
		if d, e := BuildAPFSCheckpointDirectoryAt(ctx, r, int64(len(b)), wh, xid, int64(len(b)), 1<<20, 1000, 100, 1000, 1000); e == nil || d != nil {
			t.Fatal("missing/no-volume transaction")
		}
	}
	if rows != 23 || values != 22 {
		t.Fatal("inventory", rows, values)
	}
	t.Logf("actual historical checkpoint roots=3 tree rows=%d exact values=%d; xid2 empty, xid3/4 identical tree root", rows, values)
}
