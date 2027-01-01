package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

type expectedOC5238 struct {
	Label, Mode string
	Generation  uint64
	Rows        []OCDBTRow
}

func expectedOC5238Rows(t *testing.T) []expectedOC5238 {
	t.Helper()
	p := filepath.Join(os.Getenv("ZS_ROOT5238"), "studies/5238/out/expected.jsonl.gz")
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	d := json.NewDecoder(bufio.NewReader(z))
	out := []expectedOC5238{}
	for {
		var x expectedOC5238
		e = d.Decode(&x)
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		out = append(out, x)
	}
	if len(out) != 28 {
		t.Fatal("actual external version count", len(out))
	}
	return out
}
func compareOC5238(t *testing.T, p *OCDBTPlanReceipt, x expectedOC5238) {
	t.Helper()
	if p.Generation != x.Generation || len(p.Rows) != len(x.Rows) || len(p.Versions) != 7 || !p.ValuesHashed {
		t.Fatal("actual snapshot", x.Label, x.Mode, x.Generation, p.Generation, len(p.Rows), len(x.Rows), len(p.Versions))
	}
	for i, v := range p.Rows {
		w := x.Rows[i]
		if !bytes.Equal(v.Key, w.Key) || v.Size != w.Size || v.SHA256 != w.SHA256 {
			t.Fatal("actual ordered key/value", x.Label, x.Mode, x.Generation, i, v, w)
		}
	}
	for i, v := range p.Versions {
		if v.Generation != uint64(i+1) {
			t.Fatal("version order")
		}
	}
}

type closureOC5239 struct {
	Label, Mode string
	Generation  uint64
	Files       []string
	Versions    []OCDBTVersion
}

func closureOC5239Read(t *testing.T) []closureOC5239 {
	t.Helper()
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5238"), "studies/5239/out/expected.jsonl.gz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	d := json.NewDecoder(z)
	a := []closureOC5239{}
	for {
		var x closureOC5239
		e = d.Decode(&x)
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		a = append(a, x)
	}
	if len(a) != 28 {
		t.Fatal("actual closure count", len(a))
	}
	return a
}
func compareClosureOC5238(t *testing.T, p *OCDBTPlanReceipt, closure []closureOC5239, label, mode string, g uint64) {
	t.Helper()
	for _, x := range closure {
		if x.Label == label && x.Mode == mode && x.Generation == g {
			if !slices.Equal(p.Files, x.Files) || !slices.Equal(p.Versions, x.Versions) {
				t.Fatal("official exact physical selected closure/version metadata", label, mode, g, p.Files, x.Files, p.Versions, x.Versions)
			}
			return
		}
	}
	t.Fatal("missing official closure oracle")
}

type expectedExtent5253 struct {
	Label, Mode string
	Generation  uint64
	Extents     []OCDBTSelectedExtent
}

