package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func hr419Exact(t *testing.T, s *Store, k string, want []byte) {
	t.Helper()
	_, m, e := s.headServed("b", k)
	if e != nil {
		t.Fatal(e)
	}
	b, e := s.readServedRange(m, 0, int64(len(want)))
	if e != nil || !bytes.Equal(b, want) {
		t.Fatal("exact handoff read", k, e)
	}
}
func TestBacklogHandoffRead419(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "base151/zeros3.go"))
	if e != nil {
		t.Fatal(e)
	}
	for _, count := range []int{128, 2048} {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		keys := map[string][]byte{}
		for i := range count {
			k := fmt.Sprintf("key-%05d", i)
			off := (i * 7919) % (len(raw) - 4096)
			p := raw[off : off+4096]
			keys[k] = p
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
			if e == nil {
				_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
		}
		if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
			t.Fatal(e)
		}
		if _, e = HandoffSeal(dir); !errors.Is(e, errGCStoreInUse) {
			t.Fatal("native open writer seal gate", e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		for rep := range 3 {

			// Verify the native read-only handle's actual lease behavior,
			// rather than assuming it owns the exclusive store lock.
			reader, e := OpenStoreShared(dir)
			if e != nil {
				t.Fatal(e)
			}
			hr419Exact(t, reader, "key-00000", keys["key-00000"])
			at := time.Now()
			seal, e := HandoffSeal(dir)
			sealWall := time.Since(at)
			gateRefused := errors.Is(e, errGCStoreInUse)
			var closeWall time.Duration
			if gateRefused {
				at = time.Now()
				if e = reader.Close(); e != nil {
					t.Fatal(e)
				}
				closeWall = time.Since(at)
				at = time.Now()
				seal, e = HandoffSeal(dir)
				sealWall += time.Since(at)
			}
			if e != nil {
				t.Fatal(e)
			}
			if !gateRefused {
				hr419Exact(t, reader, "key-00000", keys["key-00000"])
				hr419Exact(t, reader, fmt.Sprintf("key-%05d", count-1), keys[fmt.Sprintf("key-%05d", count-1)])
				if e = reader.Close(); e != nil {
					t.Fatal(e)
				}
			}

			// Native read-only open after the source is fenced. No writer can
			// acquire the published ownership state.
			at = time.Now()
			ro, e := OpenStoreShared(dir)
			if e != nil {
				t.Fatal("sealed read-only source", e)
			}
			openWall := time.Since(at)
			for _, i := range []int{0, count / 2, count - 1} {
				k := fmt.Sprintf("key-%05d", i)
				hr419Exact(t, ro, k, keys[k])
			}
			if v, e := ro.Verify(true); e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
			if e = ro.Close(); e != nil {
				t.Fatal(e)
			}
			if w, e := OpenStore(dir); e == nil {
				w.Close()
				t.Fatal("sealed writer opened")
			}
			at = time.Now()
			if _, e = HandoffCancel(dir, false); e != nil {
				t.Fatal(e)
			}
			cancel := time.Since(at)
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			hr419Exact(t, s, "key-00000", keys["key-00000"])
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			t.Logf("objects=%d rep=%d native_reader_gate_refused=%t close=%s seal=%s sealed_shared_open=%s interruption=%s cancel=%s native_seal_ms=%.3f", count, rep, gateRefused, closeWall, sealWall, openWall, closeWall+sealWall+openWall, cancel, seal.SealMs)
		}
	}
}
