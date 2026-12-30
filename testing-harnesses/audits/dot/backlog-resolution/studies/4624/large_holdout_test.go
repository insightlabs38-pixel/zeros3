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

type ufs4617Count struct {
	r    io.ReaderAt
	read int64
}

func (n *ufs4617Count) ReadAt(p []byte, o int64) (int, error) {
	k, e := n.r.ReadAt(p, o)
	n.read += int64(k)
	return k, e
}
func TestUFSScopedDirectory4617(t *testing.T) {
	type row struct {
		Path, SHA, RecordSHA, TargetSHA string
		Inode, Parent, Group, UID, GID  uint32
		Offset, Size, Held, TargetBytes int64
		Mode, Links                     uint16
		CRC                             *uint32
		Inline                          bool
		Runs                            []struct {
			Logical, Fragment, Bytes int64
			Offset                   *int64
			SHA                      string
		}
		Children []struct {
			Name   string
			Inode  uint32
			Type   byte
			Offset int64
			Reclen uint16
		}
	}
	var m struct {
		Rows []struct {
			File, FileSHA, LabelSHA, SuperSHA                        string
			Version                                                  int
			Base, LabelBytes, SuperOffset, BlockBytes, FragmentBytes int64
			SuperCRC                                                 *uint32
			MetaCheck, Groups, InodesPerGroup, FragmentsPerGroup     uint32
			MBR                                                      *struct{ SHA string }
			GroupReceipts                                            []struct {
				Group, UsedOffset, FreeOffset uint32
				Offset                        int64
				SHA                           string
				CRC                           *uint32
			}
			Rows []row
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4616/out/result.json")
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
	var rows, links, queries, groups int
	var physical int64
	for _, q := range m.Rows {
		f, e := os.Open(filepath.Join(os.Getenv("ZS4614_INPUT"), q.File))
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		mbr := -1
		if q.MBR != nil {
			mbr = 0
		}
		d, e := BuildUFSScopedDirectory(ctx, f, st.Size(), id(q.FileSHA), mbr, 0, st.Size(), 4<<20, 1<<20, 31, 100, 100, 20, 1000)
		if e != nil {
			t.Fatal(q.File, e)
		}
		if d.Version != q.Version || d.Base != q.Base || d.LabelBytes != q.LabelBytes || d.LabelSHA != id(q.LabelSHA) || d.SuperSHA != id(q.SuperSHA) || d.SuperOffset != q.SuperOffset || d.BlockBytes != q.BlockBytes || d.FragmentBytes != q.FragmentBytes || d.MetaCheck != q.MetaCheck || d.Groups != q.Groups || d.InodesPerGroup != q.InodesPerGroup || d.FragmentsPerGroup != q.FragmentsPerGroup || len(d.Rows) != len(q.Rows) || len(d.GroupReceipts) != len(q.GroupReceipts) || (d.HasSuperCRC != (q.SuperCRC != nil)) {
			t.Fatal("source superblock identity")
		}
		if q.SuperCRC != nil && d.SuperCRC != *q.SuperCRC {
			t.Fatal("superblock check-hash")
		}
		if q.MBR != nil && d.MBRSHA != id(q.MBR.SHA) {
			t.Fatal("MBR identity")
		}
		for i, p := range q.GroupReceipts {
			a := d.GroupReceipts[i]
			if a.Group != p.Group || a.Offset != p.Offset || a.UsedOffset != p.UsedOffset || a.FreeOffset != p.FreeOffset || a.SHA != id(p.SHA) || a.HasCRC != (p.CRC != nil) || p.CRC != nil && a.CRC != *p.CRC {
				t.Fatal("group allocation proof", i)
			}
			groups++
		}
		for i, x := range q.Rows {
			v := d.Rows[i]
			if v.Path != x.Path || v.Inode != x.Inode || v.Parent != x.Parent || v.Group != x.Group || v.Offset != x.Offset || v.Size != x.Size || v.Mode != x.Mode || v.Held != x.Held || v.UID != x.UID || v.GID != x.GID || v.Links != x.Links || v.RecordSHA != id(x.RecordSHA) || v.HasCRC != (x.CRC != nil) || x.CRC != nil && v.CRC != *x.CRC || v.Inline != x.Inline || len(v.Children) != len(x.Children) || len(v.Runs) != len(x.Runs) {
				t.Fatal("inode identity", q.File, i)
			}
			for j, p := range x.Children {
				a := v.Children[j]
				if a.Name != p.Name || a.Inode != p.Inode || a.Type != p.Type || a.Offset != p.Offset || a.RecordBytes != p.Reclen {
					t.Fatal("directory tag")
				}
			}
			for j, p := range x.Runs {
				a := v.Runs[j]
				off := int64(-1)
				if p.Offset != nil {
					off = *p.Offset
				}
				if a.Logical != p.Logical || a.Fragment != p.Fragment || a.Offset != off || a.Bytes != p.Bytes || a.SHA != id(p.SHA) {
					t.Fatal("direct fragment proof")
				}
			}
			if x.TargetSHA != "" {
				if int64(len(v.Target)) != x.TargetBytes || v.TargetSHA != id(x.TargetSHA) || sha256.Sum256(v.Target) != id(x.TargetSHA) {
					t.Fatal("literal link")
				}
				links++
			}
			if x.SHA != "" && v.DataSHA != id(x.SHA) {
				t.Fatal("whole logical identity")
			}
			if v.Mode&0xf000 == 0x8000 {
				b, e := ReadUFSScopedRange(ctx, f, d, &v, 0, v.Size, v.Size, 1<<20)
				if e != nil || sha256.Sum256(b) != id(x.SHA) {
					t.Fatal("original payload")
				}
				for j := int64(0); j < 19; j++ {
					off := (j*11 + j*j) % v.Size
					n := min(1+j%17, v.Size-off)
					a := &ufs4617Count{r: f}
					z, e := ReadUFSScopedRange(ctx, a, d, &v, off, n, n, 100)
					if e != nil || !bytes.Equal(z, b[off:off+n]) {
						t.Fatal("selected proof")
					}
					deny := &ufs4617Count{r: f}
					if z, e := ReadUFSScopedRange(ctx, deny, d, &v, off, n, n, a.read-1); e == nil || z != nil || deny.read != 0 {
						t.Fatal("selected budget")
					}
					queries++
					physical += a.read
				}
			}
			rows++
		}
		f.Close()
	}
	if rows != 21 || links != 3 || queries != 171 {
		t.Fatal("original inventory", rows, links, queries)
	}
	t.Logf("actual UFS1/UFS2/MBR original rows=%d groups=%d literal links=%d selected queries=%d physical=%d", rows, groups, links, queries, physical)
}

func TestUFSIndirect4622(t *testing.T) {
	type row struct {
		Path, SHA, RecordSHA, TargetSHA string
		Inode, Parent, Group, UID, GID  uint32
		Offset, Size, Held, TargetBytes int64
		Mode, Links                     uint16
		Inline                          bool
		Runs                            []struct {
			Logical, Fragment, Bytes int64
			Offset                   *int64
			SHA                      string
		}
		Indirect []struct {
			Fragment        uint64
			Offset, Logical int64
			Depth           int
			Blocks          uint64
			SHA             string
		}
		Children []struct {
			Name   string
			Inode  uint32
			Type   byte
			Offset int64
			Reclen uint16
		}
	}
	var m struct {
		Rows []struct {
			File, FileSHA, SuperSHA                   string
			Version                                   int
			SuperOffset, BlockBytes, FragmentBytes    int64
			Groups, InodesPerGroup, FragmentsPerGroup uint32
			Rows                                      []row
			IndirectCount                             int
			HoleBytes                                 int64
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4621/out/result.json")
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
	var rows, indirects, links, queries, aliases int
	var physical int64
	for _, q := range m.Rows {
		f, e := os.Open(filepath.Join(os.Getenv("ZS4619_INPUT"), q.File))
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		d, e := BuildUFSScopedDirectory(ctx, f, st.Size(), id(q.FileSHA), -1, -1, st.Size(), 8<<20, 32<<20, 4096, 100, 1000, 20, 10000)
		if e != nil {
			t.Fatal(q.File, e)
		}
		if d.Version != q.Version || d.Base != 0 || d.SuperSHA != id(q.SuperSHA) || d.SuperOffset != q.SuperOffset || d.BlockBytes != q.BlockBytes || d.FragmentBytes != q.FragmentBytes || d.Groups != q.Groups || d.InodesPerGroup != q.InodesPerGroup || d.FragmentsPerGroup != q.FragmentsPerGroup || len(d.Rows) != len(q.Rows) {
			t.Fatal("raw source superblock")
		}
		seen := map[uint32]bool{}
		for i, x := range q.Rows {
			v := d.Rows[i]
			if v.Path != x.Path || v.Inode != x.Inode || v.Parent != x.Parent || v.Group != x.Group || v.Offset != x.Offset || v.Size != x.Size || v.Mode != x.Mode || v.Held != x.Held || v.UID != x.UID || v.GID != x.GID || v.Links != x.Links || v.RecordSHA != id(x.RecordSHA) || v.Inline != x.Inline || len(v.Children) != len(x.Children) || len(v.Runs) != len(x.Runs) || len(v.Indirect) != len(x.Indirect) {
				t.Fatal("inode identity", q.File, i, x.Path, len(v.Indirect), len(x.Indirect))
			}
			if seen[v.Inode] {
				aliases++
			}
			seen[v.Inode] = true
			for j, p := range x.Children {
				a := v.Children[j]
				if a.Name != p.Name || a.Inode != p.Inode || a.Type != p.Type || a.Offset != p.Offset || a.RecordBytes != p.Reclen {
					t.Fatal("directory tag")
				}
			}
			for j, p := range x.Runs {
				a := v.Runs[j]
				off := int64(-1)
				if p.Offset != nil {
					off = *p.Offset
				}
				if a.Logical != p.Logical || a.Fragment != p.Fragment || a.Offset != off || a.Bytes != p.Bytes || a.SHA != id(p.SHA) {
					t.Fatal("data fragment proof", x.Path, j)
				}
			}
			for j, p := range x.Indirect {
				a := v.Indirect[j]
				if a.Fragment != p.Fragment || a.Offset != p.Offset || a.Logical != p.Logical || a.Depth != p.Depth || a.Blocks != p.Blocks || a.SHA != id(p.SHA) {
					t.Fatal("indirect block proof", x.Path, j)
				}
				indirects++
			}
			if x.TargetSHA != "" {
				if int64(len(v.Target)) != x.TargetBytes || v.TargetSHA != id(x.TargetSHA) || sha256.Sum256(v.Target) != id(x.TargetSHA) {
					t.Fatal("literal link")
				}
				links++
			}
			if x.SHA != "" && v.DataSHA != id(x.SHA) {
				t.Fatal("whole data identity")
			}
			if v.Mode&0xf000 == 0x8000 {
				b, e := ReadUFSScopedRange(ctx, f, d, &v, 0, v.Size, v.Size, 16<<20)
				if e != nil || sha256.Sum256(b) != id(x.SHA) {
					t.Fatal("original full payload", x.Path, e)
				}
				if v.Size > 1<<20 {
					fan := d.BlockBytes / int64(4*q.Version)
					if q.Version == 1 {
						fan = d.BlockBytes / 4
					}
					for _, cut := range []int64{0, 12 * d.BlockBytes, (12 + fan) * d.BlockBytes, v.Size - 417} {
						for j := int64(-13); j <= 13; j += 13 {
							off := max(int64(0), cut+j)
							n := min(int64(447), v.Size-off)
							a := &ufs4617Count{r: f}
							z, e := ReadUFSScopedRange(ctx, a, d, &v, off, n, n, 8192)
							if e != nil || !bytes.Equal(z, b[off:off+n]) {
								t.Fatal("indirect boundary", x.Path, off, e)
							}
							queries++
							physical += a.read
						}
					}
				}
			}
			rows++
		}
		f.Close()
	}
	if rows != 618 || indirects != 14 || links != 4 || aliases != 2 || queries != 48 {
		t.Fatal("original inventory", rows, indirects, links, aliases, queries)
	}
	t.Logf("actual raw UFS1/2 producer rows=%d indirect blocks=%d links=%d aliases=%d boundary queries=%d physical=%d", rows, indirects, links, aliases, queries, physical)
}
