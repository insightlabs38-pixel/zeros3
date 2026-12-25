package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type pc417Member struct {
	PackID  string
	Length  int
	Present bool
	SHA     [32]byte
}
type pc417Head struct {
	Epoch   int
	Width   int
	Members [4]pc417Member
	Parity  [2][][32]byte
}

const pc417Slice = 16 << 10

func pc417Parity(data [4][]byte, width int, live [4]pc417Member) [2][]byte {
	var out [2][]byte
	for i := range out {
		out[i] = make([]byte, width)
		for j := range data {
			if live[j].Present {
				protMulAdd(out[i], data[j], protCoef(4, 4+i, j))
			}
		}
	}
	return out
}
func pc417Stage(t *testing.T, dir string, h *pc417Head, p [2][]byte) (int64, int) {
	t.Helper()
	var written int64
	var files int
	for i, col := range p {
		h.Parity[i] = nil
		for at := 0; at < len(col); at += pc417Slice {
			b := col[at:min(at+pc417Slice, len(col))]
			sum := sha256.Sum256(b)
			h.Parity[i] = append(h.Parity[i], sum)
			path := filepath.Join(dir, "slices", hex.EncodeToString(sum[:]))
			if old, e := os.ReadFile(path); e == nil {
				if !bytes.Equal(old, b) {
					t.Fatal("immutable reference slice")
				}
				continue
			} else if !os.IsNotExist(e) {
				t.Fatal(e)
			}
			if e := writeFileDurable(filepath.Join(dir, "tmp"), path, b); e != nil {
				t.Fatal(e)
			}
			written += int64(len(b))
			files++
		}
	}
	if e := syncDir(filepath.Join(dir, "slices")); e != nil {
		t.Fatal(e)
	}
	return written, files
}
func pc417Commit(t *testing.T, dir string, h pc417Head) {
	t.Helper()
	b, e := json.Marshal(h)
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(b)
	b = append(b, sum[:]...)
	if e = writeFileDurable(filepath.Join(dir, "tmp"), filepath.Join(dir, "HEAD"), b); e != nil {
		t.Fatal(e)
	}
	if e = syncDir(dir); e != nil {
		t.Fatal(e)
	}
}
func pc417Load(t *testing.T, dir string) (pc417Head, [2][]byte) {
	t.Helper()
	var h pc417Head
	var out [2][]byte
	b, e := os.ReadFile(filepath.Join(dir, "HEAD"))
	if e != nil {
		t.Fatal(e)
	}
	if len(b) < 32 {
		t.Fatal("reference head truncated")
	}
	sum := sha256.Sum256(b[:len(b)-32])
	if !bytes.Equal(sum[:], b[len(b)-32:]) {
		t.Fatal("reference head identity")
	}
	b = b[:len(b)-32]
	if e = json.Unmarshal(b, &h); e != nil {
		t.Fatal(e)
	}
	for i, rows := range h.Parity {
		for _, sum := range rows {
			p, e := os.ReadFile(filepath.Join(dir, "slices", hex.EncodeToString(sum[:])))
			if e != nil || sha256.Sum256(p) != sum {
				t.Fatal("exact committed parity slice", e)
			}
			out[i] = append(out[i], p...)
		}
		if len(out[i]) != h.Width {
			t.Fatal("exact parity width")
		}
	}
	return h, out
}
func pc417Recover(t *testing.T, dir string, h pc417Head, p [2][]byte, data [4][]byte) {
	t.Helper()
	for a := 0; a < 4; a++ {
		if !h.Members[a].Present {
			continue
		}
		for b := a; b < 4; b++ {
			if !h.Members[b].Present {
				continue
			}
			var columns [][]byte
			var use []int
			for i := 0; i < 4; i++ {
				if i == a || i == b {
					continue
				}
				q := make([]byte, h.Width)
				if h.Members[i].Present {
					copy(q, data[i])
				}
				columns = append(columns, q)
				use = append(use, i)
			}
			for i := 0; len(columns) < 4; i++ {
				columns = append(columns, p[i])
				use = append(use, 4+i)
			}
			inv, e := protDecoder(4, use)
			if e != nil {
				t.Fatal(e)
			}
			for _, i := range []int{a, b} {
				q := make([]byte, h.Width)
				for j, col := range columns {
					protMulAdd(q, col, inv[i][j])
				}
				q = q[:h.Members[i].Length]
				if !bytes.Equal(q, data[i]) || sha256.Sum256(q) != h.Members[i].SHA {
					t.Fatal("exact native pack bytes", i)
				}
				path := filepath.Join(dir, fmt.Sprintf("recovered-%d.tmp", i))
				if e = os.WriteFile(path, q, 0600); e != nil {
					t.Fatal(e)
				}
				info, _, e := verifyPackFile(path)
				if e != nil || info.id != h.Members[i].PackID {
					t.Fatal("native pack proof", e, info.id)
				}
				os.Remove(path)
			}
		}
	}
}
func TestBacklogParityCohort417(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, family := range []string{"Go", "ELF"} {
		t.Run(family, func(t *testing.T) {
			srcPath := "base151/zeros3.go"
			if family == "ELF" {
				srcPath = "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"
			}
			src, e := os.ReadFile(filepath.Join(root, srcPath))
			if e != nil {
				t.Fatal(e)
			}
			dir := t.TempDir()
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for _, x := range []string{"slices", "tmp"} {
				if e = os.Mkdir(filepath.Join(dir, x), 0700); e != nil {
					t.Fatal(e)
				}
			}
			var data [4][]byte
			var h pc417Head
			for i, n := range []int{256 << 10, 1 << 20, 512 << 10, 768 << 10} {
				off := i * 273131
				raw := src[off : off+n]
				c := newCDCChunker(bytes.NewReader(raw))
				rows := map[[32]byte][]byte{}
				var batch []compactCandidate
				for {
					b, e := c.nextView()
					if e == io.EOF {
						break
					}
					if e != nil {
						t.Fatal(e)
					}
					sum := sha256.Sum256(b)
					if rows[sum] == nil {
						rows[sum] = bytes.Clone(b)
						batch = append(batch, compactCandidate{sum: sum, size: int64(len(b))})
					}
				}
				c.release()
				p, _, e := s.stagePack(tierHot, batch, func(h [32]byte) ([]byte, error) { return rows[h], nil }, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
				if e != nil {
					t.Fatal(e)
				}
				info, entries, e := verifyPackFile(p)
				if e != nil {
					t.Fatal(e)
				}
				info, e = s.publishPack(tierHot, p, entries)
				if e != nil {
					t.Fatal(e)
				}
				st := s.packSnap()
				for _, p := range st.packs {
					if p.id == info.id {
						data[i], e = os.ReadFile(p.path)
						if e != nil {
							t.Fatal(e)
						}
						break
					}
				}
				if len(data[i]) == 0 {
					t.Fatal("missing actual native pack")
				}
				h.Members[i] = pc417Member{info.id, len(data[i]), true, sha256.Sum256(data[i])}
				h.Width = max(h.Width, len(data[i]))
			}
			p := pc417Parity(data, h.Width, h.Members)
			written, files := pc417Stage(t, dir, &h, p)
			pc417Commit(t, dir, h)
			old, oldp := pc417Load(t, dir)
			pc417Recover(t, dir, old, oldp, data)
			head0, _ := json.Marshal(h)
			t.Logf("family=%s epoch=0 actual_native_sizes=%d/%d/%d/%d parity_full=%d staged_bytes=%d slice_files=%d head_bytes=%d", family, len(data[0]), len(data[1]), len(data[2]), len(data[3]), 2*h.Width, written, files, len(head0)+32)
			for _, retire := range []int{0, 2} {
				next := h
				next.Epoch++
				next.Members[retire].Present = false
				var updated [2][]byte
				for i := range updated {
					updated[i] = bytes.Clone(p[i])
					protMulAdd(updated[i], data[retire], protCoef(4, 4+i, retire))
				}
				full := pc417Parity(data, next.Width, next.Members)
				if !bytes.Equal(updated[0], full[0]) || !bytes.Equal(updated[1], full[1]) {
					t.Fatal("exact incremental parity")
				}
				w, n := pc417Stage(t, dir, &next, updated)
				// Controlled publication boundary: staged unreferenced slices alone
				// cannot change the old committed head or its recoverability.
				stale, sp := pc417Load(t, dir)
				if stale.Epoch != h.Epoch {
					t.Fatal("premature head")
				}
				pc417Recover(t, dir, stale, sp, data)
				pc417Commit(t, dir, next)
				got, gp := pc417Load(t, dir)
				if got.Epoch != next.Epoch || got.Members[retire].Present {
					t.Fatal("committed membership")
				}
				pc417Recover(t, dir, got, gp, data)
				head1, _ := json.Marshal(next)
				t.Logf("family=%s epoch=%d retired=%d member_bytes=%d full_parity_bytes=%d new_slice_bytes=%d new_files=%d head_bytes=%d old_head_verified=true new_head_verified=true", family, next.Epoch, retire, len(data[retire]), 2*h.Width, w, n, len(head1)+32)
				h, p = next, updated
			}
		})
	}
}
