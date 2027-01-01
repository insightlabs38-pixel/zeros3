//go:build df241lab

package main

// DF241 lab (not part of any suite; syncs read every file, since sdists give all files one time): a store built from real release archives with their upload times, for the operator workflow that
// testing-harnesses/deep-frontier/DF241/code/lab.sh drives through the binary. DF241_PHASE picks the part:
//   build        DF241_DATA (code/fetch.py's directory), DF241_LAB (the store's directory, new); writes DF241_LAB.ids.json
//   closure      DF241_LAB, DF241_PLAN (a plan by the binary): the unique bytes that ending the plan's generations releases, told by the
//                closures of all generations on disk, not by the usage scan; prints JSON
//   scale        DF241_LAB (new), DF241_RULES (1: with transition rules): a bucket of many small objects and retained versions,
//                for timing scans of the pin against the candidate
//   roots        DF241_LAB (new), DF241_N: N trees of three generations, a tenth of them forks, for the cost of plans in roots
//   rootsrun     DF241_LAB (a roots store with rules): plan and run five days on, in process (the binary's run has no -at); JSON
//   transitions  DF241_DATA: a bucket of the same sdists with transition rules, the plan's classes and the tiers after a rebalance on
//                the day after; prints JSON

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type df241Release struct {
	Family   string    `json:"family"`
	Version  string    `json:"version"`
	File     string    `json:"file"`
	Uploaded time.Time `json:"uploaded"`
}

func df241Releases(t *testing.T, data string) (pip, st []df241Release) {
	t.Helper()
	var all []df241Release
	mustOK(t, json.Unmarshal(must2(os.ReadFile(filepath.Join(data, "releases.json"))), &all))
	for _, r := range all {
		if r.Family == "pip" {
			pip = append(pip, r)
		} else {
			st = append(st, r)
		}
	}
	return pip, st
}

// df241Unpack writes the archive's members below dir and returns the directory of its one top entry and the uncompressed tar.
func df241Unpack(t *testing.T, gz, dir string) (string, []byte) {
	t.Helper()
	zr := must2(gzip.NewReader(bytes.NewReader(must2(os.ReadFile(gz)))))
	raw := must2(io.ReadAll(zr))
	tr := tar.NewReader(bytes.NewReader(raw))
	top := ""
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		mustOK(t, err)
		name := filepath.Clean(h.Name)
		if strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			t.Fatalf("member %q", h.Name)
		}
		if top == "" {
			top = strings.SplitN(name, "/", 2)[0]
		}
		p := filepath.Join(dir, name)
		switch h.Typeflag {
		case tar.TypeDir:
			mustOK(t, os.MkdirAll(p, 0o755))
		case tar.TypeReg:
			mustOK(t, os.MkdirAll(filepath.Dir(p), 0o755))
			mustOK(t, os.WriteFile(p, must2(io.ReadAll(tr)), 0o644))
			mustOK(t, os.Chtimes(p, h.ModTime, h.ModTime))
		}
	}
	return filepath.Join(dir, top), raw
}

type df241LabIDs struct {
	P, S, B, V string
	Series     string
	Captured   uint64
	ForkGen    uint64
	// Release of every generation, by root and generation, as code/verify.py compares them.
	Gens map[string]map[uint64]string
	Tars map[uint64]int64 // V: the length of the tar of each generation
}

func TestDF241Lab(t *testing.T) {
	switch os.Getenv("DF241_PHASE") {
	case "build":
		df241LabBuild(t)
	case "closure":
		df241LabClosure(t)
	case "transitions":
		df241LabTransitions(t)
	case "scale":
		df241LabScale(t)
	case "roots":
		df241LabRoots(t)
	case "rootsrun":
		df241LabRootsRun(t)
	default:
		t.Skip("DF241_PHASE")
	}
}

