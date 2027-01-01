package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

type proof5183 struct {
	File       string `json:"file"`
	Phase      int    `json:"phase"`
	Codec      string `json:"codec"`
	Start      int    `json:"start"`
	End        int    `json:"end"`
	Count      int    `json:"count"`
	Generation uint64 `json:"generation"`
	Commitment string `json:"commitment"`
	Schema     string `json:"schema"`
	SHA        string `json:"sha"`
	PrefixSHA  string `json:"prefix_sha"`
	Prefix     int    `json:"prefix"`
}

func TestNativeParquetTree5183(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := os.Getenv("ZS_ROOT5183")
	out := os.Getenv("ZS_OUT5183")
	must(os.MkdirAll(out, 0700))
	f, e := os.Open(filepath.Join(root, "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	var raw [][]byte
	var sizes []uint64
	var names []string
	for sc.Scan() {
		var r struct {
			V        uint64
			Filename string
		}
		must(json.Unmarshal(sc.Bytes(), &r))
		raw = append(raw, bytes.Clone(sc.Bytes()))
		sizes = append(sizes, r.V)
		names = append(names, r.Filename)
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if len(raw) != 21559 {
		t.Fatal(len(raw))
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer func() { s.Close() }()
	schema := &TypedSchema{Number: 1, Next: 5, Key: []uint32{1}, Fields: []TypedField{
		{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1},
		{ID: 2, Name: "size", Type: TypedType{Kind: TypedUint64}, Since: 1, Optional: true, Nullable: true},
		{ID: 3, Name: "filename", Type: TypedType{Kind: TypedText}, Since: 1},
		{ID: 4, Name: "source", Type: TypedType{Kind: TypedBinary}, Since: 1},
	}}
	head, e := s.TypedCreate(schema, "incremental Parquet real source")
	must(e)
	key := func(i int) []TypedValue { return []TypedValue{TypedUint(uint64(i))} }
	cell := func(id uint32, v TypedValue) TypedCell { return TypedCell{ID: id, TypedValue: v} }
	initial := TypedBatch{Expect: head.Gen}
	for i, v := range sizes {
		val := TypedUint(v)
		if i%31 == 0 {
			val = TypedValue{State: TypedNull}
		} else if i%37 == 0 {
			val = TypedValue{State: TypedMissing}
		}
		cells := []TypedCell{cell(3, TypedBytes(names[i])), cell(4, TypedBytes(raw[i]))}
		if val.State != TypedMissing {
			cells = append(cells, cell(2, val))
		}
		initial.Ops = append(initial.Ops, TypedOp{Op: "put", Key: key(i), Set: cells})
	}
	q, e := s.TypedCommit(head.ID, &initial)
	must(e)
	head = q.Root
	const width = 4096
	const nParts = 6
	const universe = nParts * width
	type arm struct {
		codec string
		head  *FileTreeRoot
	}
	aa := []arm{{codec: "none"}, {codec: "zstd"}}
	for i := range aa {
		aa[i].head, e = s.FileTreeCreate()
		must(e)
	}
	fields := []string{"id", "size", "source"}
	var receipts []proof5183
	for phase := 0; phase < 5; phase++ {
		if phase > 0 {
			b := TypedBatch{Expect: head.Gen}
			switch phase {
			case 1:
				for i := 17; i < 37; i++ {
					b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(i), Set: []TypedCell{cell(3, TypedBytes(names[i]+".changed"))}})
				}
			case 2:
				for i := 17; i < 37; i++ {
					b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(i), Set: []TypedCell{cell(2, TypedUint(sizes[i]+uint64(1000+i-17)))}})
				}
			case 3:
				b.Ops = []TypedOp{{Op: "delete", Key: key(18)}, {Op: "put", Key: key(len(raw) + 7), Set: []TypedCell{cell(2, TypedUint(sizes[1])), cell(3, TypedBytes(names[1])), cell(4, TypedBytes(raw[1]))}}}
			case 4:
				b.Evolve = []TypedChange{{Op: "add", Field: &typedFieldJSON{Name: "extra", Type: TypedType{Kind: TypedUint64}, Optional: true}}}
			}
			q, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = q.Root
		}
		rd, e := s.TypedOpen(head.ID, head.Gen)
		must(e)
		for j := range aa {
			a := &aa[j]
			old := a.head
			req := TypedParquetTreeRequest{Source: head.ID, Generation: head.Gen, Tree: old.Tree, TreeGeneration: old.Gen, From: 0, To: universe, Width: width, Fields: fields, Compression: a.codec}
			if phase > 0 {
				req.PriorCommitment = hex.EncodeToString(old.commit[:])
			}
			if phase == 1 {
				bad := req
				bad.PriorCommitment = fmt.Sprintf("%064d", 1)
				if _, err := s.TypedParquetTree(bad); err == nil {
					t.Fatal("wrong prior expected root accepted")
				}
				live, e := s.FileTreeRootAt(old.Tree, 0)
				must(e)
				if live.commit != old.commit {
					t.Fatal("failed edit committed")
				}
			}
			res, e := s.TypedParquetTree(req)
			must(e)
			if res.Source.commit != head.commit || res.Root.Gen != old.Gen+1 || res.Rewritten != []int{6, 0, 1, 2, 6}[phase] || res.Reused != 6-res.Rewritten {
				t.Fatal("materialization proof", phase, res)
			}
			if phase == 1 && (res.ScanBytes != 0 || res.ScannedRows != 0) {
				t.Fatal("unselected source read")
			}
			a.head = res.Root

			if phase > 0 {
				stale := req
				stale.Generation = head.ParentGen
				stale.TreeGeneration = old.Gen
				stale.PriorCommitment = hex.EncodeToString(old.commit[:])
				if _, e = s.TypedParquetTree(stale); e == nil {
					t.Fatal("stale no-op against retained prior target accepted")
				}
				live, e := s.FileTreeRootAt(a.head.Tree, 0)
				must(e)
				if live.commit != a.head.commit {
					t.Fatal("stale no-op changed target")
				}
			}
			rr, e := s.FileTreeOpenReader(a.head.Tree, a.head.Gen)
			must(e)
			mf, e := rr.Open("manifest.json")
			must(e)
			mb, e := io.ReadAll(io.NewSectionReader(mf, 0, mf.Info.Size))
			must(e)
			var m typedPQTreeManifest
			must(exactJSON(mb, &m))
			if m.Commitment != hex.EncodeToString(head.commit[:]) || m.Generation != head.Gen || len(m.Shards) != nParts {
				t.Fatal("manifest root receipt")
			}
			for i, sh := range m.Shards {
				f, e := rr.Open(sh.Name)
				must(e)
				actual, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				var stock bytes.Buffer
				st, e := rd.WriteParquet(&stock, TypedScan{Fields: fields, From: key(i * width), To: key((i + 1) * width), Limit: recScanMax, MaxBytes: 1 << 30}, 512, 16<<20, a.codec)
				must(e)
				if st.Next != "" || st.Rows != sh.Rows || !bytes.Equal(actual, stock.Bytes()) || typedPQTreeHex(actual) != sh.Whole || typedPQTreeHex(actual[:sh.Prefix]) != sh.PrefixSHA {
					t.Fatal("native vs independent writer", phase, a.codec, i)
				}
				filename := fmt.Sprintf("%s-p%d-%s", a.codec, phase, sh.Name)
				must(os.WriteFile(filepath.Join(out, filename), actual, 0600))
				receipts = append(receipts, proof5183{filename, phase, a.codec, int(sh.From), int(sh.To), sh.Rows, head.Gen, m.Commitment, m.Schema, sh.Whole, sh.PrefixSHA, int(sh.Prefix)})
			}
			must(rr.Close())
			t.Logf("phase=%d codec=%s native_reused=%d native_rewritten=%d source_rows=%d source_bytes=%d literal=%d named=%d copied=%d exact=true", phase, a.codec, res.Reused, res.Rewritten, res.ScannedRows, res.ScanBytes, res.LiteralBytes, res.NamedBytes, res.CopiedBytes)
			// Exact identical source/prior is a no-op.
			req.TreeGeneration = a.head.Gen
			req.PriorCommitment = hex.EncodeToString(a.head.commit[:])
			no, e := s.TypedParquetTree(req)
			must(e)
			if no.Root.commit != a.head.commit || no.Reused != nParts {
				t.Fatal("idempotent root")
			}
		}
		must(rd.Close())
	}
	b, e := json.Marshal(receipts)
	must(e)
	must(os.WriteFile(filepath.Join(out, "receipt.json"), b, 0600))
	// Explicit incomplete budget must not publish target generation or partial files.
	empty, e := s.FileTreeCreate()
	must(e)
	bad := TypedParquetTreeRequest{Source: head.ID, Generation: head.Gen, Tree: empty.Tree, TreeGeneration: empty.Gen, From: 0, To: universe, Width: width, Fields: fields, Compression: "none", ScanBytes: 1}
	if _, e = s.TypedParquetTree(bad); e == nil {
		t.Fatal("partial scan committed")
	}
	live, e := s.FileTreeRootAt(empty.Tree, 0)
	must(e)
	if live.commit != empty.commit {
		t.Fatal("failed scan changed target")
	}
	// Full verification of actual retained materials; this is focused owned store.
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	t.Logf("actual_native_files=%d", len(receipts))
}

