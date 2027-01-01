package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNeuroglancerPointsNative5262(t *testing.T) {
	base := os.Getenv("ZS_ROOT_NG5262")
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
	for _, v := range []struct{ src, dst string }{{os.Getenv("ZS_SEG_NG5262"), "seg"}, {os.Getenv("ZS_RAW_NG5262"), "raw"}} {
		if _, e = w.SyncDir(v.src, v.dst, FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
			t.Fatal(e)
		}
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
	f, e := os.Open(filepath.Join(base, "studies/5251/out/expected.jsonl"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	d := json.NewDecoder(bufio.NewReader(f))
	count := 0
	var first [][3]int64
	var check []byte
	var label string
	for {
		var q struct {
			Label, Kind string
			Positions   [][3]int64
			Values      []uint64
		}
		e = d.Decode(&q)
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		for _, arm := range []struct {
			mode string
			cap  int64
		}{{"none", 0}, {"encoded-freeze", 16 << 10}, {"encoded-freeze", 64 << 10}, {"encoded-lru", 16 << 10}, {"encoded-lru", 64 << 10}, {"decoded", 16 << 10}, {"decoded", 64 << 10}} {
			b, p, e := rd.NeuroglancerPoints("seg/"+q.Label, q.Positions, NeuroglancerPointsOptions{CacheMode: arm.mode, MaxCacheBytes: arm.cap})
			if e != nil {
				t.Fatal(q.Label, q.Kind, arm, e)
			}
			width := len(b) / len(q.Positions)
			if width != 4 && width != 8 || p.IndexCacheBytes+p.EncodedCacheBytes+p.DecodedCacheBytes > arm.cap || p.TreeGeneration != root.Gen || p.TreeCommitment != fmt.Sprintf("%x", root.commit) {
				t.Fatal("receipt", p)
			}
			for i, v := range q.Values {
				var got uint64
				if width == 4 {
					got = uint64(binary.LittleEndian.Uint32(b[i*width:]))
				} else {
					got = binary.LittleEndian.Uint64(b[i*width:])
				}
				if got != v {
					t.Fatal(q.Label, q.Kind, arm, i, got, v)
				}
				count++
			}
			t.Logf("actual %s %s %s/%d points=%d bytes=%d calls=%d cache=%d/%d/%d", q.Label, q.Kind, arm.mode, arm.cap, len(q.Positions), p.QueryInputBytes, p.RangeReads, p.IndexCacheBytes, p.EncodedCacheBytes, p.DecodedCacheBytes)
			if first == nil {
				first = append([][3]int64(nil), q.Positions[:3]...)
				check = append([]byte(nil), b[:3*width]...)
				label = "seg/" + q.Label
			}
		}
	}
	if count != 7168 {
		t.Fatal("actual segmentation count", count)
	}
	var raw []struct {
		Label, Phase string
		Queries      []struct {
			Lo, Hi [3]int64
			SHA    string `json:"sha256"`
		}
	}
	b, e := os.ReadFile(filepath.Join(base, "studies/5244/out/reference.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &raw); e != nil {
		t.Fatal(e)
	}
	nraw := 0
	for _, x := range raw {
		for _, q := range x.Queries {
			if q.Hi[0]-q.Lo[0] != 1 || q.Hi[1]-q.Lo[1] != 1 || q.Hi[2]-q.Lo[2] != 1 {
				continue
			}
			b, p, e := rd.NeuroglancerPoints("raw/"+x.Label+"-"+x.Phase, [][3]int64{q.Lo}, NeuroglancerPointsOptions{})
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA || p.Channels != 2 {
				t.Fatal("raw actual", x.Label, q, p, e)
			}
			nraw++
		}
	}
	missing := [][3]int64{{0, 0, 0}, {0, 0, 0}}
	if b, p, e := rd.NeuroglancerPoints("raw/plain-base", missing, NeuroglancerPointsOptions{}); e != nil || !bytes.Equal(b, make([]byte, 8)) || p.MissingPoints != 2 {
		t.Fatal("actual missing repeated", p, e)
	}
	if b, _, e := rd.NeuroglancerPoints("raw/plain-base", missing, NeuroglancerPointsOptions{RequireStored: true}); e == nil || b != nil {
		t.Fatal("actual require stored")
	}
	if nraw == 0 {
		t.Fatal("raw controls absent")
	}
	t.Logf("actual point count=%d raw multichannel=%d", count, nraw)
	actual, p, e := rd.NeuroglancerPoints(label, first, NeuroglancerPointsOptions{CacheMode: "none"})
	if e != nil || !bytes.Equal(actual, check) {
		t.Fatal("known points", e)
	}
	for _, o := range []NeuroglancerPointsOptions{{MaxPoints: 2}, {MaxQueryInputBytes: p.QueryInputBytes - 1, CacheMode: "none"}, {MaxResultBytes: p.ResultBytes - 1}, {CacheMode: "unknown"}} {
		if b, _, e := rd.NeuroglancerPoints(label, first, o); e == nil || b != nil {
			t.Fatal("budget or invalid mode", o)
		}
	}
	if b, _, e := rd.NeuroglancerPoints(label, [][3]int64{{-1, 0, 0}}, NeuroglancerPointsOptions{}); e == nil || b != nil {
		t.Fatal("bounds")
	}
	if b, p, e := rd.NeuroglancerPoints(label, nil, NeuroglancerPointsOptions{}); e != nil || len(b) != 0 || p.Points != 0 {
		t.Fatal("empty", p, e)
	}
	// Existing full cuboid behavior remains exact; source metadata removal only affects the newer root.
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Remove(label + "/info"); e != nil {
		t.Fatal(e)
	}
	head, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	if b, _, e := rd.NeuroglancerPoints(label, first, NeuroglancerPointsOptions{}); e != nil || !bytes.Equal(b, check) {
		t.Fatal("old pinned point", e)
	}
	nr, e := s.FileTreeOpenReader(head.Tree, head.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = nr.NeuroglancerPoints(label, first, NeuroglancerPointsOptions{}); e == nil {
		t.Fatal("new root missing metadata")
	}
	nr.Close()
	rd.Close()
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	j, _ := json.Marshal(first)
	cmd := exec.Command(os.Args[0], "-test.run", "^TestNeuroglancerPointsCLIHelper5262$", "--", "neuroglancer-points", "--store", dir, "--gen", fmt.Sprint(root.Gen), "--points", string(j), root.Tree, label)
	cmd.Env = append(os.Environ(), "ZS_NG5262_CLI=1")
	b, e = cmd.Output()
	if e != nil || !bytes.Equal(b, check) {
		t.Fatal("CLI", e, len(b))
	}
}
func TestNeuroglancerPointsCLIHelper5262(t *testing.T) {
	if os.Getenv("ZS_NG5262_CLI") == "" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runTree(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(2)
}