func df241LabBuild(t *testing.T) {
	data, dir := os.Getenv("DF241_DATA"), os.Getenv("DF241_LAB")
	pip, st := df241Releases(t, data)
	x := t.TempDir()
	now := time.Time{}
	old := ftNow
	ftNow = func() time.Time { return now }
	defer func() { ftNow = old }()
	s := df163Open(t, dir)
	ids := df241LabIDs{Gens: map[string]map[uint64]string{}, Tars: map[uint64]int64{}}
	note := func(id string, g uint64, rel string) {
		if ids.Gens[id] == nil {
			ids.Gens[id] = map[uint64]string{}
		}
		ids.Gens[id][g] = rel
	}
	now = pip[0].Uploaded.Add(-time.Hour)
	p := df150New(t, s)
	ids.P = p.id
	vol := df179Volume(t, s, 64<<20)
	ids.V = vol
	vw := must2(s.VolumeOpenWriter(vol, 0))
	var b *FileTree
	for i, r := range pip {
		now = r.Uploaded
		src, raw := df241Unpack(t, filepath.Join(data, r.File), filepath.Join(x, r.File))
		must2(p.SyncDir(src, "", FileTreeSyncOptions{Checksum: true}))
		note(p.id, df150Commit(t, p).Gen, r.File)
		must2(vw.WriteAt(raw, 0))
		vr := must2(vw.Commit())
		note(vol, vr.Gen, r.File)
		ids.Tars[vr.Gen] = int64(len(raw))
		if i == 6 { // a branch of the 7th release, with three generations of its own: releases 8 to 10 and a patch
			now = r.Uploaded.Add(time.Minute)
			fork := must2(s.FileTreeFork(p.id, p.Head().Gen))
			ids.B, ids.ForkGen = fork.Tree, p.Head().Gen
			note(ids.B, fork.Gen, r.File)
			b = must2(s.FileTreeOpen(ids.B, 0))
		}
	}
	mustOK(t, vw.Close())
	for _, r := range pip[7:10] {
		now = r.Uploaded.Add(time.Hour)
		src, _ := df241Unpack(t, filepath.Join(data, r.File), filepath.Join(x, "b-"+r.File))
		mustOK(t, os.WriteFile(filepath.Join(src, "BRANCH-PATCH"), []byte("patched "+r.Version+"\n"), 0o644))
		must2(b.SyncDir(src, "", FileTreeSyncOptions{Checksum: true}))
		note(ids.B, df150Commit(t, b).Gen, "b-"+r.File)
	}
	mustOK(t, b.Close())
	now = st[0].Uploaded.Add(-time.Hour)
	sw := df150New(t, s)
	ids.S = sw.id
	for i, r := range st {
		now = r.Uploaded
		src, _ := df241Unpack(t, filepath.Join(data, r.File), filepath.Join(x, r.File))
		must2(sw.SyncDir(src, "", FileTreeSyncOptions{Checksum: true}))
		note(sw.id, df150Commit(t, sw).Gen, r.File)
		if i == 4 {
			c := df179Take(t, s, "", CaptureMember{Name: "s", Kind: "tree", ID: sw.id})
			ids.Series, ids.Captured = c.Series, c.Members[0].Generation
		}
	}
	mustOK(t, p.Close())
	mustOK(t, sw.Close())
	df184Do(t, s, OwnerRequest{Op: "create", Name: "ci"})
	df184Do(t, s, OwnerRequest{Op: "adopt", Owner: "ci", Roots: []string{"tree:" + ids.S}})
	mustOK(t, s.Close())
	mustOK(t, os.WriteFile(dir+".ids.json", must2(json.MarshalIndent(ids, "", " ")), 0o644))
}

func df241LabClosure(t *testing.T) {
	dir := os.Getenv("DF241_LAB")
	var plan GenPlan
	mustOK(t, json.Unmarshal(must2(os.ReadFile(os.Getenv("DF241_PLAN"))), &plan))
	ends := map[string]bool{}
	for _, r := range plan.Roots {
		for _, g := range r.End {
			ends[r.Kind+":"+volKeyOf(r.ID, g.Gen)] = true
		}
	}
	s := df163Open(t, dir)
	defer s.Close()
	n := df241Released(t, &df241Store{s: s, dir: dir}, ends)
	fmt.Printf("{\"closure_unique_bytes\": %d, \"plan_unique_bytes\": %d, \"ends\": %d}\n", n, plan.Released.Unique, len(ends))
}

