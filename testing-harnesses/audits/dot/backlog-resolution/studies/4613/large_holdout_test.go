package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type xfs4603Count struct {
	r    io.ReaderAt
	read int64
}

func (n *xfs4603Count) ReadAt(p []byte, o int64) (int, error) {
	k, e := n.r.ReadAt(p, o)
	n.read += int64(k)
	return k, e
}
func TestXFSScopedDirectory4603(t *testing.T) {
	type row struct {
		Path, SHA, RecordSHA, TargetSHA            string
		Inode, Parent, DirParent, Flags2, Nextents uint64
		Offset, Size, TargetBytes                  int64
		Mode                                       uint16
		Format                                     byte
		UID, GID, Links, Generation, CRC           uint32
		Times                                      map[string]int64
		RawTimes                                   map[string]uint64
		Runs                                       []struct {
			Logical, Offset, Allocated, Bytes int64
			Unwritten                         bool
			SHA                               string
		}
		Xattrs []struct {
			Name, RawName, SHA string
			Flags              byte
			Size               int64
		}
		Parents []struct {
			Name, SHA  string
			Parent     uint64
			Generation uint32
		}
		Children []struct {
			Name        string
			Inode       uint64
			SavedOffset uint16
			Type        byte
		}
	}
	var m struct {
		Rows []struct {
			File, FileSHA, SuperSHA               string
			BlockBytes, SectorBytes, InodeBytes   int64
			Blocks, RootInode                     uint64
			AGBlocks, AGCount, Incompat, SuperCRC uint32
			Rows                                  []row
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4602/out/result.json")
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
	ctx := context.Background()
	var rows, attrs, parents, queries int
	var physical int64
	for _, q := range m.Rows {
		f, e := os.Open(filepath.Join(os.Getenv("ZS4600_INPUT"), q.File))
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		d, e := BuildXFSScopedDirectory(ctx, f, st.Size(), id(q.FileSHA), st.Size(), 1<<20, 1<<20, 31, 100, 20, 1000, 1000, 1000)
		if e != nil {
			t.Fatal(q.File, e)
		}
		if d.SuperSHA != id(q.SuperSHA) || d.SuperCRC != q.SuperCRC || d.BlockBytes != q.BlockBytes || d.Blocks != q.Blocks || d.SectorBytes != q.SectorBytes || d.InodeBytes != q.InodeBytes || d.RootInode != q.RootInode || d.AGBlocks != q.AGBlocks || d.AGCount != q.AGCount || d.Incompat != q.Incompat || len(d.Rows) != len(q.Rows) {
			t.Fatal("superblock identity")
		}
		for i, x := range q.Rows {
			v := d.Rows[i]
			if v.Path != x.Path || v.Inode != x.Inode || v.Parent != x.Parent || v.DirParent != x.DirParent || v.Offset != x.Offset || v.Size != x.Size || v.Mode != x.Mode || v.Format != x.Format || v.UID != x.UID || v.GID != x.GID || v.Links != x.Links || v.Generation != x.Generation || v.CRC != x.CRC || v.Flags2 != x.Flags2 || v.Nextents != x.Nextents || v.RecordSHA != id(x.RecordSHA) || len(v.Runs) != len(x.Runs) || len(v.Attributes) != len(x.Xattrs) || len(v.Parents) != len(x.Parents) || len(v.Children) != len(x.Children) {
				t.Fatal("inode identity", q.File, i)
			}
			for j, k := range []string{"access_time", "modification_time", "inode_change_time", "creation_time"} {
				a := v.Times[j]
				if a.Raw != x.RawTimes[k] || a.Seconds*1000000000+int64(a.Nanos) != x.Times[k] {
					t.Fatal("time proof", k)
				}
			}
			for j, p := range x.Children {
				a := v.Children[j]
				if a.Name != p.Name || a.Inode != p.Inode || a.SavedOffset != p.SavedOffset || a.Type != p.Type {
					t.Fatal("shortform entry")
				}
			}
			for j, p := range x.Runs {
				a := v.Runs[j]
				if a.Logical != p.Logical || a.Offset != p.Offset || a.Allocated != p.Allocated || a.Bytes != p.Bytes || a.SHA != id(p.SHA) || a.Unwritten != p.Unwritten {
					t.Fatal("extent identity")
				}
			}
			for j, p := range x.Xattrs {
				a := v.Attributes[j]
				if a.Name != p.Name || a.RawName != p.RawName || a.Flags != p.Flags || a.Size != p.Size || a.SHA != id(p.SHA) || sha256.Sum256(a.Data) != id(p.SHA) {
					t.Fatal("shortform xattr")
				}
				attrs++
			}
			for j, p := range x.Parents {
				a := v.Parents[j]
				if a.Name != p.Name || a.Parent != p.Parent || a.Generation != p.Generation || a.SHA != id(p.SHA) {
					t.Fatal("parent pointer proof")
				}
				parents++
			}
			if x.TargetSHA != "" {
				if int64(len(v.Target)) != x.TargetBytes || v.TargetSHA != id(x.TargetSHA) || sha256.Sum256(v.Target) != id(x.TargetSHA) {
					t.Fatal("literal link target")
				}
			}
			if x.SHA != "" {
				z, e := ReadXFSScopedRange(ctx, f, d, &v, 0, v.Size, v.Size, 1<<20)
				if e != nil || sha256.Sum256(z) != id(x.SHA) || v.DataSHA != id(x.SHA) {
					t.Fatal("original file proof", e)
				}
				for j := int64(0); j < 19; j++ {
					off := (j*11 + j*j) % v.Size
					n := min(1+j%17, v.Size-off)
					a := &xfs4603Count{r: f}
					b, e := ReadXFSScopedRange(ctx, a, d, &v, off, n, n, 100)
					if e != nil || !bytes.Equal(b, z[off:off+n]) {
						t.Fatal("selected file proof")
					}
					if a.read > 0 {
						deny := &xfs4603Count{r: f}
						if b, e := ReadXFSScopedRange(ctx, deny, d, &v, off, n, n, a.read-1); e == nil || b != nil || deny.read != 0 {
							t.Fatal("selected budget")
						}
					}
					queries++
					physical += a.read
				}
			}
			rows++
		}
		if z, e := BuildXFSScopedDirectory(ctx, f, st.Size(), id(q.FileSHA), st.Size(), 1<<20, 1<<20, 31, 100, 0, 1000, 1000, 1000); e == nil || z != nil {
			t.Fatal("depth budget")
		}
		f.Close()
	}
	if rows != 12 || attrs != 13 || parents != 5 || queries != 114 {
		t.Fatal("original inventory", rows, attrs, parents, queries)
	}
	t.Logf("actual v5 XFS normal/bigtime rows=%d attrs=%d parent pointers=%d selected=%d physical=%d", rows, attrs, parents, queries, physical)
}

func TestXFSBlockLeafDirectory4608(t *testing.T) {
	type entry struct {
		Name          string
		Inode         uint64
		Type          byte
		Address, Hash uint32
		Offset        uint16
	}
	type idx struct{ Hash, Address uint32 }
	type block struct {
		Logical, Offset int64
		Magic, CRC      uint32
		SHA             string
		Entries         json.RawMessage
		BestFree        json.RawMessage
	}
	var q struct {
		FileSHA string
		Rows    []struct {
			Path          string
			Inode, Parent uint64
			Blocks        []block
			Entries       []entry
			Index         []idx
		}
	}
	type extrow struct {
		Path, SHA, TargetSHA, RecordSHA string
		Inode, Parent                   uint64
		Mode                            uint16
		Format                          byte
		Size, InodeSize                 int64
	}
	var ext struct {
		FileSHA string
		Rows    []extrow
	}
	read := func(p string, v any) {
		t.Helper()
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, v); e != nil {
			t.Fatal(e)
		}
	}
	read("/tmp/zs-resume/studies/4607/out/result.json", &q)
	read("/tmp/zs-resume/studies/4606/out/result.json", &ext)
	id := func(s string) [32]byte {
		b, e := hex.DecodeString(s)
		if e != nil || len(b) != 32 {
			t.Fatal("digest")
		}
		return [32]byte(b)
	}
	ctx := context.Background()
	f, e := os.Open(filepath.Join(os.Getenv("ZS4605_INPUT"), "source.xfs"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	d, e := BuildXFSScopedDirectory(ctx, f, st.Size(), id(q.FileSHA), st.Size(), 8<<20, 8<<20, 4096, 1000, 20, 10000, 10000, 10000)
	if e != nil {
		t.Fatal(e)
	}
	if len(d.Rows) != len(ext.Rows) {
		t.Fatal("namespace count", len(d.Rows))
	}
	by := map[string]XFSScopedEntry{}
	for _, v := range d.Rows {
		by[v.Path] = v
	}
	var files, dirs, blocks, entries, indexes int
	var logical int64
	for _, x := range ext.Rows {
		v, ok := by[x.Path]
		if !ok || v.Inode != x.Inode || v.Parent != x.Parent || v.Mode != x.Mode || v.Format != x.Format || v.Size != x.InodeSize || v.RecordSHA != id(x.RecordSHA) {
			t.Fatal("exact namespace and source inode", x.Path)
		}
		if x.SHA != "" {
			b, e := ReadXFSScopedRange(ctx, f, d, &v, 0, x.Size, x.Size, 8<<20)
			if e != nil || sha256.Sum256(b) != id(x.SHA) {
				t.Fatal("actual producer payload", x.Path, e)
			}
			files++
			logical += x.Size
		}
		if x.TargetSHA != "" && v.TargetSHA != id(x.TargetSHA) {
			t.Fatal("literal link")
		}
	}
	for _, x := range q.Rows {
		v := by[x.Path]
		if v.Parent != x.Parent || len(v.DirectoryBlocks) != len(x.Blocks) {
			t.Fatal("directory block inventory")
		}
		for i, p := range x.Blocks {
			a := v.DirectoryBlocks[i]
			if a.Logical != p.Logical || a.Offset != p.Offset || a.Magic != p.Magic || a.CRC != p.CRC || a.SHA != id(p.SHA) {
				t.Fatal("directory original block", x.Path, i)
			}
			if p.Magic == 0x3df1 {
				var want []idx
				var best []uint16
				if e = json.Unmarshal(p.Entries, &want); e != nil {
					t.Fatal(e)
				}
				if e = json.Unmarshal(p.BestFree, &best); e != nil {
					t.Fatal(e)
				}
				if len(a.Index) != len(want) || len(a.LeafBests) != len(best) {
					t.Fatal("leaf index size")
				}
				for j, z := range want {
					if a.Index[j].Hash != z.Hash || a.Index[j].Address != z.Address {
						t.Fatal("leaf index")
					}
				}
				for j, z := range best {
					if a.LeafBests[j] != z {
						t.Fatal("leaf bests")
					}
				}
				indexes += len(a.Index)
			} else {
				var want []entry
				var best [][2]uint16
				if e = json.Unmarshal(p.Entries, &want); e != nil {
					t.Fatal(e)
				}
				if e = json.Unmarshal(p.BestFree, &best); e != nil {
					t.Fatal(e)
				}
				if len(a.Entries) != len(want) || len(a.BestFree) != len(best) {
					t.Fatal("data entry count")
				}
				for j, z := range want {
					v := a.Entries[j]
					if v.Name != z.Name || v.Inode != z.Inode || v.Type != z.Type || v.Address != z.Address || v.Hash != z.Hash || v.Offset != z.Offset {
						t.Fatal("entry proof", j)
					}
				}
				for j, z := range best {
					if a.BestFree[j] != z {
						t.Fatal("best free")
					}
				}
				entries += len(want)
				if len(a.Index) > 0 {
					if len(a.Index) != len(x.Index) {
						t.Fatal("embedded index size")
					}
					for j, z := range x.Index {
						if a.Index[j].Hash != z.Hash || a.Index[j].Address != z.Address {
							t.Fatal("embedded index")
						}
					}
					indexes += len(a.Index)
				}
			}
			blocks++
		}
		dirs++
	}
	if bad, e := BuildXFSScopedDirectory(ctx, f, st.Size(), id(q.FileSHA), st.Size(), 8<<20, 8<<20, 4096, 32, 20, 10000, 10000, 10000); e == nil || bad != nil {
		t.Fatal("directory row budget")
	}
	if files != 288 || dirs != 2 || blocks != 5 || entries != 290 || indexes != 290 {
		t.Fatal("inventory", files, dirs, blocks, entries, indexes)
	}
	t.Logf("actual original multi-AG filesystem rows=%d regular=%d logical=%d block/leaf dirs=%d blocks=%d indexed names=%d", len(d.Rows), files, logical, dirs, blocks, entries)
}

func TestXFSNodeDirectory4612(t *testing.T) {
	type entry struct {
		Name          string
		Inode         uint64
		Type          byte
		Address, Hash uint32
		Offset        uint16
	}
	type idx struct{ Hash, Address uint32 }
	type ptr struct{ Hash, Before uint32 }
	type block struct {
		Logical, Offset           int64
		Magic, CRC, Forward, Back uint32
		SHA                       string
		Entries                   json.RawMessage
		BestFree                  json.RawMessage
		Pointers                  []ptr
	}
	var q struct {
		FileSHA string
		Rows    []struct {
			Path          string
			Inode, Parent uint64
			Blocks        []block
			Entries       []entry
			Index         []idx
		}
	}
	type extrow struct {
		Path, SHA, TargetSHA, RecordSHA string
		Inode, Parent                   uint64
		Mode                            uint16
		Format                          byte
		Size, InodeSize                 int64
	}
	var ext struct {
		FileSHA string
		Rows    []extrow
	}
	read := func(p string, v any) {
		t.Helper()
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, v); e != nil {
			t.Fatal(e)
		}
	}
	read("/tmp/zs-resume/studies/4611/out/result.json", &q)
	read("/tmp/zs-resume/studies/4610/out/result.json", &ext)
	id := func(s string) [32]byte {
		b, e := hex.DecodeString(s)
		if e != nil || len(b) != 32 {
			t.Fatal("digest")
		}
		return [32]byte(b)
	}
	ctx := context.Background()
	f, e := os.Open(filepath.Join(os.Getenv("ZS4609_INPUT"), "source.xfs"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	d, e := BuildXFSScopedDirectory(ctx, f, st.Size(), id(q.FileSHA), st.Size(), 16<<20, 16<<20, 4096, 2000, 20, 20000, 20000, 20000)
	if e != nil {
		t.Fatal(e)
	}
	if len(d.Rows) != len(ext.Rows) {
		t.Fatal("namespace count", len(d.Rows))
	}
	by := map[string]XFSScopedEntry{}
	for _, v := range d.Rows {
		by[v.Path] = v
	}
	var files, blocks, entries, indexes int
	var logical int64
	for _, x := range ext.Rows {
		v, ok := by[x.Path]
		if !ok || v.Inode != x.Inode || v.Parent != x.Parent || v.Mode != x.Mode || v.Format != x.Format || v.Size != x.InodeSize || v.RecordSHA != id(x.RecordSHA) {
			t.Fatal("exact namespace and source inode", x.Path)
		}
		if x.SHA != "" {
			b, e := ReadXFSScopedRange(ctx, f, d, &v, 0, x.Size, x.Size, 8<<20)
			if e != nil || sha256.Sum256(b) != id(x.SHA) {
				t.Fatal("actual producer payload", x.Path, e)
			}
			files++
			logical += x.Size
		}
		if x.TargetSHA != "" && v.TargetSHA != id(x.TargetSHA) {
			t.Fatal("literal link")
		}
	}
	for _, x := range q.Rows {
		v := by[x.Path]
		if v.Parent != x.Parent || len(v.DirectoryBlocks) != len(x.Blocks) {
			t.Fatal("directory block inventory")
		}
		for i, p := range x.Blocks {
			a := v.DirectoryBlocks[i]
			if a.Logical != p.Logical || a.Offset != p.Offset || a.Magic != p.Magic || a.CRC != p.CRC || a.SHA != id(p.SHA) {
				t.Fatal("directory original block", x.Path, i)
			}
			switch p.Magic {
			case 0x3ebe:
				if len(a.Pointers) != len(p.Pointers) {
					t.Fatal("node pointers")
				}
				for j, z := range p.Pointers {
					if a.Pointers[j].Hash != z.Hash || a.Pointers[j].Before != z.Before {
						t.Fatal("root separator")
					}
				}
			case 0x3dff:
				var want []idx
				if e = json.Unmarshal(p.Entries, &want); e != nil {
					t.Fatal(e)
				}
				if len(a.Index) != len(want) || a.Forward != p.Forward || a.Back != p.Back {
					t.Fatal("leaf siblings/count")
				}
				for j, z := range want {
					if a.Index[j].Hash != z.Hash || a.Index[j].Address != z.Address {
						t.Fatal("leaf index")
					}
				}
				indexes += len(a.Index)
			case 0x58444633:
				var best []uint16
				if e = json.Unmarshal(p.BestFree, &best); e != nil {
					t.Fatal(e)
				}
				if len(best) != len(a.LeafBests) {
					t.Fatal("free index size")
				}
				for j, z := range best {
					if a.LeafBests[j] != z {
						t.Fatal("free index")
					}
				}
			default:
				var want []entry
				var best [][2]uint16
				if e = json.Unmarshal(p.Entries, &want); e != nil {
					t.Fatal(e)
				}
				if e = json.Unmarshal(p.BestFree, &best); e != nil {
					t.Fatal(e)
				}
				if len(a.Entries) != len(want) || len(a.BestFree) != len(best) {
					t.Fatal("data entry count")
				}
				for j, z := range want {
					v := a.Entries[j]
					if v.Name != z.Name || v.Inode != z.Inode || v.Type != z.Type || v.Address != z.Address || v.Hash != z.Hash || v.Offset != z.Offset {
						t.Fatal("entry proof", j)
					}
				}
				for j, z := range best {
					if a.BestFree[j] != z {
						t.Fatal("best free")
					}
				}
				entries += len(want)
			}
			blocks++
		}
	}
	if files != 902 || blocks != 12 || entries != 902 || indexes != 902 {
		t.Fatal("inventory", files, blocks, entries, indexes)
	}
	t.Logf("actual original XFS node directory rows=%d regular=%d logical=%d blocks=%d indexed names=%d", len(d.Rows), files, logical, blocks, entries)
}
