package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeZstdParseReach2288(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	elf, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go")
	must(e)
	var cases [][]byte
	var names []string
	add := func(name string, p []byte) { names = append(names, name); cases = append(cases, p) }
	for _, f := range []string{"/tmp/zs-resume/studies/1682/fixtures/multiframe.zst", "/tmp/zs-resume/studies/1664/fixtures/base.zst", "/tmp/zs-resume/studies/1664/fixtures/changed.zst", "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.zst"} {
		p, e := os.ReadFile(f)
		must(e)
		add(filepath.Base(f), p)
	}
	for _, x := range []struct {
		name string
		p    []byte
	}{{"source", raw[:6<<20]}, {"ELF", elf[:4<<20]}, {"short", raw[:96<<10]}} {
		for _, lev := range []string{"-1", "-5"} {
			cmd := exec.Command("zstd", "-q", "-c", lev)
			cmd.Stdin = bytes.NewReader(x.p)
			p, e := cmd.Output()
			must(e)
			add(x.name+lev, p)
		}
	}
	for i, blob := range cases {
		t.Run(names[i], func(t *testing.T) {
			for _, explicit := range []bool{false, true} {
				var plain, units bytes.Buffer
				base, e := repZSParse(bytes.NewReader(blob), &plain, &units, repZSOptions{repZSLimits: repZstdLimits(), NoSeqModel: explicit})
				must(e)
				want, e := zsBlockReach(base.Skeleton, bytes.NewReader(units.Bytes()), bytes.NewReader(plain.Bytes()))
				must(e)
				var gotPlain, gotUnits bytes.Buffer
				got, e := repZSParse(bytes.NewReader(blob), &gotPlain, &gotUnits, repZSOptions{repZSLimits: repZstdLimits(), NoSeqModel: explicit, RecordReach: true})
				must(e)
				if !bytes.Equal(got.Raw, base.Raw) || !slices.Equal(got.UnitSizes, base.UnitSizes) || !bytes.Equal(gotPlain.Bytes(), plain.Bytes()) || !bytes.Equal(gotUnits.Bytes(), units.Bytes()) || !slices.Equal(want, got.Reach) {
					t.Fatalf("exact parser observation mismatch explicit=%v blocks=%d/%d raw=%t", explicit, len(want), len(got.Reach), bytes.Equal(got.Raw, base.Raw))
				}
				var rebuilt bytes.Buffer
				_, e = repZSReplay(&rebuilt, got.Raw, bytes.NewReader(gotUnits.Bytes()), bytes.NewReader(gotPlain.Bytes()), repZstdLimits())
				must(e)
				if !bytes.Equal(rebuilt.Bytes(), blob) {
					t.Fatal("exact original compressed bytes")
				}
				for rep := 0; rep < 2; rep++ {
					for j := 0; j < 2; j++ {
						arm := (rep + j) % 2
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						st := time.Now()
						var p, u bytes.Buffer
						q, e := repZSParse(bytes.NewReader(blob), &p, &u, repZSOptions{repZSLimits: repZstdLimits(), NoSeqModel: explicit, RecordReach: arm == 1})
						must(e)
						var r []uint64
						if arm == 0 {
							r, e = zsBlockReach(q.Skeleton, bytes.NewReader(u.Bytes()), bytes.NewReader(p.Bytes()))
							must(e)
						} else {
							r = q.Reach
						}
						elapsed := time.Since(st)
						runtime.ReadMemStats(&after)
						if !slices.Equal(r, want) {
							t.Fatal("iteration exact")
						}
						t.Logf("explicit=%t arm=%d rep=%d raw=%d plain=%d compressed_blocks=%d alloc=%d wall=%s", explicit, arm, rep, len(blob), p.Len(), len(r), after.TotalAlloc-before.TotalAlloc, elapsed)
					}
				}
			}
		})
	}
	// Actual native seek-enabled published root via normal construction and full
	// proof on a genuine existing source compressed frame, exact selected reads.
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("reach2288"))
	body := cases[1]
	_, e = s.PutObject("reach2288", "archive", body, "application/zstd", nil)
	must(e)
	obj, actual, e := s.GetObject("reach2288", "archive")
	must(e)
	if !bytes.Equal(actual, body) {
		t.Fatal("native ordinary")
	}
	man, e := s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
	must(e)
	root, floor, e := s.repConstructAt(man, nil, nil, 0, true)
	must(e)
	must(s.publishRepRootAt(root, floor))
	src := s.newRepSource(root.Descs, nil)
	env := &repEnv{Src: src, Limits: repProdLimits}
	rep, e := env.loadRep(root.Rep)
	must(e)
	if rep.Kind != repKindZstd {
		t.Fatal("actual zstd")
	}
	_, seek, reach, e := zstdRecipeReach(rep)
	must(e)
	if reach == nil || len(reach) != len(seek) {
		t.Fatal("actual admitted reach")
	}
	n, h, e := env.reconstruct(root.Rep, io.Discard)
	must(e)
	src.close()
	if n != int64(len(body)) || h != sha256.Sum256(body) {
		t.Fatal("native full proof")
	}
	for i := 0; i < 48; i++ {
		at := int64(i * 7919 % len(body))
		end := min(at+4096, int64(len(body)))
		rd, e := s.repOpenRootReader(root, byteRange{start: at, end: end - 1})
		must(e)
		var b bytes.Buffer
		for {
			p, e := rd.next()
			if len(p) > 0 {
				b.Write(p)
			}
			if e == io.EOF {
				break
			}
			must(e)
		}
		rd.close()
		if !bytes.Equal(b.Bytes(), body[at:end]) {
			t.Fatal("actual native range", i, at, end)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual signed-store native seek root reach blocks=%d, 48 exact native ranges", len(reach))
}
