package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

func ma631State(t *testing.T, dir string) [32]byte {
	t.Helper()
	s, e := OpenStore(dir)
	mustOK(t, e)
	format := s.formatSnapshot().StoreFormatVersion
	mustOK(t, s.Close())
	files, e := listPackInventory(dir, format)
	mustOK(t, e)
	h := sha256.New()
	lines := make([]string, 0, len(files))
	for _, p := range files {
		v, e := os.ReadFile(p.path)
		mustOK(t, e)
		lines = append(lines, fmt.Sprintf("%s/%s %x\n", p.t.String(), p.name, sha256.Sum256(v)))
	}
	sort.Strings(lines)
	for _, l := range lines {
		_, _ = h.Write([]byte(l))
	}
	return [32]byte(h.Sum(nil))
}

func TestMA631CreateOwnedSeeds(t *testing.T) {
	out, old := os.Getenv("MA631_CREATE"), os.Getenv("MA631_GOLD")
	if out == "" || old == "" {
		t.Skip("explicit fixture source and destination required")
	}
	noOp := filepath.Join(out, "compliant")
	mustOK(t, os.MkdirAll(noOp, 0755))
	mustOK(t, os.CopyFS(noOp, os.DirFS(old)))
	for sc := range numScopes {
		tierMustSet(t, noOp, sc.String(), "b", "", "hot")
	}
	r, e := tierRebalance(noOp, rebalanceOptions{Apply: true, TargetBytes: 256 << 10})
	mustOK(t, e)
	if !r.LiveSetOK || r.RootCounts["current"] != 4096 {
		t.Fatalf("wrong compliant workload: %v", r.RootCounts)
	}
	debt := filepath.Join(out, "orphan-debt")
	mustOK(t, os.MkdirAll(debt, 0755))
	mustOK(t, os.CopyFS(debt, os.DirFS(noOp)))
	s, e := OpenStore(debt)
	mustOK(t, e)
	for i := range 8192 {
		body := []byte(fmt.Sprintf("MA631 independent orphan %08x", i))
		sum, e := s.casWrite(body)
		mustOK(t, e)
		if i == 0 || i == 8191 {
			fi, e := os.Stat(s.chunkPath(sum))
			mustOK(t, e)
			if fi.Size() != int64(len(body)) {
				t.Fatal("orphan not physically present")
			}
		}
	}
	mustOK(t, s.Close())
	l := authMigratedLab(t)
	l.reclaim()
	l.exact("before typed Apply")
	l.verifyOK("before typed Apply")
	dir := filepath.Join(out, "authority")
	mustOK(t, os.MkdirAll(dir, 0755))
	l.offline(func() { mustOK(t, os.CopyFS(dir, os.DirFS(l.dir))) })
}

func TestMA631NativeThinApply(t *testing.T) {
	root := os.Getenv("MA631_SEED")
	if root == "" {
		t.Skip("exact seed directory required")
	}
	order := []string{"compliant", "orphan-debt", "authority"}
	if os.Getenv("MA627_REVERSE") == "1" {
		slices.Reverse(order)
	}
	for _, shape := range order {
		t.Run(shape, func(t *testing.T) {
			reps := 5
			if shape == "authority" {
				reps = 2
			}
			var sig, packSig [32]byte
			for i := range reps {
				dir := t.TempDir()
				mustOK(t, os.CopyFS(dir, os.DirFS(filepath.Join(root, shape))))
				before := ma631State(t, dir)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				cpu, wall := ma483CPU(t), time.Now()
				r, e := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: 256 << 10})
				used, elapsed := ma483CPU(t)-cpu, time.Since(wall)
				runtime.ReadMemStats(&b)
				mustOK(t, e)
				if !r.LiveSetOK || r.DryRun {
					t.Fatalf("Apply was not healthy: %v", r.Issues)
				}
				if shape != "authority" && (r.PacksWritten != 0 || r.PacksDeleted != 0 || r.LooseRemoved != 0 || r.RootCounts["current"] != 4096) {
					t.Fatalf("compliant store changed: %+v", r)
				}
				physical := ma631State(t, dir)
				if shape != "authority" && physical != before {
					t.Fatal("compliant pack bytes changed")
				}
				s, e := OpenStore(dir)
				mustOK(t, e)
				q, e := s.Verify(true)
				mustOK(t, e)
				if !q.OK() {
					t.Fatalf("post-apply deep liveness: %v", q.Issues)
				}
				mustOK(t, s.Close())
				enc, e := json.Marshal(r)
				mustOK(t, e)
				j := sha256.Sum256(enc)
				if i == 0 {
					sig, packSig = j, physical
				} else if sig != j || packSig != physical {
					t.Fatal("output drift within same seed")
				}
				t.Logf("MA631 shape=%s sample=%d cpuNS=%d wallNS=%d allocB=%d report=%x fileSet=%x", shape, i, used.Nanoseconds(), elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, j, physical)
				mustOK(t, os.RemoveAll(dir))
			}
		})
	}
}

func TestMA631FailedApplyRefusal(t *testing.T) {
	useLooseLayout(t, "remove one owned loose record to verify strict refusal")
	dir := t.TempDir()
	s, e := OpenStore(dir)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	data := []byte("MA631 never pack unreconciled object")
	mustPutObject(t, s, "b", "unsafe", data, "application/octet-stream", nil)
	path := s.chunkPath(sha256.Sum256(data))
	mustOK(t, s.Close())
	mustOK(t, os.Remove(path))
	before := tierTreeHash(t, dir)
	r, e := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: 256 << 10})
	if !errors.Is(e, errGCUnsafe) || r.LiveSetOK || len(r.Issues) == 0 {
		t.Fatalf("lost fail-closed report: %+v err=%v", r, e)
	}
	after := tierTreeHash(t, dir)
	if before != after {
		t.Fatal("failed Apply mutated store")
	}
	body, e := json.Marshal(r)
	mustOK(t, e)
	stable := strings.ReplaceAll(string(body), dir, "<owned-store>")
	t.Logf("MA631 refusal=%x", sha256.Sum256([]byte(stable)))
}
