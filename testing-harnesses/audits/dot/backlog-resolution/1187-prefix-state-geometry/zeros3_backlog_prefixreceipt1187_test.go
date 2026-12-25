package main

import (
	"bytes"
	"crypto/sha256"
	"encoding"
	"encoding/binary"
	"encoding/json"
	"hash"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

type cut1187 struct{ At, Least int64 }
type walk1187 struct {
	State          int8
	AfterMeta      bool
	Pos, Next      int64
	Carry          []byte
	Tried          int
	Col, Rows, Enc int64
	Places         []cut1187
	Cuts           int64
	Keep           bool
	At             []int64
}

func walkDTO1187(w *pqWalk) walk1187 {
	if w.declared != nil {
		panic("not ordinary native prefix walk")
	}
	x := walk1187{State: w.state, AfterMeta: w.afterMeta, Pos: w.pos, Next: w.next, Carry: slices.Clone(w.carry), Tried: w.tried, Col: w.col, Rows: w.rows, Enc: w.enc, Cuts: w.cuts, Keep: w.keep, At: slices.Clone(w.at)}
	for _, p := range w.places {
		x.Places = append(x.Places, cut1187{p.at, p.least})
	}
	return x
}
func (x walk1187) native() *pqWalk {
	w := &pqWalk{state: x.State, afterMeta: x.AfterMeta, pos: x.Pos, next: x.Next, carry: slices.Clone(x.Carry), tried: x.Tried, col: x.Col, rows: x.Rows, enc: x.Enc, cuts: x.Cuts, keep: x.Keep, at: slices.Clone(x.At)}
	for _, p := range x.Places {
		w.places = append(w.places, pqCut{p.At, p.Least})
	}
	return w
}

type receipt1187 struct {
	Version       int
	Source, Chain [32]byte
	Part          int
	Bytes         int64
	SHA           []byte
	Walk          walk1187
}

func marshal1187(h hash.Hash) []byte {
	b, e := h.(encoding.BinaryMarshaler).MarshalBinary()
	if e != nil {
		panic(e)
	}
	return b
}
func flag1187(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
func compactSize1187(r receipt1187) int {
	// Exact byte length of proposed compact coordinate encoding, not a native decoder.
	b := append([]byte("MP1187"), r.Source[:]...)
	b = append(b, r.Chain[:]...)
	put := func(n int64) { b = binary.AppendVarint(b, n) }
	put(int64(r.Part))
	put(r.Bytes)
	put(int64(len(r.SHA)))
	b = append(b, r.SHA...)
	w := r.Walk
	for _, x := range []int64{int64(w.State), flag1187(w.AfterMeta), w.Pos, w.Next, int64(w.Tried), w.Col, w.Rows, w.Enc, w.Cuts, flag1187(w.Keep)} {
		put(x)
	}
	put(int64(len(w.Carry)))
	b = append(b, w.Carry...)
	put(int64(len(w.Places)))
	for _, p := range w.Places {
		put(p.At)
		put(p.Least)
	}
	put(int64(len(w.At)))
	for _, x := range w.At {
		put(x)
	}
	return len(b)
}
func TestBacklogPrefixReceipt1187(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1187_ROOT")
	fixtures := []struct {
		file          string
		stride, limit int
	}{
		{"exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", 5 << 20, 20 << 20},
		{"pq245-study/fixtures/wide-1024-stats.parquet", 64 << 10, 0},
		{"pq245-study/fixtures/wide-1024-nostats.parquet", 64 << 10, 0},
		{"pq103-acquisition/fixtures/mixed.parquet", 16 << 10, 0},
		{"pq103-acquisition/fixtures/plain-lz4.parquet", 16 << 10, 0},
	}
	for _, f := range fixtures {
		t.Run(filepath.Base(f.file), func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, f.file))
			if e != nil {
				t.Fatal(e)
			}
			if f.limit > 0 {
				raw = raw[:f.limit]
			}
			source := sha256.Sum256(raw)
			h := sha256.New()
			walk := &pqWalk{}
			var chain [32]byte
			var sizes []int
			var jsonBytes, maxPlaces, maxCarry int
			at := 0
			for at < len(raw) {
				end := min(at+f.stride, len(raw))
				part := raw[at:end]
				// Laboratory chain of exact content part IDs, not native journal authority.
				d := sha256.Sum256(part)
				b := append([]byte(nil), chain[:]...)
				b = append(b, d[:]...)
				b = binary.AppendUvarint(b, uint64(len(part)))
				chain = sha256.Sum256(b)
				h.Write(part)
				walk.feed(part)
				st := &mpState{}
				st.keepWalk(walk)
				if st.walk == nil {
					t.Fatal("bounded native walk not captured")
				}
				dto := walkDTO1187(st.walk)
				r := receipt1187{Version: 1, Source: source, Chain: chain, Part: len(sizes) + 1, Bytes: int64(end), SHA: marshal1187(h), Walk: dto}
				jb, e := json.Marshal(r)
				if e != nil {
					t.Fatal(e)
				}
				var back receipt1187
				if e = json.Unmarshal(jb, &back); e != nil || !reflect.DeepEqual(r, back) {
					t.Fatal("exact honest receipt", e)
				}
				jsonBytes += len(jb)
				sizes = append(sizes, compactSize1187(r))
				maxPlaces = max(maxPlaces, len(dto.Places))
				maxCarry = max(maxCarry, len(dto.Carry))
				// Standalone reference resume using independently checked exact source bytes.
				resumed := sha256.New()
				if e = resumed.(encoding.BinaryUnmarshaler).UnmarshalBinary(back.SHA); e != nil {
					t.Fatal(e)
				}
				prefix := sha256.Sum256(raw[:end])
				if !bytes.Equal(prefix[:], resumed.Sum(nil)) {
					t.Fatal("independent exact prefix")
				}
				w := back.Walk.native()
				for pos := end; pos < len(raw); {
					next := min(pos+f.stride, len(raw))
					resumed.Write(raw[pos:next])
					w.feed(raw[pos:next])
					pos = next
				}
				w.finish()
				oracle := &pqWalk{}
				for pos := 0; pos < len(raw); {
					next := min(pos+f.stride, len(raw))
					oracle.feed(raw[pos:next])
					pos = next
				}
				oracle.finish()
				if !bytes.Equal(source[:], resumed.Sum(nil)) || !reflect.DeepEqual(walkDTO1187(w), walkDTO1187(oracle)) {
					t.Fatal("resumed exact full SHA/walk")
				}
				at = end
			}
			all, spaced := 0, 0
			for i, n := range sizes {
				all += n
				if (i+1)%4 == 0 || i+1 == len(sizes) {
					spaced += n
				}
			}
			t.Logf("prefixreceipt1187 file=%s bytes=%d stride=%d count=%d full_sha=%x json_all=%d compact_all=%d every4_plus_last=%d latest=%d max_places=%d max_carry=%d", filepath.Base(f.file), len(raw), f.stride, len(sizes), source, jsonBytes, all, spaced, sizes[len(sizes)-1], maxPlaces, maxCarry)
		})
	}
}
