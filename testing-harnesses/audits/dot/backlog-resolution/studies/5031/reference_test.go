package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type tarSource5031 struct {
	Project, Version, File, SHA256 string
	Size                           int64
}

func tarBytes5031(p string) (int64, error) {
	var n int64
	err := filepath.WalkDir(p, func(s string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		if x, ok := i.Sys().(*syscall.Stat_t); ok {
			n += x.Blocks * 512
		}
		return nil
	})
	return n, err
}

func TestDeriveTarFamily5031(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_TAR5030")
	f, e := os.Open(os.Getenv("ZS_TAR5030_ORACLE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	groups := map[string][]tarSource5031{}
	for sc.Scan() {
		var x tarSource5031
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		groups[x.Project] = append(groups[x.Project], x)
	}
	if sc.Err() != nil || len(groups) != 3 {
		t.Fatal(sc.Err(), len(groups))
	}
	defer func() { deriveTarReuse4977 = false; deriveTarScratch5021 = false }()
	for _, project := range []string{"botocore", "numpy", "Pillow"} {
		t.Run(project, func(t *testing.T) {
			src := groups[project]
			if len(src) != 3 {
				t.Fatal(len(src))
			}
			type arm struct {
				name, dir, series string
				candidate         bool
				s                 *Store
			}
			arms := []arm{{name: "stock"}, {name: "scratch-reuse", candidate: true}}
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			for i := range arms {
				a := &arms[i]
				a.dir = t.TempDir()
				a.s, e = OpenStore(a.dir)
				must(e)
				must(a.s.CreateBucket("lab"))
				defer func() {
					if a.s != nil {
						a.s.Close()
					}
				}()
			}
			recipe := &DeriveRecipe{Version: 1, Inputs: []DeriveInput{{Name: "rel", Bucket: "lab", Prefix: "in"}}, Steps: []DeriveStep{{Input: "rel", Op: "unpack", To: "out", Strip: 1}}}
			for gen, x := range src {
				b, e := os.ReadFile(filepath.Join(root, x.File))
				must(e)
				sum := sha256.Sum256(b)
				if int64(len(b)) != x.Size || hex.EncodeToString(sum[:]) != x.SHA256 {
					t.Fatal("source pin", x.File)
				}
				var counts [2][3]int64
				for k := range arms {
					i := (k + gen) % 2
					a := &arms[i]
					deriveTarReuse4977 = a.candidate
					deriveTarScratch5021 = a.candidate
					_, e = a.s.PutObject("lab", "in/package.tar.gz", b, "", nil)
					must(e)
					beforeDisk, e := tarBytes5031(a.dir)
					must(e)
					runtime.GC()
					var m0, m1 runtime.MemStats
					runtime.ReadMemStats(&m0)
					start := time.Now()
					result, e := a.s.Derive(ctx, &DeriveRequest{Version: 1, Series: a.series, New: a.series == "", Recipe: recipe, Operation: newUUIDv7()})
					must(e)
					elapsed := time.Since(start)
					runtime.ReadMemStats(&m1)
					a.series = result.Series
					verify, e := a.s.DeriveVerify(a.series, result.Generation)
					must(e)
					if !verify.OK {
						t.Fatalf("%+v", verify)
					}
					counts[i] = [3]int64{result.Output.Files, result.Output.Dirs, result.Output.Bytes}
					if !a.candidate && result.Work.MembersReused != 0 {
						t.Fatal("unexpected stock reuse")
					}
					afterDisk, e := tarBytes5031(a.dir)
					must(e)
					must(a.s.Close())
					a.s = nil
					a.s, e = OpenStore(a.dir)
					must(e)
					again, e := a.s.DeriveVerify(a.series, result.Generation)
					must(e)
					if !again.OK {
						t.Fatal("reopen verification", again)
					}
					t.Logf("project=%s release=%s arm=%s output=%v member_reused=%d named=%d decoded=%d written=%d total_alloc=%d wall_ms=%d disk_before=%d disk_after=%d verified_reopened=true", project, x.Version, a.name, counts[i], result.Work.MembersReused, result.Work.Named, result.Work.Decoded, result.Work.Written, m1.TotalAlloc-m0.TotalAlloc, elapsed.Milliseconds(), beforeDisk, afterDisk)
				}
				if counts[0] != counts[1] {
					t.Fatal(counts)
				}
			}
		})
	}
}
