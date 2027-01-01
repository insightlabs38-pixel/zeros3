package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

type rawNG5248 struct {
	Label    string `json:"label"`
	Phase    string `json:"phase"`
	WholeSHA string `json:"whole_sha"`
	Missing  int
	Queries  []struct {
		Lo, Hi   [3]int64
		SHA256   string
		Selected int64
	}
}
type segNG5248 struct {
	Label   string
	RawSHA  string `json:"raw_sha"`
	Missing int
	Queries []struct {
		Pos      [3]int64
		Value    uint64
		Selected int64
	}
}

func TestNeuroglancerNative5248(t *testing.T) {
	base := os.Getenv("ZS_ROOT_NG5247")
	read := func(study string, d any) {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(base, "studies", study, "out/reference.json"))
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, d); e != nil {
			t.Fatal(e)
		}
	}
	var raw []rawNG5248
	var seg []segNG5248
	read("5244", &raw)
	read("5245", &seg)
	if len(raw) != 6 || len(seg) != 4 {
		t.Fatal("actual fixture coverage")
	}
	for _, kind := range []string{"raw", "seg"} {
		src := os.Getenv("ZS_RAW_NG5247")
		if kind == "seg" {
			src = os.Getenv("ZS_SEG_NG5247")
		}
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
		if _, e = w.SyncDir(src, "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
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
		first := "plain-base"
		if kind == "seg" {
			first = "u32-raw"
		}
		check := func(label, sha string, missing int) {
			t.Helper()
			b, p, e := rd.NeuroglancerRead(label, NeuroglancerReadOptions{})
			if e != nil || p.ResultSHA256 != sha || fmt.Sprintf("%x", sha256.Sum256(b)) != sha || p.MissingChunks != missing || p.TreeGeneration != root.Gen || p.TreeCommitment != fmt.Sprintf("%x", root.commit) {
				t.Fatal("actual whole", kind, label, e, p)
			}
			if label == first {
				if _, _, e = rd.NeuroglancerRead(label, NeuroglancerReadOptions{RequireStored: true}); e == nil {
					t.Fatal("missing chunk strict")
				}
				if _, _, e = rd.NeuroglancerRead(label, NeuroglancerReadOptions{MaxResultBytes: int64(len(b) - 1)}); e == nil {
					t.Fatal("result budget")
				}
			}
		}
		if kind == "raw" {
			for _, x := range raw {
				label := x.Label + "-" + x.Phase
				check(label, x.WholeSHA, x.Missing)
				for _, q := range x.Queries {
					b, p, e := rd.NeuroglancerRead(label, NeuroglancerReadOptions{From: q.Lo, To: q.Hi})
					if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA256 || p.QueryInputBytes != q.Selected {
						t.Fatal("actual raw query", label, q, p, e)
					}
				}
				t.Logf("native raw %s queries=%d exact=true", label, len(x.Queries))
			}
		}
		if kind == "seg" {
			for _, x := range seg {
				check(x.Label, x.RawSHA, x.Missing)
				for _, q := range x.Queries {
					hi := q.Pos
					for i := range hi {
						hi[i]++
					}
					b, p, e := rd.NeuroglancerRead(x.Label, NeuroglancerReadOptions{From: q.Pos, To: hi})
					if e != nil {
						t.Fatal(x.Label, q, e)
					}
					var v uint64
					if len(b) == 4 {
						v = uint64(binary.LittleEndian.Uint32(b))
					} else if len(b) == 8 {
						v = binary.LittleEndian.Uint64(b)
					} else {
						t.Fatal("point width")
					}
					if v != q.Value || p.QueryInputBytes != q.Selected {
						t.Fatal("actual segmentation query", x.Label, q, v, p)
					}
				}
				t.Logf("native segmentation %s queries=%d exact=true", x.Label, len(x.Queries))
			}
		}
		label := "shard-gzip-base"
		if kind == "seg" {
			label = "u64-gzip"
		}
		lo, hi := [3]int64{0, 0, 0}, [3]int64{8, 8, 64}
		a, p, e := rd.NeuroglancerRead(label, NeuroglancerReadOptions{From: lo, To: hi})
		if e != nil {
			t.Fatal(e)
		}
		b, q, e := rd.NeuroglancerRead(label, NeuroglancerReadOptions{From: lo, To: hi, MaxIndexCacheBytes: 1})
		if e != nil || !bytes.Equal(a, b) || q.EstimatedIndexCacheBytes > 1 {
			t.Fatal("bounded cache fallback", q, e)
		}
		if p.QueryInputBytes > 1 {
			if _, _, e = rd.NeuroglancerRead(label, NeuroglancerReadOptions{From: lo, To: hi, MaxQueryInputBytes: p.QueryInputBytes - 1}); e == nil {
				t.Fatal("one-under input budget")
			}
		}
		if _, _, e = rd.NeuroglancerRead(label, NeuroglancerReadOptions{From: lo, To: hi, MaxDecodedChunkBytes: 1}); e == nil {
			t.Fatal("decoded budget")
		}
		w, e = s.FileTreeOpen(root.Tree, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if e = w.Remove(first + "/info"); e != nil {
			t.Fatal(e)
		}
		head, e := w.Commit()
		if e != nil {
			t.Fatal(e)
		}
		w.Close()
		if _, _, e = rd.NeuroglancerRead(first, NeuroglancerReadOptions{}); e != nil {
			t.Fatal("pinned old", e)
		}
		nr, e := s.FileTreeOpenReader(head.Tree, head.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if _, _, e = nr.NeuroglancerRead(first, NeuroglancerReadOptions{}); e == nil {
			t.Fatal("new metadata missing")
		}
		nr.Close()
		rd.Close()
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		cli := func(ok bool, args ...string) []byte {
			cmd := exec.Command(os.Args[0], append([]string{"-test.run", "^TestNeuroglancerCLIHelper5248$", "--"}, args...)...)
			cmd.Env = append(os.Environ(), "ZS_NG5248_CLI=1")
			p, e := cmd.CombinedOutput()
			if (e == nil) != ok {
				t.Fatal(args, e, string(p))
			}
			return p
		}
		data := cli(true, "neuroglancer-read", root.Tree, label, "-store", dir, "-gen", fmt.Sprint(root.Gen), "-from", "0,0,0", "-to", "8,8,64")
		if !bytes.Equal(data, a) {
			t.Fatal("CLI raw")
		}
		var receipt NeuroglancerReadReceipt
		data = cli(true, "neuroglancer-read", root.Tree, label, "-store", dir, "-gen", fmt.Sprint(root.Gen), "-from", "0,0,0", "-to", "8,8,64", "-receipt")
		if e = json.Unmarshal(data, &receipt); e != nil || receipt.ResultSHA256 != p.ResultSHA256 {
			t.Fatal("CLI receipt", e, string(data))
		}
		cli(false, "neuroglancer-read", root.Tree, label, "-endpoint", "http://127.0.0.1:1")
	}
}
func TestNeuroglancerCLIHelper5248(t *testing.T) {
	if os.Getenv("ZS_NG5248_CLI") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 {
		os.Exit(3)
	}
	runTree(os.Args[i+1:])
	os.Exit(0)
}