func TestTypedParquetTreeCLIHelper5188(t *testing.T) {
	if os.Getenv("ZS_PARQUET_TREE_CLI5188") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 || i+1 >= len(os.Args) {
		os.Exit(3)
	}
	runTyped(os.Args[i+1:])
	os.Exit(0)
}
func TestTypedParquetTreeCLI5188(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	schema := &TypedSchema{Number: 1, Next: 4, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 2, Name: "source", Type: TypedType{Kind: TypedBinary}, Since: 1}, {ID: 3, Name: "label", Type: TypedType{Kind: TypedText}, Since: 1}}}
	root, e := s.TypedCreate(schema, "CLI actual typed Parquet")
	must(e)
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5183"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	var ops []TypedOp
	for i := 0; i < 128 && sc.Scan(); i++ {
		ops = append(ops, TypedOp{Op: "put", Key: []TypedValue{TypedUint(uint64(i))}, Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(bytes.Clone(sc.Bytes()))}, {ID: 3, TypedValue: TypedBytes("before")}}})
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if len(ops) != 128 {
		t.Fatal("actual source")
	}
	q, e := s.TypedCommit(root.ID, &TypedBatch{Expect: root.Gen, Ops: ops})
	must(e)
	root = q.Root
	tree, e := s.FileTreeCreate()
	must(e)
	must(s.Close())
	cli := func(expect bool, extra ...string) []byte {
		args := []string{"parquet-tree", root.ID, "-store", dir, "-gen", strconv.FormatUint(root.Gen, 10), "-tree", tree.Tree, "-tree-gen", strconv.FormatUint(tree.Gen, 10), "-from", "0", "-to", "128", "-width", "64", "-fields", "id,source", "-compression", "zstd"}
		args = append(args, extra...)
		c := exec.Command(os.Args[0], append([]string{"-test.run", "^TestTypedParquetTreeCLIHelper5188$", "--"}, args...)...)
		c.Env = append(os.Environ(), "ZS_PARQUET_TREE_CLI5188=1")
		b, e := c.CombinedOutput()
		if (e == nil) != expect {
			t.Fatal(args, e, string(b))
		}
		return b
	}
	var stats struct {
		ScanBytes         int64
		Reused, Rewritten int
	}
	decode := func(b []byte) {
		var v map[string]json.RawMessage
		must(json.Unmarshal(b, &v))
		must(json.Unmarshal(v["scan_bytes"], &stats.ScanBytes))
		must(json.Unmarshal(v["reused_shards"], &stats.Reused))
		must(json.Unmarshal(v["rewritten_shards"], &stats.Rewritten))
	}
	sha := hex.EncodeToString(root.commit[:])
	decode(cli(true, "-source-commitment", sha))
	if stats.Rewritten != 2 || stats.Reused != 0 {
		t.Fatal(stats)
	}
	s, e = OpenStore(dir)
	must(e)
	tree, e = s.FileTreeRootAt(tree.Tree, 0)
	must(e)
	old := tree
	q, e = s.TypedCommit(root.ID, &TypedBatch{Expect: root.Gen, Ops: []TypedOp{{Op: "update", Key: []TypedValue{TypedUint(11)}, Set: []TypedCell{{ID: 3, TypedValue: TypedBytes("after")}}}}})
	must(e)
	root = q.Root
	must(s.Close())
	prior := hex.EncodeToString(old.commit[:])
	sha = hex.EncodeToString(root.commit[:])
	cli(false, "-prior", prior, "-source-commitment", fmt.Sprintf("%064d", 1))
	decode(cli(true, "-prior", prior, "-source-commitment", sha))
	if stats.Rewritten != 0 || stats.Reused != 2 || stats.ScanBytes != 0 {
		t.Fatal(stats)
	}
	s, e = OpenStore(dir)
	must(e)
	tree, e = s.FileTreeRootAt(tree.Tree, 0)
	must(e)
	rr, e := s.FileTreeOpenReader(tree.Tree, tree.Gen)
	must(e)
	rd, e := s.TypedOpen(root.ID, root.Gen)
	must(e)
	for i := 0; i < 2; i++ {
		name := fmt.Sprintf("part-%05d.parquet", i)
		p, e := rr.Open(name)
		must(e)
		b, e := io.ReadAll(io.NewSectionReader(p, 0, p.Info.Size))
		must(e)
		var whole bytes.Buffer
		_, e = rd.WriteParquet(&whole, TypedScan{Fields: []string{"id", "source"}, From: []TypedValue{TypedUint(uint64(64 * i))}, To: []TypedValue{TypedUint(uint64(64 * (i + 1)))}}, 512, 16<<20, "zstd")
		must(e)
		if !bytes.Equal(b, whole.Bytes()) {
			t.Fatal("CLI output")
		}
	}
	must(rd.Close())
	must(rr.Close())
	must(s.Close())
	cli(false, "-prior", prior, "-source-commitment", sha)
	s, e = OpenStore(dir)
	must(e)
	live, e := s.FileTreeRootAt(tree.Tree, 0)
	must(e)
	if live.commit != tree.commit {
		t.Fatal("CLI failed edit moved root")
	}
	must(s.Close())
	t.Log("actual local CLI initial and reuse, wrong prior/source refusal, exact independent Parquet output")
}
