package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"io/fs"
	"math/rand/v2"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func sa413Alloc(t *testing.T, root string) (int64, int64) {
	t.Helper()
	var l, p int64
	if e := filepath.WalkDir(root, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		f, e := d.Info()
		if e != nil {
			return e
		}
		l += f.Size()
		p += f.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return l, p
}
func sa413Child(t *testing.T, s *Store, a, b []byte, depth byte) {
	src := xdSrc{sha: sha256.Sum256(a), data: a}
	idx, e := dwDcoreBuildIndex([][]byte{a}, dwDcoreDefaultParams())
	if e != nil {
		t.Fatal(e)
	}
	blob, refs, e := xdEncodeOpsPol([]xdSrc{src}, xdFromDw(idx.Match(b)), b, sha256.Sum256(b), xdEncOpts{span: 128 << 10, program: 32 << 10, coding: true, resid: true})
	if e != nil {
		t.Fatal(e)
	}
	rec := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Depth: depth, Form: authFormDelta, Bases: refs}
	rec.Pieces, e = s.authWritePieces(context.Background(), blob)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.authProve(rec, 0); e != nil {
		t.Fatal(e)
	}
	if e = s.authPublish(rec); e != nil {
		t.Fatal(e)
	}
}
func sa413Exact(t *testing.T, s *Store, key string, want []byte) {
	t.Helper()
	_, m, e := s.headServed("b", key)
	if e != nil {
		t.Fatal(e)
	}
	p, e := s.readServedRange(m, 0, int64(len(want)))
	if e != nil || !bytes.Equal(p, want) {
		t.Fatal("exact whole", key, e)
	}
	for i := range 24 {
		off := int64((i*97123 + 1913) % (len(want) - 4096))
		p, e = s.readServedRange(m, off, off+4096)
		if e != nil || !bytes.Equal(p, want[off:off+4096]) {
			t.Fatal("exact range", key, off, e)
		}
	}
}
func TestBacklogSourceAdopt413(t *testing.T) {
	for _, size := range []int{4 << 20, 16 << 20} {
		src := make([]byte, size)
		r := rand.NewPCG(171, 413)
		state, e := r.MarshalBinary()
		if e != nil {
			t.Fatal(e)
		}
		stateWord := sourceNum("0x" + hex.EncodeToString(state[len(state)-16:]))
		for i := 0; i < size; i += 8 {
			binary.LittleEndian.PutUint64(src[i:], r.Uint64())
		}
		spec := SourceSpec{Segments: []SourceSegment{{Bytes: int64(size), Random: &SourceRandom{Generator: "gopcg", State: []sourceNum{stateWord}}}}}
		recipe, e := spec.recipe()
		if e != nil {
			t.Fatal(e)
		}
		built, e := recipe.build(t.Context())
		if e != nil {
			t.Fatal(e)
		}
		exact := make([]byte, size)
		n, e := sourceAt{built}.ReadAt(exact, 0)
		if e != nil || n != len(src) || !bytes.Equal(src, exact) {
			t.Fatal("independent producer mismatch", e, n)
		}
		a := bytes.Clone(src)
		for i := 123; i < size; i += 4093 {
			a[i] ^= 0x39
		}
		b := bytes.Clone(a)
		for i := 252; i < size; i += 8191 {
			b[i] ^= 0x19
		}
		edits, base, sha, e := srcEdits(built, bytes.NewReader(a), int64(len(a)))
		if e != nil || base != sha256.Sum256(src) || sha != sha256.Sum256(a) {
			t.Fatal(e)
		}
		for _, early := range []bool{false, true} {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			m := pr402Put(t, s, "edited", a)
			pr402Put(t, s, "child", b)
			var out declaredObject
			at := time.Now()
			if early {
				out, e = s.declareEdited(t.Context(), &spec, edits, sha, true)
				if e != nil || !out.edited {
					t.Fatal("ordinary pre-pin adoption", e, out.edited)
				}
				sa413Child(t, s, a, b, 2)
			} else {
				pin := &authRecord{SHA: sha, Size: int64(len(a)), Form: authFormPin, Gen: 1}
				for i := range m.chunkCount() {
					pin.Pieces = append(pin.Pieces, authPiece{m.sum(i), m.length(i)})
				}
				if e = s.authPublish(pin); e != nil {
					t.Fatal(e)
				}
				sa413Child(t, s, a, b, 1)
				out, e = s.declareEdited(t.Context(), &spec, edits, sha, true)
				if e != nil || !out.held {
					t.Fatal("native existing pin decision", e, out.held)
				}
			}
			work := time.Since(at)
			if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
			sa413Exact(t, s, "edited", a)
			sa413Exact(t, s, "child", b)
			l, p := sa413Alloc(t, dir)
			rec, e := s.authLoad(sha)
			if e != nil || rec == nil {
				t.Fatal(e)
			}
			dep, e := s.authLoad(sha256.Sum256(b))
			if e != nil || dep == nil {
				t.Fatal(e)
			}
			t.Logf("actual_size=%d edits=%d early_adopt=%t held=%t edited=%t anchor_depth=%d child_depth=%d logical=%d allocated=%d prep_wall=%s", size, len(edits), early, out.held, out.edited, rec.Depth, dep.Depth, l, p, work)
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			sa413Exact(t, s, "edited", a)
			sa413Exact(t, s, "child", b)
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
			s.Close()
		}
	}
}
