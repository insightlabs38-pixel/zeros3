package main

import (
	"bytes"
	"crypto/sha256"
	"encoding"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

type warm221Root struct {
	key    string
	body   []byte
	recent bool
}

func warm221Append(t *testing.T, s *Store, key string, off int64, b []byte) {
	t.Helper()
	defer s.beginOp()()
	o, e := s.appendObject(appendRequest{bucket: "b", key: key, off: off, size: int64(len(b)), id: fmt.Sprintf("%s/%d", key, off)}, bytes.NewReader(b))
	if e != nil || o.size != off+int64(len(b)) {
		t.Fatal(key, e)
	}
}

// An explicit reference to the current exact verification path: this does
// not persist digest state, bypass source reads, or implement background
// service admission. The reconstructed in-memory state is bound to the exact
// manifest identity already used by the incumbent append state cache.
func warm221Rebuild(t *testing.T, s *Store, key string) int64 {
	t.Helper()
	defer s.beginOp()()
	o, sm, e := s.headServed("b", key)
	if e != nil {
		t.Fatal(e)
	}
	if sm.sha != o.manifestSHA256 {
		copy := *sm
		copy.sha = o.manifestSHA256
		sm = &copy
	}
	st, sh, mh, e := s.appendStateOf(sm)
	if e != nil {
		t.Fatal(e)
	}
	st.sha, e = sh.(encoding.BinaryMarshaler).MarshalBinary()
	if e != nil {
		t.Fatal(e)
	}
	st.md5, e = mh.(encoding.BinaryMarshaler).MarshalBinary()
	if e != nil {
		t.Fatal(e)
	}
	st.sum = o.manifestSHA256
	// No replacement: this is the verified current root, not a mutation.
	s.appendStates.put(&st, [32]byte{})
	return sm.man.TotalLength
}
func TestBacklogAppend221RestartDemand(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_221_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := os.ReadFile(filepath.Join(root, "ext94/exact-image-cache/a3.ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("CLDR source=%x gz source=%x", sha256.Sum256(raw), sha256.Sum256(gz))
	const count = 12
	var roots []warm221Root
	for i := 0; i < count; i++ {
		src := raw
		if i%2 != 0 {
			src = gz
		}
		n := (1 + ((i * 3) % 8)) << 20
		off := (i / 2) * (1 << 20)
		b := src[off : off+n : n+off]
		roots = append(roots, warm221Root{fmt.Sprintf("stream/%02d", i), b, i >= count-3})
	}
	dir := t.TempDir()
	orig := filepath.Join(dir, "initial")
	s, e := OpenStore(orig)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for _, r := range roots {
		warm221Append(t, s, r.key, 0, r.body)
	}
	// Form a stable prior-hot cohort through actual continued append calls,
	// then close. The input to the reference predictor is a known past trace,
	// not a claim that native persisted metadata records append identities.
	for i := count - 3; i < count; i++ {
		r := &roots[i]
		p := []byte(fmt.Sprintf("past continued event %d\n", i))
		warm221Append(t, s, r.key, int64(len(r.body)), p)
		r.body = append(bytes.Clone(r.body), p...)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	bySize := make([]int, count)
	for i := range bySize {
		bySize[i] = i
	}
	slices.SortFunc(bySize, func(a, b int) int { return len(roots[b].body) - len(roots[a].body) })
	prior := []int{count - 3, count - 2, count - 1}
	// Three held next-use traces: stationary, shifted, and mixed prior heat.
	for _, trace := range []struct {
		name  string
		order []int
	}{
		{"stationary", []int{11, 9, 10, 1, 3, 7}},
		{"shifted", []int{0, 2, 4, 6, 8, 1}},
		{"mixed", []int{6, 10, 3, 9, 0, 5}},
	} {
		t.Run(trace.name, func(t *testing.T) {
			exact := map[int][]chunkRef{}
			for _, mode := range []struct {
				name string
				warm []int
			}{
				{"stock", nil}, {"prior-3", prior}, {"largest-3", bySize[:3]}, {"oracle-3", trace.order[:3]},
			} {
				t.Run(mode.name, func(t *testing.T) {
					dest := filepath.Join(dir, trace.name+"-"+mode.name)
					if e = os.CopyFS(dest, os.DirFS(orig)); e != nil {
						t.Fatal(e)
					}
					defer os.RemoveAll(dest)
					s, e := OpenStore(dest)
					if e != nil {
						t.Fatal(e)
					}
					at := time.Now()
					var warmBytes int64
					warmSet := map[int]bool{}
					for _, i := range mode.warm {
						warmBytes += warm221Rebuild(t, s, roots[i].key)
						warmSet[i] = true
					}
					warmWall := time.Since(at)
					before := s.appendRereads.Load()
					times := make([]time.Duration, 0, len(trace.order))
					used := int64(0)
					firstHit := 0
					at = time.Now()
					for j, i := range trace.order {
						r := roots[i]
						b := bytes.Repeat([]byte(fmt.Sprintf("new continued event %d\n", i)), 48)
						st := time.Now()
						warm221Append(t, s, r.key, int64(len(r.body)), b)
						times = append(times, time.Since(st))
						if warmSet[i] {
							used += int64(len(r.body))
							if j < 3 {
								firstHit++
							}
						}
						_, sm, e := s.headServed("b", r.key)
						if e != nil {
							t.Fatal(e)
						}
						want := sha256.Sum256(append(bytes.Clone(r.body), b...))
						if sm.man.ObjectSHA256 != hex.EncodeToString(want[:]) || sm.man.TotalLength != int64(len(r.body)+len(b)) {
							t.Fatal("recorded exact identity", i)
						}
						if mode.name == "stock" {
							exact[i] = slices.Clone(sm.man.Chunks)
						} else if !reflect.DeepEqual(exact[i], sm.man.Chunks) {
							t.Fatal("chunk geometry differs", i)
						}
					}
					wall := time.Since(at)
					n := s.appendRereads.Load() - before
					t.Logf("trace=%s mode=%s warm_bytes=%d used_warm_bytes=%d unused_warm_bytes=%d first3_hits=%d warm_wall=%s append_wall=%s total=%s rereads=%d operation_times=%v", trace.name, mode.name, warmBytes, used, warmBytes-used, firstHit, warmWall, wall, warmWall+wall, n, times)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dest)
					if e != nil {
						t.Fatal(e)
					}
					for _, i := range trace.order {
						r := roots[i]
						b := bytes.Repeat([]byte(fmt.Sprintf("new continued event %d\n", i)), 48)
						_, sm, e := s.headServed("b", r.key)
						if e != nil {
							t.Fatal(e)
						}
						want := append(bytes.Clone(r.body), b...)
						got, e := s.readServedRange(sm, 0, int64(len(want)))
						if e != nil || !bytes.Equal(want, got) {
							t.Fatal(i, e)
						}
					}
					p, e := s.Verify(true)
					if e != nil || !p.OK() {
						t.Fatal(e, p.Issues)
					}
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
				})
			}
		})
	}
}
