package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

func TestBacklogNativeCompactionRecovery1785(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	const off = 12 << 20
	const pending = "acknowledged-after-head"
	if os.Getenv("ZS_COMPACT_LOG_CHILD_1785") == "1" {
		s, e := OpenStore(os.Getenv("ZS_COMPACT_LOG_STORE_1785"))
		ok(e)
		d, e := s.VolumeOpenSession(os.Getenv("ZS_COMPACT_LOG_VOL_1785"), 0, [16]byte{})
		ok(e)
		_, e = d.WriteAt([]byte(pending), off)
		ok(e)
		ok(d.Flush())
		os.Exit(73)
	}
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	for _, sparse := range []bool{true, false} {
		t.Run(fmt.Sprint(sparse), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			ok(e)
			v, e := s.VolumeCreate(16<<20, VolumeGeometry{Block: 4096, Fanout: 64})
			ok(e)
			w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
			ok(e)
			_, e = w.WriteAt(src[1<<20:5<<20], 2<<20)
			ok(e)
			v, e = w.Commit()
			ok(e)
			ok(w.Close())
			if sparse {
				w, e = s.VolumeOpenWriter(v.Volume, v.Gen)
				ok(e)
				w.keep = true
				for p := int64(2 << 20); p < 6<<20; p += 64 << 10 {
					ok(w.Discard(p+4096, 60<<10))
				}
				v, e = w.Commit()
				ok(e)
				ok(w.Close())
			}
			oldGen := v.Gen
			oldDigest, _, e := s.VolumeDigest(v.Volume, oldGen)
			ok(e)
			ok(s.Close())
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeCompactionRecovery1785$")
			cmd.Env = append(os.Environ(), "ZS_COMPACT_LOG_CHILD_1785=1", "ZS_COMPACT_LOG_STORE_1785="+dir, "ZS_COMPACT_LOG_VOL_1785="+v.Volume)
			out, e := cmd.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 73 {
				t.Fatal(string(out), e)
			}
			s, e = OpenStore(dir)
			ok(e)
			defer s.Close()
			head, e := s.VolumeRootAt(v.Volume, 0)
			ok(e)
			if head.Gen != oldGen {
				t.Fatal("unexpected checkpoint before compact", head.Gen, oldGen)
			}
			cmp, e := s.VolumeCompact(v.Volume, 25)
			ok(e)
			r, e := s.VolumeOpenReader(v.Volume, cmp.Root.Gen)
			ok(e)
			buf := make([]byte, len(pending))
			_, e = r.ReadAt(buf, off)
			ok(e)
			ok(r.Close())
			before, _, e := s.VolumeDigest(v.Volume, oldGen)
			ok(e)
			if before != oldDigest {
				t.Fatal("old generation changed")
			}
			t.Logf("compactRecovery1785 sparse=%t before=%d after=%d extents=%d pendingVisible=%t", sparse, oldGen, cmp.Root.Gen, cmp.Extents, string(buf) == pending)
			if sparse {
				if cmp.Root.Gen <= oldGen || cmp.Extents == 0 || string(buf) != pending {
					t.Fatal("expected actual compaction of recovered working state", cmp, string(buf))
				}
			} else {
				if cmp.Root.Gen != oldGen || cmp.Extents != 0 || string(buf) == pending {
					t.Fatal("unexpected no-op compaction behavior", cmp, string(buf))
				}
				d, e := s.VolumeOpenSession(v.Volume, 0, [16]byte{})
				ok(e)
				_, e = d.ReadAt(buf, off)
				ok(e)
				if string(buf) != pending {
					t.Fatal("flushed edits lost", buf)
				}
				ok(d.Close())
			}
			vr, e := s.Verify(true)
			ok(e)
			if !vr.OK() {
				t.Fatal(vr.Issues)
			}
		})
	}
}
