package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func woven679Box(x woven677Tensor, c0, c1 int) []byte {
	b := make([]byte, 0, x.rows*(c1-c0)*x.elem)
	for r := 0; r < x.rows; r++ {
		b = append(b, x.data[(r*x.cols+c0)*x.elem:(r*x.cols+c1)*x.elem]...)
	}
	return b
}
func woven679Residual(base, body []byte, arm int) []byte {
	out := make([]byte, len(body))
	if arm == 0 {
		for i := range out {
			out[i] = base[i] ^ body[i]
		}
		return out
	}
	n := len(body) / 2
	for i := 0; i < n; i++ {
		x := binary.LittleEndian.Uint16(body[2*i:]) - binary.LittleEndian.Uint16(base[2*i:])
		out[i] = byte(x)
		out[n+i] = byte(x >> 8)
	}
	return out
}
func woven679Restore(base, res []byte, arm int) []byte {
	out := make([]byte, len(res))
	if arm == 0 {
		for i := range out {
			out[i] = base[i] ^ res[i]
		}
		return out
	}
	n := len(res) / 2
	for i := 0; i < n; i++ {
		v := uint16(res[i]) | uint16(res[n+i])<<8
		binary.LittleEndian.PutUint16(out[2*i:], binary.LittleEndian.Uint16(base[2*i:])+v)
	}
	return out
}
func TestBacklogNativeCrossLayoutResidual679(t *testing.T) {
	src := os.Getenv("ZEROS3_BACKLOG_679_DIR")
	base := woven677Load(t, filepath.Join(src, "base-subset.safetensors"))
	target := woven677Load(t, filepath.Join(src, "instruct-subset.safetensors"))
	if len(base) != len(target) {
		t.Fatal("tensor set")
	}
	for i := range base {
		if base[i].name != target[i].name || base[i].cols != target[i].cols || base[i].rows != target[i].rows || base[i].dtype != target[i].dtype {
			t.Fatal("exact tensor schema")
		}
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	host := t.TempDir()
	dir := filepath.Join(host, "base-full")
	woven677Write(t, dir, base, 1)
	a, e := s.CheckpointSave(dir, "", 0, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	dir = filepath.Join(host, "base-eight-ranks")
	woven677Write(t, dir, base, 8)
	b, e := s.CheckpointSave(dir, a.Root.Tree, 0, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	// This is the real persisted source checkpoint in a different layout, not
	// simply a previously loaded model tensor used as a hypothetical predictor.
	c, e := s.CheckpointOpen(b.Root.Tree, b.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	if !c.r.root.woven {
		t.Fatal("native source must use woven layout")
	}
	byName := map[string]CheckpointTensor{}
	for _, x := range c.Tensors() {
		byName[x.Name] = x
	}
	for _, ranks := range []int{4, 16} {
		td := filepath.Join(host, fmt.Sprintf("target-%d", ranks))
		wanted := woven677Write(t, td, target, ranks)
		// Native current behavior: exact unequal tensor data must be stored rather than
		// assume a source layout matches just because tensor metadata agrees.
		commit, e := s.CheckpointSave(td, "", 0, []string{volKeyOf(b.Root.Tree, b.Root.Gen)}, false, false)
		if e != nil {
			t.Fatal(e)
		}
		rr, e := s.FileTreeOpenReader(commit.Root.Tree, commit.Root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		for k, want := range wanted {
			f, e := rr.Open(k)
			if e != nil {
				t.Fatal(e)
			}
			got := make([]byte, len(want))
			n, e := f.ReadAt(got, 0)
			if e != nil || n != len(want) || !bytes.Equal(got, want) {
				t.Fatal("exact target checkpoint", k, n, e)
			}
		}
		if e = rr.Close(); e != nil {
			t.Fatal(e)
		}
		var rawBytes, predBytes, changedWords, totalWords int64
		var readTime time.Duration
		var encoded [2][3]int64
		var encodeTime [2][3]time.Duration
		var decodeTime [2][3]time.Duration
		var pieces int
		for i, x := range target {
			tensor := byName[x.name]
			if len(tensor.Shape) != 2 {
				t.Fatal("source coordinate provenance", x.name)
			}
			for rank := 0; rank < ranks; rank++ {
				c0, c1 := x.cols*rank/ranks, x.cols*(rank+1)/ranks
				want := woven679Box(x, c0, c1)
				var buf bytes.Buffer
				at := time.Now()
				if e = c.Write(&buf, &tensor, []int64{0, int64(c0)}, []int64{int64(x.rows), int64(c1)}); e != nil {
					t.Fatal("native source layout box", e)
				}
				readTime += time.Since(at)
				predict := buf.Bytes()
				if !bytes.Equal(predict, woven679Box(base[i], c0, c1)) {
					t.Fatal("exact real source tensor box")
				}
				rawBytes += int64(len(want))
				predBytes += int64(len(predict))
				pieces++
				for j := 0; j < len(want); j += 2 {
					totalWords++
					if want[j] != predict[j] || want[j+1] != predict[j+1] {
						changedWords++
					}
				}
				inputs := [][]byte{want, woven679Residual(predict, want, 0), woven679Residual(predict, want, 1)}
				for ci, codec := range []uint8{archGzip, archLZMA} {
					for arm, plain := range inputs {
						at := time.Now()
						enc := encodeArchiveBlock(plain, codec)
						encodeTime[ci][arm] += time.Since(at)
						encoded[ci][arm] += enc.stored
						if sha256.Sum256(enc.data) != enc.sha {
							t.Fatal("exact coded bytes")
						}
						at = time.Now()
						got, e := decodeArchiveBlock(&enc.archiveRow, enc.data)
						if e != nil {
							t.Fatal(e)
						}
						if arm > 0 {
							got = woven679Restore(predict, got, arm-1)
						}
						decodeTime[ci][arm] += time.Since(at)
						if !bytes.Equal(got, want) {
							t.Fatal("exact original target box", x.name, rank, ci, arm)
						}
					}
				}
			}
		}
		t.Logf("cross_layout_residual ranks=%d tensors=%d pieces=%d original_bytes=%d native_predictor_bytes=%d changed_words=%d total_words=%d predictor_wall=%s native_target_new_block_bytes=%d native_target_new_node_bytes=%d gzip_raw_xor_delta=%v lzma_raw_xor_delta=%v encode_times=%v decode_times=%v", ranks, len(target), pieces, rawBytes, predBytes, changedWords, totalWords, readTime, commit.Commit.BlockBytes, commit.Commit.NodeBytes, encoded[0], encoded[1], encodeTime, decodeTime)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep original groups", e, v.Issues)
	}
}
