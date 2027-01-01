package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func srcPathNG(root string) srcNG {
	return srcNG{size: func(p string) (int64, error) {
		i, e := os.Stat(filepath.Join(root, filepath.FromSlash(p)))
		if e != nil {
			return 0, e
		}
		if !i.Mode().IsRegular() {
			return 0, ngErr("regular file required")
		}
		return i.Size(), nil
	}, read: func(p string, o, n int64) ([]byte, error) {
		f, e := os.Open(filepath.Join(root, filepath.FromSlash(p)))
		if e != nil {
			return nil, e
		}
		defer f.Close()
		b := make([]byte, n)
		_, e = f.ReadAt(b, o)
		return b, e
	}}
}
func TestActualRaw5247(t *testing.T) {
	root := os.Getenv("ZS_RAW_NG5247")
	home := os.Getenv("ZS_ROOT_NG5247")
	b, e := os.ReadFile(filepath.Join(home, "studies/5244/out/reference.json"))
	if e != nil {
		t.Fatal(e)
	}
	var refs []struct {
		Label, Phase, WholeSHA string `json:"-"`
		Queries                []struct {
			Lo, Hi   [3]int64
			SHA256   string
			Selected int64
		}
	}
	// Explicit fields for the independently generated wire receipt.
	var reports []struct {
		Label    string `json:"label"`
		Phase    string `json:"phase"`
		WholeSHA string `json:"whole_sha"`
		Missing  int    `json:"missing"`
		Queries  []struct {
			Lo, Hi   [3]int64
			SHA256   string
			Selected int64
		}
	}
	_ = refs
	if e = json.Unmarshal(b, &reports); e != nil || len(reports) != 6 {
		t.Fatal(e, len(reports))
	}
	for _, x := range reports {
		r, e := openNG(srcPathNG(filepath.Join(root, x.Label+"-"+x.Phase)), 0, 64<<20)
		if e != nil {
			t.Fatal(e)
		}
		raw, s, e := r.query([3]int64{}, r.scale.Size)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.WholeSHA || s.Missing != x.Missing {
			t.Fatal("whole", x.Label, x.Phase, e, s)
		}
		for _, q := range x.Queries {
			p, s, e := r.query(q.Lo, q.Hi)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(p)) != q.SHA256 || s.Bytes != q.Selected {
				t.Fatal("exact actual query", x.Label, x.Phase, q, s, e)
			}
		}
		t.Logf("actual raw %s %s queries=%d missing=%d exact=true", x.Label, x.Phase, len(x.Queries), x.Missing)
	}
}
func TestActualSeg5247(t *testing.T) {
	root := os.Getenv("ZS_SEG_NG5247")
	home := os.Getenv("ZS_ROOT_NG5247")
	b, e := os.ReadFile(filepath.Join(home, "studies/5245/out/reference.json"))
	if e != nil {
		t.Fatal(e)
	}
	var reports []struct {
		Label   string `json:"label"`
		RawSHA  string `json:"raw_sha"`
		Missing int
		Queries []struct {
			Pos      [3]int64
			Value    uint64
			Selected int64
		}
	}
	if e = json.Unmarshal(b, &reports); e != nil || len(reports) != 4 {
		t.Fatal(e, len(reports))
	}
	for _, x := range reports {
		r, e := openNG(srcPathNG(filepath.Join(root, x.Label)), 0, 64<<20)
		if e != nil {
			t.Fatal(e)
		}
		raw, s, e := r.query([3]int64{}, r.scale.Size)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.RawSHA || s.Missing != x.Missing {
			t.Fatal("whole segmentation", x.Label, e, s)
		}
		for _, q := range x.Queries {
			hi := q.Pos
			for i := range hi {
				hi[i]++
			}
			p, s, e := r.query(q.Pos, hi)
			if e != nil {
				t.Fatal(x.Label, q, e)
			}
			var v uint64
			if len(p) == 4 {
				v = uint64(binary.LittleEndian.Uint32(p))
			} else if len(p) == 8 {
				v = binary.LittleEndian.Uint64(p)
			} else {
				t.Fatal("point width")
			}
			if v != q.Value || s.Bytes != q.Selected {
				t.Fatal("actual segmentation query", x.Label, q, v, s)
			}
		}
		t.Logf("actual segmentation %s queries=%d missing=%d exact=true", x.Label, len(x.Queries), x.Missing)
	}
}
