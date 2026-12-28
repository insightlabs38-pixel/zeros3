package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func binaryDigest2804(t *testing.T, path string) [32]byte {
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

// Read-only census does not use cache get/touch and cannot alter eviction order.
func census2804(root string) (legacy, fixed int, err error) {
	dir := filepath.Join(root, rgPlanCacheDir)
	entries := map[string][]byte{}
	segments, e := filepath.Glob(filepath.Join(dir, "B*"))
	if e != nil {
		return 0, 0, e
	}
	for _, path := range segments {
		b, e := os.ReadFile(path)
		if e != nil {
			return 0, 0, e
		}
		n := len(b) - 4
		if n < 4 || string(b[:4]) != rgPlanSmallMagic || crc32.Checksum(b[:n], castagnoliTable) != binary.LittleEndian.Uint32(b[n:]) {
			return 0, 0, fmt.Errorf("native B segment proof")
		}
		for r := b[4:n]; len(r) > 0; {
			if len(r) < 37 {
				return 0, 0, fmt.Errorf("native B row header")
			}
			key := rgPlanName(r[0], [32]byte(r[1:33]))
			kind := r[0]
			ln := binary.LittleEndian.Uint32(r[33:37])
			r = r[37:]
			if ln == rgPlanGone {
				delete(entries, key)
				continue
			}
			if uint64(ln) > uint64(len(r)) {
				return 0, 0, fmt.Errorf("native B row length")
			}
			if kind == 'F' {
				entries[key] = r[:ln:ln]
			}
			r = r[ln:]
		}
	}

	ds, e := os.ReadDir(dir)
	if e != nil {
		return 0, 0, e
	}
	for _, d := range ds {
		if k := d.Name(); len(k) == 65 && k[0] == 'F' {
			if _, ok := entries[k]; ok {
				continue
			}
			id, e := decodeHexSHA256(k[1:])
			if e != nil {
				return 0, 0, e
			}
			b, e := os.ReadFile(filepath.Join(dir, k))
			if e != nil {
				return 0, 0, e
			}
			raw, ok := rgPlanCacheOpen(b, 'F', id)
			if !ok {
				return 0, 0, fmt.Errorf("native loose F framing")
			}
			entries[k] = raw
		}
	}
	for _, p := range entries {
		z := flate.NewReader(bytes.NewReader(p))
		raw, e := io.ReadAll(io.LimitReader(z, rgPlanCacheEntry+1))
		ce := z.Close()
		if e != nil || ce != nil || len(raw) > rgPlanCacheEntry {
			return 0, 0, fmt.Errorf("native F compressed content")
		}
		if bytes.HasPrefix(raw, []byte{0xff, 0xff, 0xff, 0xff, 0x0f}) {
			if _, ok := decodeRGFeatFixed2800(raw[5:]); !ok {
				return 0, 0, fmt.Errorf("new F contents")
			}
			fixed++
		} else {
			if _, ok := decodeRGFeatEntry(raw); !ok {
				return 0, 0, fmt.Errorf("legacy F contents")
			}
			legacy++
		}
	}
	return legacy, fixed, nil
}

func TestBacklogFeatureBinaryTransition2804(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	bin := map[int]string{}
	sha := map[int][32]byte{}
	want, e := os.ReadFile("/tmp/zs-resume/studies/2804/expected-engine.sha256")
	must(e)
	paths := map[int]string{235: "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69", 2803: string(bytes.TrimSpace(want))}
	for _, v := range []int{235, 2803} {
		src := fmt.Sprintf("/tmp/zs-base%d/zeros3.go", v)
		if v == 2803 {
			src = "/tmp/zs-base2803final/zeros3.go"
		}
		if fmt.Sprintf("%x", binaryDigest2804(t, src)) != paths[v] {
			t.Fatal("exact owner source", v)
		}
		out := filepath.Join(t.TempDir(), "zeros3")
		cmd := exec.Command("go", "build", "-p=2", "-trimpath", "-buildvcs=false", "-o", out, src)
		b, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal("actual production build", v, e, string(b))
		}
		bin[v] = out
		sha[v] = binaryDigest2804(t, out)
		fi, e := os.Stat(out)
		must(e)
		t.Logf("actual standalone DF%d binary_sha=%x size=%d", v, sha[v], fi.Size())
	}
	if sha[235] == sha[2803] {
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
		for _, mode := range []string{"producer"} {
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
				var gold []byte
				for step, v := range []int{235, 235, 2803, 2803, 235, 235, 2803, 2803} {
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
					if gold == nil {
						gold = fingerprint
					} else if !bytes.Equal(gold, fingerprint) {
						t.Fatal("cross-version semantic plan changed", v, step)
					}
					if r.Reuse.Corrupt != 0 {
						t.Fatal("derived cache corruption count", r.Reuse.Corrupt)
					}
					if (step == 1 || step == 3 || step == 5 || step == 7) && r.Reuse.FeatureHits == 0 {
						t.Fatal("warm same-version feature hit missing")
					}
					l, f, e := census2804(root)
					must(e)
					t.Logf("native framing cache census step=%d legacy=%d fixed=%d", step, l, f)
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
