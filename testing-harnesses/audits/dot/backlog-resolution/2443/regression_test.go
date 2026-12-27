package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBacklogActualIncrementalActionStages2443(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go"
	exe, e := os.ReadFile(filepath.Join(root, "bin", "go"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(exe)) != "1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8" {
		t.Fatal("pinned toolchain")
	}
	var names []string
	must(filepath.WalkDir(filepath.Join(root, "src"), func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			if d.Name() == "testdata" || d.Name() == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			names = append(names, p)
		}
		return nil
	}))
	slices.Sort(names)
	// Actual complete compilable Go files, selected deterministically across
	// the installed source tree, not synthetic snippets.
	inputs := map[string][]byte{}
	for i := 0; i < len(names) && len(inputs) < 64; i += max(1, len(names)/128) {
		b, e := os.ReadFile(names[i])
		must(e)
		if len(b) > 128<<10 || len(b) < 256 {
			continue
		}
		if _, e = parser.ParseFile(token.NewFileSet(), names[i], b, 0); e != nil {
			continue
		}
		rel, e := filepath.Rel(root, names[i])
		must(e)
		inputs[rel] = b
	}
	if len(inputs) != 64 {
		t.Fatal("source inventory", len(inputs))
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer func() { s.Close() }()
	tree, e := s.FileTreeCreate()
	must(e)
	testSource := sha256.Sum256([]byte("declared-content-only-pure-go-format-gzip-ordered-index:v1:" + runtime.Version() + fmt.Sprintf(":%x", sha256.Sum256(exe))))
	key := func(stage, params string, inputs ...[]byte) [32]byte {
		h := sha256.New()
		h.Write(testSource[:])
		write := func(b []byte) { h.Write(binary.AppendUvarint(nil, uint64(len(b)))); h.Write(b) }
		write([]byte(stage))
		write([]byte(params))
		for _, b := range inputs {
			sum := sha256.Sum256(b)
			write(sum[:])
		}
		var out [32]byte
		copy(out[:], h.Sum(nil))
		return out
	}
	pb := func(n int, b []byte) []byte {
		return append(binary.AppendUvarint(binary.AppendUvarint(nil, uint64(n<<3|2)), uint64(len(b))), b...)
	}
	result := func(b []byte) []byte {
		sum := sha256.Sum256(b)
		d := append(pb(1, []byte(fmt.Sprintf("%x", sum))), binary.AppendUvarint(binary.AppendUvarint(nil, 2<<3), uint64(len(b)))...)
		return pb(2, append(pb(1, []byte("output")), pb(2, d)...))
	}
	canon := func(b []byte) []byte {
		fs := token.NewFileSet()
		x, e := parser.ParseFile(fs, "source.go", b, 0)
		must(e)
		var out bytes.Buffer
		must(format.Node(&out, fs, x))
		return out.Bytes()
	}
	compress := func(b []byte, level int) []byte {
		var out bytes.Buffer
		w, e := gzip.NewWriterLevel(&out, level)
		must(e)
		_, e = w.Write(b)
		must(e)
		must(w.Close())
		return out.Bytes()
	}
	type job struct {
		hash [32]byte
		run  func() []byte
	}
	type stats struct {
		hits, misses         int
		proofBytes, newBytes int64
		elapsed              time.Duration
	}
	stage := func(jobs []job) ([][]byte, stats) {
		start := time.Now()
		var stat stats
		rd, e := s.FileTreeOpenReader(tree.Tree, 0)
		must(e)
		keys := make([][32]byte, len(jobs))
		for i, j := range jobs {
			keys[i] = j.hash
		}
		lookup, e := s.actLookup(rd, keys, nil)
		must(e)
		if len(lookup.actions) != len(jobs) {
			t.Fatal("native lookup count")
		}
		var commit actSet
		seen := map[[32]byte]bool{}
		seenAction := map[[32]byte]bool{}
		out := make([][]byte, len(jobs))
		for i, a := range lookup.actions {
			if a.key != keys[i] {
				t.Fatal("native key order")
			}
			if a.how == actHit {
				parsed, e := parseActionResult(a.result)
				must(e)
				if parsed.exit != 0 || len(parsed.files) != 1 || len(parsed.dirs) != 0 {
					t.Fatal("action result shape")
				}
				d := parsed.files[0]
				f, e := rd.Open(actPath(actCASDir, d.sum))
				must(e)
				b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
				must(e)
				if int64(len(b)) != d.size || sha256.Sum256(b) != d.sum {
					t.Fatal("exact native output")
				}
				out[i] = b
				stat.hits++
				stat.proofBytes += int64(len(b))
				continue
			}
			b := jobs[i].run()
			out[i] = b
			stat.misses++
			sum := sha256.Sum256(b)
			if !seen[sum] {
				seen[sum] = true
				commit.blobs.files = append(commit.blobs.files, ociFile{path: actPath(actCASDir, sum), how: ociInline, sum: sum, size: int64(len(b)), data: b})
				stat.newBytes += int64(len(b))
			}
			if !seenAction[a.key] {
				seenAction[a.key] = true
				commit.actions = append(commit.actions, actEntry{key: a.key, result: result(b)})
			}
		}
		must(rd.Close())
		if len(commit.actions) > 0 {
			r, e := s.actCommit(tree.Tree, &commit, 0, 0, 0)
			must(e)
			if r.Status != "committed" || r.Incomplete != 0 {
				t.Fatal("actual action publication", r)
			}
		}
		stat.elapsed = time.Since(start)
		return out, stat
	}
	run := func(label string, level int, expectedMisses [3]int) {
		keys := make([]string, 0, len(inputs))
		for k := range inputs {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		var jobs []job
		for _, name := range keys {
			b := inputs[name]
			jobs = append(jobs, job{key("canonical", "ast-no-comments", b), func() []byte { return canon(b) }})
		}
		canonical, a := stage(jobs)
		jobs = nil
		for _, b := range canonical {
			jobs = append(jobs, job{key("compress", fmt.Sprint(level), b), func() []byte { return compress(b, level) }})
		}
		packed, b := stage(jobs)
		// Aggregator input includes exact sorted paths as well as exact output
		// bytes; membership/rename changes may not reuse the aggregate.
		aggInputs := [][]byte{}
		var aggregate bytes.Buffer
		for i, name := range keys {
			aggInputs = append(aggInputs, []byte(name), packed[i])
			fmt.Fprintf(&aggregate, "%q\t%x\t%d\n", name, sha256.Sum256(packed[i]), len(packed[i]))
		}
		v, c := stage([]job{{key("index", "ordered-paths", aggInputs...), func() []byte { return aggregate.Bytes() }}})
		// Independent clean recomputation of all stages on the same actual inputs.
		var clean bytes.Buffer
		start := time.Now()
		for i, name := range keys {
			norm := canon(inputs[name])
			blob := compress(norm, level)
			if !bytes.Equal(norm, canonical[i]) || !bytes.Equal(blob, packed[i]) {
				t.Fatal("actual independent recomputation", label, name)
			}
			fmt.Fprintf(&clean, "%q\t%x\t%d\n", name, sha256.Sum256(blob), len(blob))
		}
		cleanTime := time.Since(start)
		if !bytes.Equal(clean.Bytes(), v[0]) {
			t.Fatal("aggregate exact", label)
		}
		if [3]int{a.misses, b.misses, c.misses} != expectedMisses {
			t.Fatalf("%s misses actual=%v expected=%v", label, [3]int{a.misses, b.misses, c.misses}, expectedMisses)
		}
		rd, e := s.FileTreeOpenReader(tree.Tree, 0)
		must(e)
		verify, e := s.actVerify(rd)
		must(e)
		must(rd.Close())
		if !verify.OK {
			t.Fatal("native closure", verify)
		}
		t.Logf("%s files=%d misses=%v hits=%v clean_cpu_wall=%s native_wall=%s proof_bytes=%d staged_bytes=%d native_actions=%d native_distinct_blobs=%d native_blob_bytes=%d", label, len(keys), expectedMisses, [3]int{a.hits, b.hits, c.hits}, cleanTime, a.elapsed+b.elapsed+c.elapsed, a.proofBytes+b.proofBytes+c.proofBytes, a.newBytes+b.newBytes+c.newBytes, verify.Actions, verify.Blobs, verify.BlobBytes)
	}
	run("initial", gzip.BestSpeed, [3]int{64, 64, 1})
	run("unchanged", gzip.BestSpeed, [3]int{0, 0, 0})
	names = names[:0]
	for k := range inputs {
		names = append(names, k)
	}
	slices.Sort(names)
	p := names[0]
	inputs[p] = append(slices.Clone(inputs[p]), []byte("\n// harmless appended comment\n")...)
	run("comment-only", gzip.BestSpeed, [3]int{1, 0, 0})
	inputs[p] = append(slices.Clone(inputs[p]), []byte("\nconst DotStudy2443UniqueConstant = 18\n")...)
	run("meaningful-edit", gzip.BestSpeed, [3]int{1, 1, 1})
	// Rename changes the aggregate's path membership, not the declared pure
	// content stages. Keep the input bytes of another selected file unchanged.
	p = names[1]
	inputs[p+".renamed"] = inputs[p]
	delete(inputs, p)
	run("rename", gzip.BestSpeed, [3]int{0, 0, 1})
	run("changed-compressor", gzip.BestCompression, [3]int{0, 64, 1})
	s.sealSegments()
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	run("reopened", gzip.BestCompression, [3]int{0, 0, 0})
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