func extentExpected5253(t *testing.T) []expectedExtent5253 {
	t.Helper()
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5204"), "studies/5252/out/expected.jsonl.gz"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	d := json.NewDecoder(z)
	a := []expectedExtent5253{}
	for {
		var x expectedExtent5253
		e = d.Decode(&x)
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		a = append(a, x)
	}
	if len(a) != 28 {
		t.Fatal("actual extent count", len(a))
	}
	return a
}
func compareExtent5253(t *testing.T, r *OCDBTPlanReceipt, x expectedExtent5253, hashed bool) {
	t.Helper()
	if r.Generation != x.Generation || len(r.Extents) != len(x.Extents) {
		t.Fatal("extent coverage", x.Label, x.Mode, x.Generation, len(r.Extents), len(x.Extents))
	}
	var atomic, union, end uint64
	last := ""
	all := true
	for i, v := range x.Extents {
		w := v
		if !hashed && w.Kind == "value" {
			w.SHA256 = ""
			all = false
		}
		if r.Extents[i] != w {
			t.Fatal("actual exact extent", x.Label, x.Mode, x.Generation, i, r.Extents[i], w)
		}
		atomic += v.Length
		if v.Path != last {
			last = v.Path
			end = 0
		}
		z := v.Offset + v.Length
		if z > end {
			union += z - max(end, v.Offset)
			end = z
		}
	}
	if r.ExtentsHashed != all || r.AtomicExtentBytes != atomic || r.ExtentBytes != union {
		t.Fatal("extent summary scope", r.ExtentsHashed, all, r.AtomicExtentBytes, atomic, r.ExtentBytes, union)
	}
}
func lookupExtent5253(t *testing.T, a []expectedExtent5253, label, mode string, g uint64) expectedExtent5253 {
	t.Helper()
	for _, x := range a {
		if x.Label == label && x.Mode == mode && x.Generation == g {
			return x
		}
	}
	t.Fatal("missing actual extent oracle")
	return expectedExtent5253{}
}
func TestOCDBTExtents5253(t *testing.T) {
	all := expectedOC5238Rows(t)
	extents := extentExpected5253(t)
	closure := closureOC5239Read(t)
	roots := map[string]string{"uncompressed": os.Getenv("ZS_UNCOMP5238"), "compressed": os.Getenv("ZS_COMP5238")}
	for _, label := range []string{"uncompressed", "compressed"} {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		root, e := s.FileTreeCreate()
		if e != nil {
			t.Fatal(e)
		}
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.SyncDir(roots[label], "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
			t.Fatal(e)
		}
		root, e = w.Commit()
		if e != nil {
			t.Fatal(e)
		}
		w.Close()
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		for _, x := range all {
			if x.Label != label {
				continue
			}
			o := OCDBTPlanOptions{Generation: x.Generation, HashValues: true}
			p, e := rd.OCDBTPlan(x.Mode, o)
			if e != nil {
				t.Fatal(x.Label, x.Mode, x.Generation, e)
			}
			compareOC5238(t, p, x)
			compareClosureOC5238(t, p, closure, x.Label, x.Mode, x.Generation)
			expected := lookupExtent5253(t, extents, x.Label, x.Mode, x.Generation)
			eo := OCDBTPlanOptions{Generation: x.Generation, HashValues: true, IncludeExtents: true, MaxExtents: len(expected.Extents)}
			ep, e := rd.OCDBTPlan(x.Mode, eo)
			if e != nil {
				t.Fatal("actual native extent", e)
			}
			compareExtent5253(t, ep, expected, true)
			eo.HashValues = false
			mp, e := rd.OCDBTPlan(x.Mode, eo)
			if e != nil {
				t.Fatal("actual native metadata extent", e)
			}
			compareExtent5253(t, mp, expected, false)
			if len(expected.Extents) > 1 {
				eo.MaxExtents--
				if _, e = rd.OCDBTPlan(x.Mode, eo); e == nil {
					t.Fatal("one-under native extent budget")
				}
			}

			if p.TreeGeneration != root.Gen || p.TreeCommitment != fmt.Sprintf("%x", root.commit) {
				t.Fatal("native root binding")
			}
			for _, f := range p.Files {
				st, e := rd.Stat(x.Mode + "/" + f)
				if e != nil || st.Type != 0 {
					t.Fatal("closure physical file", f, e)
				}
			}
			if x.Mode == "numbered" && x.Generation == 7 {
				latest, e := rd.OCDBTPlan(x.Mode, OCDBTPlanOptions{HashValues: true})
				if e != nil {
					t.Fatal(e)
				}
				compareOC5238(t, latest, x)
				meta, e := rd.OCDBTPlan(x.Mode, OCDBTPlanOptions{Generation: x.Generation})
				if e != nil || meta.ValueBytes != 0 || meta.ValuesHashed || len(meta.Rows) != len(p.Rows) {
					t.Fatal("metadata-only", e)
				}
				for i, v := range meta.Rows {
					if v.File != "" && v.SHA256 != "" || v.File == "" && v.SHA256 != p.Rows[i].SHA256 {
						t.Fatal("metadata digest scope")
					}
				}
				exact := OCDBTPlanOptions{Generation: x.Generation, HashValues: true, MaxMetadataBytes: p.MetadataBytes, MaxDecodedBytes: p.DecodedBytes, MaxValueBytes: p.ValueBytes, MaxNodes: p.Nodes, MaxRows: len(p.Rows)}
				q, e := rd.OCDBTPlan(x.Mode, exact)
				if e != nil {
					t.Fatal("exact budget", e)
				}
				compareOC5238(t, q, x)
				for _, which := range []string{"bytes", "decoded", "value", "nodes", "rows"} {
					m := exact
					switch which {
					case "bytes":
						m.MaxMetadataBytes--
					case "decoded":
						m.MaxDecodedBytes--
					case "value":
						m.MaxValueBytes--
					case "nodes":
						m.MaxNodes--
					case "rows":
						m.MaxRows--
					}
					if _, e = rd.OCDBTPlan(x.Mode, m); e == nil {
						t.Fatal("one-under budget", which)
					}
				}
			}
			t.Logf("actual %s %s version=%d rows=%d files=%d metadata=%d decoded=%d value=%d exact=true", label, x.Mode, x.Generation, len(p.Rows), len(p.Files), p.MetadataBytes, p.DecodedBytes, p.ValueBytes)
		}
		if _, e = rd.OCDBTPlan("single", OCDBTPlanOptions{Generation: 88}); e == nil {
			t.Fatal("missing version")
		}
		newer, e := s.FileTreeOpen(root.Tree, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if e = newer.Remove("single/manifest.ocdbt"); e != nil {
			t.Fatal(e)
		}
		head, e := newer.Commit()
		if e != nil {
			t.Fatal(e)
		}
		newer.Close()
		p, e := rd.OCDBTPlan("single", OCDBTPlanOptions{HashValues: true})
		if e != nil || p.Generation != 7 {
			t.Fatal("old root pin", e)
		}
		nr, e := s.FileTreeOpenReader(head.Tree, head.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = nr.OCDBTPlan("single", OCDBTPlanOptions{}); e == nil {
			t.Fatal("new missing manifest")
		}
		nr.Close()
		rd.Close()
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		if label == "compressed" {
			cmd := exec.Command(os.Args[0], "-test.run", "^TestOCDBTExtentCLIHelper5253$", "--", "ocdbt-plan", root.Tree, "single", "-store", dir, "-gen", fmt.Sprint(root.Gen), "-version", "7", "-hash-values", "-extents")
			cmd.Env = append(os.Environ(), "ZS_OC5238_CLI=1")
			b, e := cmd.CombinedOutput()
			if e != nil {
				t.Fatal("native CLI", e, string(b))
			}
			var got OCDBTPlanReceipt
			if e = json.Unmarshal(b, &got); e != nil {
				t.Fatal(e, string(b))
			}
			i := slices.IndexFunc(all, func(x expectedOC5238) bool { return x.Label == "compressed" && x.Mode == "single" && x.Generation == 7 })
			compareOC5238(t, &got, all[i])
			compareClosureOC5238(t, &got, closure, "compressed", "single", 7)
			compareExtent5253(t, &got, lookupExtent5253(t, extents, "compressed", "single", 7), true)
		}
	}
}
func TestOCDBTExtentCLIHelper5253(t *testing.T) {
	if os.Getenv("ZS_OC5238_CLI") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 {
		os.Exit(3)
	}
	runTree(os.Args[i+1:])
	os.Exit(0)
}