// df241LabTransitions: the sdists of both families overwritten under one key each in a versioned bucket; current objects go warm at
// once, retained versions cold a day after they were replaced. Two days on, the plan's classes and what a rebalance puts in the cold
// tier.
func df241LabTransitions(t *testing.T) {
	pip, st := df241Releases(t, os.Getenv("DF241_DATA"))
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.initTierRoots())
	mustOK(t, s.CreateBucket("dist"))
	l := newDF203Lab(t, s)
	l.want(200, "PUT", "/dist?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	l.rules("dist", df203Rule("<Prefix></Prefix>",
		"<Transition><Days>0</Days><StorageClass>STANDARD_IA</StorageClass></Transition>"+
			"<NoncurrentVersionTransition><NoncurrentDays>1</NoncurrentDays><StorageClass>GLACIER_IR</StorageClass></NoncurrentVersionTransition>"))
	var input int64
	for _, fam := range [][]df241Release{pip, st} {
		for _, r := range fam {
			b := must2(os.ReadFile(filepath.Join(os.Getenv("DF241_DATA"), r.File)))
			input += int64(len(b))
			must2(s.PutObject("dist", r.Family+".tar.gz", b, "", nil))
		}
	}
	at := time.Now().Add(48 * time.Hour)
	rep := must2(s.planLifecycle(context.Background(), lifecycleRequest{Bucket: "dist", At: &at}))
	mustOK(t, s.Close())
	tierClock = func() time.Time { return at }
	defer func() { tierClock = time.Now }()
	start := time.Now()
	res, err := tierRebalance(dir, rebalanceOptions{Apply: true, TargetBytes: 64 << 20})
	mustOK(t, err)
	took := time.Since(start)
	res.Steps = nil // per pack; the totals stay
	size := func(sub string) (n int64) {
		filepath.Walk(filepath.Join(dir, sub), func(_ string, fi os.FileInfo, err error) error {
			if err == nil && fi.Mode().IsRegular() {
				n += fi.Size()
			}
			return nil
		})
		return n
	}
	out := map[string]any{"input_bytes": input, "classes": rep.Classes, "cold_tier_bytes": size("tiers/cold"),
		"warm_tier_bytes": size("tiers/warm"), "rebalance": res, "rebalance_seconds": took.Seconds()}
	fmt.Println(string(must2(json.Marshal(out))))
}

func df241LabScale(t *testing.T) {
	dir := os.Getenv("DF241_LAB")
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("many"))
	if os.Getenv("DF241_RULES") == "1" {
		l := newDF203Lab(t, s)
		l.rules("many", df203Rule("<Prefix>a</Prefix>", "<Transition><Days>0</Days><StorageClass>STANDARD_IA</StorageClass></Transition>"+
			"<NoncurrentVersionTransition><NoncurrentDays>0</NoncurrentDays><StorageClass>GLACIER_IR</StorageClass></NoncurrentVersionTransition>"))
	}
	body := make([]byte, 2048)
	for i := range 80_000 { // 60,000 keys, 20,000 of them overwritten: retained rows
		k := i % 60_000
		for j := range body {
			body[j] = byte(i*31 + j*7 + j>>5)
		}
		prefix := "a"
		if k%2 == 1 {
			prefix = "b"
		}
		must2(s.PutObject("many", fmt.Sprintf("%s/%06d", prefix, k), body, "", nil))
	}
	mustOK(t, s.Close())
}

func df241LabRoots(t *testing.T) {
	dir := os.Getenv("DF241_LAB")
	n := must2(strconv.Atoi(os.Getenv("DF241_N")))
	s := df163Open(t, dir)
	var ids []string
	for i := range n {
		var ft *FileTree
		if i%10 == 9 { // a fork of the previous tree's second generation
			fork := must2(s.FileTreeFork(ids[i-1], 2))
			ft = must2(s.FileTreeOpen(fork.Tree, 0))
		} else {
			ft = must2(s.fileTreeNew())
		}
		for g := range 3 {
			df150Put(t, ft, fmt.Sprintf("f%d", g), []byte(fmt.Sprintf("tree %d generation %d", i, g)))
			df150Commit(t, ft)
		}
		ids = append(ids, ft.id)
		mustOK(t, ft.Close())
	}
	mustOK(t, s.Close())
}

func df241LabRootsRun(t *testing.T) {
	s := df163Open(t, os.Getenv("DF241_LAB"))
	defer s.Close()
	now := time.Now().AddDate(0, 0, 5)
	t0 := time.Now()
	plan := must2(s.PlanGenLifecycle(nil, now, false))
	planned := time.Since(t0)
	t0 = time.Now()
	run := must2(s.RunGenLifecycle(t.Context(), plan, now, 0))
	fmt.Printf("{\"ends\": %d, \"removed\": %d, \"kept\": %d, \"plan_s\": %.3f, \"run_s\": %.3f}\n", plan.Ends, len(run.Removed), len(run.Kept), planned.Seconds(), time.Since(t0).Seconds())
}
