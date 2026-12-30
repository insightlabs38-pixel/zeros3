package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ntfs4546Count struct {
	r      io.ReaderAt
	read   int64
	change int64
}

func (n *ntfs4546Count) ReadAt(p []byte, o int64) (int, error) {
	k, e := n.r.ReadAt(p, o)
	n.read += int64(k)
	if n.change >= o && n.change < o+int64(k) {
		p[n.change-o] ^= 1
	}
	return k, e
}
func TestNTFSSelected4546(t *testing.T) {
	type run struct {
		Logical, Bytes int64
		Offset         *int64
	}
	type stream struct {
		Name, SHA          string
		Nonresident        bool
		Size, Init, Offset int64
		Runs               []run
	}
	type row struct {
		Cluster, Sector, RecordBytes, MFTSize int64
		FileSHA                               string
		MFTRuns                               []run
		Records                               []struct {
			Inode           uint64
			Name, RecordSHA string
			Streams         []stream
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
	ctx := context.Background()
	files, streams, resident := 0, 0, 0
	var logical, physical, queries int64
	for _, panel := range []struct{ ID, Env string }{{"4541", "ZS4540_INPUT"}, {"4543", "ZS4542_INPUT"}, {"4545", "ZS4544_INPUT"}} {
		var m struct{ Rows []row }
		if e := json.Unmarshal(read("/tmp/zs-resume/studies/"+panel.ID+"/out/result.json"), &m); e != nil {
			t.Fatal(e)
		}
		for _, q := range m.Rows {
			path := fmt.Sprintf("c%d/source.ntfs", q.Cluster)
			if panel.ID == "4543" {
				path = fmt.Sprintf("s4096c%d/source.ntfs", q.Cluster)
			} else if panel.ID == "4545" {
				path = "sparse/source.ntfs"
			}
			f, e := os.Open(filepath.Join(os.Getenv(panel.Env), path))
			if e != nil {
				t.Fatal(e)
			}
			st, e := f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			wh := id(q.FileSHA)
			var selectors []NTFSStreamSelector
			var expected []stream
			var recSHA [][32]byte
			for _, r := range q.Records {
				for _, v := range r.Streams {
					selectors = append(selectors, NTFSStreamSelector{r.Inode, 5, r.Name, v.Name})
					expected = append(expected, v)
					recSHA = append(recSHA, id(r.RecordSHA))
				}
			}
			d, e := BuildNTFSSelectedDirectory(ctx, f, st.Size(), wh, selectors, st.Size(), 1<<20, 32<<20, 4096, 1000, 1000, 10000, 10000)
			if e != nil {
				t.Fatal(panel.ID, q.Cluster, e)
			}
			if d.SourceSHA != wh || d.SectorBytes != q.Sector || d.ClusterBytes != q.Cluster || d.RecordBytes != q.RecordBytes || d.MFTSize != q.MFTSize || len(d.Streams) != len(expected) || len(d.MFTRuns) != len(q.MFTRuns) {
				t.Fatal("directory geometry")
			}
			for i, v := range expected {
				a := d.Streams[i]
				if a.RecordSHA != recSHA[i] || a.Size != v.Size || a.Resident == v.Nonresident || len(a.Runs) != len(v.Runs) {
					t.Fatal("stream identity", panel.ID, i)
				}
				if a.Resident {
					resident++
					if a.ResidentOffset != v.Offset {
						t.Fatal("resident offset")
					}
				} else {
					if a.Initialized != v.Init {
						t.Fatal("initialized extent")
					}
					for j, r := range v.Runs {
						p := a.Runs[j]
						off := int64(-1)
						if r.Offset != nil {
							off = *r.Offset
						}
						if p.Logical != r.Logical || p.Offset != off || p.Bytes != r.Bytes {
							t.Fatal("run identity")
						}
					}
				}
				full, e := ReadNTFSSelectedRange(ctx, f, d, i, 0, a.Size, a.Size, 32<<20)
				if e != nil || sha256.Sum256(full) != id(v.SHA) {
					t.Fatal("external exact stream", panel.ID, i, e)
				}
				logical += a.Size
				streams++
				if a.Size == 0 {
					continue
				}
				for j := int64(0); j < 24; j++ {
					off := (j*311 + j*j*19) % a.Size
					n := min(19+j*13, a.Size-off)
					r := &ntfs4546Count{r: f, change: -1}
					z, e := ReadNTFSSelectedRange(ctx, r, d, i, off, n, n, 8192)
					if e != nil || !bytes.Equal(z, full[off:off+n]) {
						t.Fatal("selected range", panel.ID, i, j, e)
					}
					if r.read > 8192 {
						t.Fatal("physical read budget")
					}
					if r.read > 0 {
						deny := &ntfs4546Count{r: f, change: -1}
						if z, e := ReadNTFSSelectedRange(ctx, deny, d, i, off, n, n, r.read-1); e == nil || z != nil || deny.read != 0 {
							t.Fatal("physical budget precheck")
						}
					}
					physical += r.read
					queries++
				}
				if panel.ID == "4545" {
					if len(a.Pages) != 1 || a.Pages[0].Bytes != 113 {
						t.Fatal("sparse page footprint")
					}
					z := &ntfs4546Count{r: f, change: -1}
					p, e := ReadNTFSSelectedRange(ctx, z, d, i, 2097152, 4096, 4096, 0)
					if e != nil || z.read != 0 || !bytes.Equal(p, make([]byte, 4096)) {
						t.Fatal("sparse zero read", e)
					}
				}
				if !a.Resident && len(a.Pages) > 0 {
					p := a.Pages[0]
					bad := &ntfs4546Count{r: f, change: p.Offset}
					if z, e := ReadNTFSSelectedRange(ctx, bad, d, i, p.Logical, 1, 1, p.Bytes); e == nil || z != nil {
						t.Fatal("selected page proof")
					}
				}
			}
			f.Close()
			files++
		}
	}
	if files != 5 || streams != 29 || logical != 6542416 || resident != 18 {
		t.Fatal("inventory", files, streams, logical, resident)
	}
	t.Logf("actual files=%d streams=%d logical=%d resident=%d exact selected queries=%d physical=%d", files, streams, logical, resident, queries, physical)
}

func TestNTFSRootIndex4549(t *testing.T) {
	type entry struct {
		Inode, Parent uint64
		Seq           uint16
		Name          string
		Namespace     byte
	}
	type node struct {
		VCN, LogicalOffset int64
		Depth              int
		RawSHA, FixedSHA   string
	}
	type extension struct {
		Inode  uint64
		Seq    uint16
		RawSHA string
	}
	ctx := context.Background()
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
	files, names, nodes, exts, maxDepth := 0, 0, 0, 0, 0
	for _, panel := range []struct{ ID, Env string }{{"4540", "ZS4540_INPUT"}, {"4542", "ZS4542_INPUT"}, {"4547", "ZS4547_INPUT"}} {
		var m struct {
			Rows []struct {
				File, FileSHA, RootRecordSHA string
				BlockBytes, VCNUnit          int64
				Nodes                        []node
				Entries                      []entry
				ExtensionRecords             []extension
				UserNames                    int
			}
		}
		if e := json.Unmarshal(read("/tmp/zs-resume/studies/4548/out/"+panel.ID+".json"), &m); e != nil {
			t.Fatal(e)
		}
		var raw struct {
			Rows []struct {
				File  string
				Files []struct {
					Name, SHA string
					Bytes     int64
					Inode     uint64
				}
			}
		}
		if panel.ID == "4547" {
			if e := json.Unmarshal(read("/tmp/zs-resume/studies/4547/out/result.json"), &raw); e != nil {
				t.Fatal(e)
			}
		}
		for i, q := range m.Rows {
			f, e := os.Open(filepath.Join(os.Getenv(panel.Env), q.File))
			if e != nil {
				t.Fatal(e)
			}
			st, e := f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			wh := id(q.FileSHA)
			d, e := BuildNTFSRootDirectory(ctx, f, st.Size(), wh, st.Size(), 4<<20, 1<<20, 10000, 10000, 1000, 10000, 16)
			if e != nil {
				t.Fatal(panel.ID, q.File, e)
			}
			if d.RootRecordSHA != id(q.RootRecordSHA) || d.BlockBytes != q.BlockBytes || d.VCNUnit != q.VCNUnit || len(d.Nodes) != len(q.Nodes) || len(d.Entries) != len(q.Entries) || len(d.Extensions) != len(q.ExtensionRecords) {
				t.Fatal("directory inventory", q.File)
			}
			for i, a := range q.Entries {
				v := d.Entries[i]
				if v.Inode != a.Inode || v.Parent != a.Parent || v.Sequence != a.Seq || v.Name != a.Name || v.Namespace != a.Namespace {
					t.Fatal("index exact entry", q.File, i)
				}
			}
			for i, a := range q.Nodes {
				v := d.Nodes[i]
				if v.VCN != a.VCN || v.LogicalOffset != a.LogicalOffset || v.Depth != a.Depth || v.RawSHA != id(a.RawSHA) || v.FixedSHA != id(a.FixedSHA) {
					t.Fatal("index node proof", q.File, i)
				}
				maxDepth = max(maxDepth, v.Depth)
			}
			for i, a := range q.ExtensionRecords {
				v := d.Extensions[i]
				if v.Inode != a.Inode || v.Sequence != a.Seq || v.RawSHA != id(a.RawSHA) {
					t.Fatal("extension proof")
				}
			}
			if len(d.Nodes) > 0 {
				if p, e := BuildNTFSRootDirectory(ctx, f, st.Size(), wh, st.Size(), 4<<20, 1<<20, 10000, 10000, 1000, 10000, 0); e == nil || p != nil {
					t.Fatal("depth budget")
				}
			}
			if panel.ID == "4547" {
				var sel []NTFSStreamSelector
				for _, a := range raw.Rows[i].Files {
					sel = append(sel, NTFSStreamSelector{a.Inode, 5, a.Name, ""})
				}
				p, e := BuildNTFSSelectedDirectory(ctx, f, st.Size(), wh, sel, st.Size(), 4<<20, 4<<20, 4096, 1000, 10000, 10000, 10000)
				if e != nil {
					t.Fatal("index-selected stream", q.File, e)
				}
				for i, a := range raw.Rows[i].Files {
					z, e := ReadNTFSSelectedRange(ctx, f, p, i, 0, a.Bytes, a.Bytes, 1<<20)
					if e != nil || sha256.Sum256(z) != id(a.SHA) {
						t.Fatal("exact selected inode payload", fmt.Sprint(a.Name), e)
					}
				}
			}
			f.Close()
			files++
			names += q.UserNames
			nodes += len(q.Nodes)
			exts += len(q.ExtensionRecords)
		}
	}
	if files != 6 || names != 406 || nodes != 45 || exts != 1 || maxDepth != 2 {
		t.Fatal("inventory", files, names, nodes, exts, maxDepth)
	}
	t.Logf("actual root dirs=%d names=%d nodes=%d extension records=%d depth=%d", files, names, nodes, exts, maxDepth)
}

func TestNTFSAttributeList4552(t *testing.T) {
	type record struct {
		Inode           uint64
		Name, RecordSHA string
		Extensions      int
		Streams         []struct {
			Name, SHA, DataRecordSHA string
			Nonresident              bool
			Size, Offset             int64
			DataInode                uint64
			DataSequence             uint16
		}
	}
	var m struct {
		Rows []struct {
			Sector, Cluster int64
			FileSHA         string
			Records         []record
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4551/out/result.json")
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
	var total int64
	files, streams, exts := 0, 0, 0
	for _, q := range m.Rows {
		path := "s512/source.ntfs"
		if q.Sector == 4096 {
			path = "s4096/source.ntfs"
		}
		f, e := os.Open(filepath.Join(os.Getenv("ZS4550_INPUT"), path))
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		wh := id(q.FileSHA)
		var sel []NTFSStreamSelector
		for _, r := range q.Records {
			for _, v := range r.Streams {
				sel = append(sel, NTFSStreamSelector{r.Inode, 5, r.Name, v.Name})
			}
		}
		d, e := BuildNTFSSelectedDirectory(ctx, f, st.Size(), wh, sel, st.Size(), 4<<20, 4<<20, 4096, 1000, 1000, 10000, 10000)
		if e != nil {
			t.Fatal(q.Sector, e)
		}
		i := 0
		for _, r := range q.Records {
			seen := map[uint64]bool{}
			for _, v := range r.Streams {
				a := d.Streams[i]
				if a.RecordSHA != id(r.RecordSHA) || a.DataRecordSHA != id(v.DataRecordSHA) || a.DataInode != v.DataInode || a.DataSequence != v.DataSequence || a.Size != v.Size || a.Resident == v.Nonresident || a.Resident && a.ResidentOffset != v.Offset {
					t.Fatal("attribute receipt", q.Sector, i)
				}
				if a.DataInode != r.Inode {
					seen[a.DataInode] = true
				}
				z, e := ReadNTFSSelectedRange(ctx, f, d, i, 0, a.Size, a.Size, 1<<20)
				if e != nil || sha256.Sum256(z) != id(v.SHA) {
					t.Fatal("selected stream", q.Sector, i, e)
				}
				if len(z) > 1 {
					off := int64(len(z) / 3)
					tail, e := ReadNTFSSelectedRange(ctx, f, d, i, off, int64(len(z))-off, int64(len(z)), 1<<20)
					if e != nil || !bytes.Equal(tail, z[off:]) {
						t.Fatal("selected suffix", e)
					}
				}
				total += a.Size
				streams++
				i++
			}
			if len(seen) != r.Extensions {
				t.Fatal("extension coverage", len(seen), r.Extensions)
			}
			exts += len(seen)
		}
		if z, e := BuildNTFSSelectedDirectory(ctx, f, st.Size(), wh, sel, st.Size(), 128, 4<<20, 4096, 1000, 1000, 10000, 10000); e == nil || z != nil {
			t.Fatal("metadata budget")
		}
		f.Close()
		files++
	}
	if files != 2 || streams != 118 || total != 111396 || exts != 60 {
		t.Fatal("inventory", files, streams, total, exts)
	}
	t.Logf("actual volumes=%d streams=%d ext records=%d logical=%d", files, streams, exts, total)
}

func TestNTFSDirectoryTree4556(t *testing.T) {
	type entry struct {
		Inode, Parent        uint64
		Seq                  uint16
		Path, RecordSHA, SHA string
		Directory, Reparse   bool
		Bytes                int64
	}
	var m struct {
		Rows []struct {
			File, FileSHA string
			Dirs          []struct {
				Inode               uint64
				Path, RootRecordSHA string
				Entries             []json.RawMessage
				Nodes               []json.RawMessage
			}
			Entries []entry
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4555/out/result.json")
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
	files, entries, dirs, aliases, opaque := 0, 0, 0, 0, 0
	var dataBytes int64
	for _, q := range m.Rows {
		f, e := os.Open(filepath.Join(os.Getenv("ZS4553_INPUT"), q.File))
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		wh := id(q.FileSHA)
		d, e := BuildNTFSDirectoryTree(ctx, f, st.Size(), wh, st.Size(), 4<<20, 1<<20, 1000, 1000, 100, 1000, 10000, 10, 10)
		if e != nil {
			t.Fatal(q.File, e)
		}
		if len(d.Entries) != len(q.Entries) || len(d.Directories) != len(q.Dirs) {
			t.Fatal("tree inventory")
		}
		for i, p := range q.Dirs {
			x := d.Directories[i]
			if x.DirInode != p.Inode || x.RootRecordSHA != id(p.RootRecordSHA) || len(x.Entries) != len(p.Entries) || len(x.Nodes) != len(p.Nodes) {
				t.Fatal("directory receipt", q.File, i)
			}
		}
		var sel []NTFSStreamSelector
		var want []entry
		for i, x := range q.Entries {
			v := d.Entries[i]
			if v.Inode != x.Inode || v.Sequence != x.Seq || v.Parent != x.Parent || v.Path != x.Path || v.Directory != x.Directory || v.SpecialOpaque != x.Reparse || v.RecordSHA != id(x.RecordSHA) {
				t.Fatal("namespace member", q.File, i)
			}
			if v.LinksInView > 1 {
				aliases++
			}
			if v.SpecialOpaque {
				opaque++
			}
			if !v.Directory && !v.SpecialOpaque {
				name := v.Path[strings.LastIndex(v.Path, "/")+1:]
				sel = append(sel, NTFSStreamSelector{v.Inode, v.Parent, name, ""})
				want = append(want, x)
			}
		}
		p, e := BuildNTFSSelectedDirectory(ctx, f, st.Size(), wh, sel, st.Size(), 4<<20, 4<<20, 4096, 1000, 1000, 10000, 10000)
		if e != nil {
			t.Fatal("selected original children", q.File, e)
		}
		for i, x := range want {
			z, e := ReadNTFSSelectedRange(ctx, f, p, i, 0, x.Bytes, x.Bytes, 1<<20)
			if e != nil || sha256.Sum256(z) != id(x.SHA) {
				t.Fatal("selected original value", q.File, i, e)
			}
			dataBytes += x.Bytes
		}
		if z, e := BuildNTFSDirectoryTree(ctx, f, st.Size(), wh, st.Size(), 4<<20, 1<<20, 1000, 1000, 100, 1000, 10000, 0, 10); e == nil || z != nil {
			t.Fatal("tree depth budget")
		}
		f.Close()
		files++
		entries += len(d.Entries)
		dirs += len(d.Directories)
	}
	if files != 3 || entries != 16 || dirs != 6 || aliases != 2 || opaque != 3 {
		t.Fatal("inventory", files, entries, dirs, aliases, opaque)
	}
	t.Logf("actual public filesystems=%d directories=%d ordinary entries=%d linked names=%d opaque=%d selected logical bytes=%d", files, dirs, entries, aliases, opaque, dataBytes)
}

type ntfs4581Count struct {
	r    io.ReaderAt
	read int64
}

func (n *ntfs4581Count) ReadAt(p []byte, o int64) (int, error) {
	k, e := n.r.ReadAt(p, o)
	n.read += int64(k)
	return k, e
}
func TestNTFSStreamCatalog4581(t *testing.T) {
	type stream struct {
		Inode, Parent   uint64
		Path, Name, SHA string
		Size            int64
	}
	var m struct {
		Rows []struct {
			Set, File, FileSHA string
			Entries, Opaque    int
			Streams            []stream
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/4580/out/result.json")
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
	var total, oldRead, newRead int64
	var streams, volumes, opaque int
	for _, q := range m.Rows {
		env := "ZS" + q.Set + "_INPUT"
		if q.Set == "public" {
			env = "ZS4553_INPUT"
		}
		f, e := os.Open(filepath.Join(os.Getenv(env), q.File))
		if e != nil {
			t.Fatal(e)
		}
		st, e := f.Stat()
		if e != nil {
			t.Fatal(e)
		}
		wh := id(q.FileSHA)
		a := &ntfs4581Count{r: f}
		tree, e := BuildNTFSStreamCatalog(ctx, a, st.Size(), wh, st.Size(), 8<<20, 16<<20, 4096, 1<<20, 10000, 10000, 1000, 1000, 10000, 20, 20, 10000, 10000)
		if e != nil {
			t.Fatal(q.Set, q.File, e)
		}
		newRead += a.read
		if len(tree.Entries) != q.Entries || len(tree.Physical.Streams) != len(q.Streams) || len(tree.StreamSelectors) != len(q.Streams) {
			t.Fatal("catalog inventory", q.Set, q.File, len(tree.Entries), len(tree.Physical.Streams), len(q.Streams))
		}
		type key struct {
			inode uint64
			name  string
		}
		want := map[key]stream{}
		for _, s := range q.Streams {
			want[key{s.Inode, s.Name}] = s
		}
		for _, v := range tree.Entries {
			if v.SpecialOpaque {
				opaque++
			}
		}
		for i, p := range tree.Physical.Streams {
			v, ok := want[key{p.Selector.Inode, p.Selector.Stream}]
			if !ok || p.Size != v.Size || p.Selector.Parent != v.Parent || p.Selector.Name != v.Path[strings.LastIndex(v.Path, "/")+1:] {
				t.Fatal("stream identity", q.Set, q.File, i)
			}
			z, e := ReadNTFSSelectedRange(ctx, f, tree.Physical, i, 0, p.Size, p.Size, 16<<20)
			if e != nil || sha256.Sum256(z) != id(v.SHA) {
				t.Fatal("stream proof", v.Name, e)
			}
			total += p.Size
			streams++
		}
		b := &ntfs4581Count{r: f}
		_, e = BuildNTFSDirectoryTree(ctx, b, st.Size(), wh, st.Size(), 8<<20, 1<<20, 10000, 10000, 1000, 1000, 10000, 20, 20)
		if e != nil {
			t.Fatal(e)
		}
		_, e = BuildNTFSSelectedDirectory(ctx, b, st.Size(), wh, tree.StreamSelectors, st.Size(), 8<<20, 16<<20, 4096, 10000, 10000, 10000, 10000)
		if e != nil {
			t.Fatal(e)
		}
		if b.read-a.read < st.Size() {
			t.Fatal("source proof not reused", q.Set, b.read, a.read)
		}
		oldRead += b.read
		if q.Set == "4550" && volumes == 8 {
			if bad, e := BuildNTFSStreamCatalog(ctx, f, st.Size(), wh, st.Size(), 8<<20, 16<<20, 4096, 1<<20, 10000, 10000, 1000, 1000, 10000, 20, 20, len(q.Streams)-1, 10000); e == nil || bad != nil {
				t.Fatal("stream count budget")
			}
		}
		volumes++
		f.Close()
	}
	if volumes != 10 || streams != 162 || total != 7241300 || opaque != 3 {
		t.Fatal("inventory", volumes, streams, total, opaque)
	}
	t.Logf("actual original volumes=%d unique streams=%d logical bytes=%d explicit opaque rows=%d separate proof bytes=%d shared proof bytes=%d", volumes, streams, total, opaque, oldRead, newRead)
}
