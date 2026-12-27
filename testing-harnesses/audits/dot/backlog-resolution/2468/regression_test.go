package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func binaryDigest2468(t *testing.T, path string) [32]byte {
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
	var d [32]byte
	copy(d[:], h.Sum(nil))
	return d
}
func TestBacklogRealBinaryCacheTransition2468(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	bin := map[int]string{}
	sha := map[int][32]byte{}
	paths := map[int]string{231: "83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d", 235: "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69"}
	for _, v := range []int{231, 235} {
		src := fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v)
		if fmt.Sprintf("%x", binaryDigest2468(t, src)) != paths[v] {
			t.Fatal("exact owner source", v)
		}
		out := filepath.Join(t.TempDir(), "zeros3")
		cmd := exec.Command("go", "build", "-p=2", "-trimpath", "-buildvcs=false", "-o", out, src)
		b, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal("actual production build", v, e, string(b))
		}
		bin[v] = out
		sha[v] = binaryDigest2468(t, out)
		fi, e := os.Stat(out)
		must(e)
		t.Logf("actual standalone DF%d binary_sha=%x size=%d", v, sha[v], fi.Size())
	}
	if sha[231] == sha[235] {
		t.Fatal("actual distinct executables required")
	}
	versions := []int{191, 195, 199, 203, 207, 211, 215, 219}
	markers := []string{"func (s *Store) rgBuild(", "func (g *rgGraph) generate(", "func (s *Store) AuthorityOptimize(", "func (s *Store) FileTreeCreate(", "func (s *Store) AuthorityRevertAll(", "func (s *Store) Transact("}
	var source [][]byte
	for _, v := range versions {
		b, e := os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v))
		must(e)
		source = append(source, b)
	}
	for _, budget := range []int{1, 4} {
		for _, mode := range []string{"producer", "exe"} {
			t.Run(fmt.Sprintf("%d_%s", budget, mode), func(t *testing.T) {
				root := t.TempDir()
				s, e := OpenStore(root)
				must(e)
				must(s.CreateBucket("source"))
				must(s.KeepVersions("source"))
				var mans []manifestV1
				var bodies [][]byte
				for _, raw := range source {
					for j, k := range markers {
						at := bytes.Index(raw, []byte(k))
						if at < 0 {
							t.Fatal("actual source marker", k)
						}
						p := raw[at : at+131072]
						en, e := s.PutObject("source", fmt.Sprintf("history/%d", j), p, "application/octet-stream", nil)
						must(e)
						m, e := s.readVerifiedManifest(en.manifestUUID, en.manifestSHA256)
						must(e)
						mans = append(mans, m)
						bodies = append(bodies, p)
					}
				}
				s.sealSegments()
				must(s.Close())
				gold := map[int][]byte{}
				for step, v := range []int{231, 231, 235, 235, 231, 231} {
					cmd := exec.Command(bin[v], "authority", "optimize", "-store", root, "-bucket", "source", "-prefix", "history/", "-profile", "mixed", "-algorithm", "global", "-workers", "2", "-no-rep")
					cmd.Env = append(os.Environ(), fmt.Sprintf("ZEROS3_PLAN_CACHE=%d", budget), "ZEROS3_PLAN_CACHE_IDENTITY="+mode)
					begin := time.Now()
					var stderr bytes.Buffer
					cmd.Stderr = &stderr
					out, e := cmd.Output()
					if e != nil {
						t.Fatal("actual version CLI", v, step, e, stderr.String(), string(out))
					}
					var r OptimizeReport
					must(json.Unmarshal(out, &r))
					if r.Reuse == nil || r.Failed != 0 || r.Applied != 0 || r.Nodes < 20 {
						t.Fatal("actual dry plan", v, r.Failed, r.Applied, r.Nodes)
					}
					fingerprint, e := json.Marshal(struct {
						Options          int
						Current, Planned OptimizeState
						Changes          []OptimizeChange
					}{r.Options, r.Current, r.Planned, r.Changes})
					must(e)
					if gold[v] == nil {
						gold[v] = fingerprint
					} else if !bytes.Equal(gold[v], fingerprint) {
						t.Fatal("same-version semantic plan changed", v, step)
					}
					t.Logf("budgetMiB=%d identity=%s step=%d actualDF=%d nodes=%d options=%d planned=%d feature=%d/%d shortlist=%d/%d estimate=%d/%d option=%d/%d read=%d/%d writes=%d skipped=%d evicted=%d charged=%d entries=%d fileCount=%d candidateSec=%g wall=%s", budget, mode, step, v, r.Nodes, r.Options, r.Planned.Bytes, r.Reuse.FeatureHits, r.Reuse.FeatureMisses, r.Reuse.ShortlistHits, r.Reuse.ShortlistMisses, r.Reuse.EstimateHits, r.Reuse.EstimateMisses, r.Reuse.OptionHits, r.Reuse.OptionMisses, r.Reuse.ReadHits, r.Reuse.ReadMisses, r.Reuse.Written, r.Reuse.Skipped, r.Reuse.Evicted, r.Reuse.Bytes, r.Reuse.Entries, r.Reuse.Files, r.CandidateSeconds, time.Since(begin))
				}
				s, e = OpenStore(root)
				must(e)
				defer s.Close()
				for i, m := range mans {
					p, e := s.manifestBytes(m)
					must(e)
					if !bytes.Equal(p, bodies[i]) {
						t.Fatal("actual history bytes")
					}
				}
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
			})
		}
	}
}
