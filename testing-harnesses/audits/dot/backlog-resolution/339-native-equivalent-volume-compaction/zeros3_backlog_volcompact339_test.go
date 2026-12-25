package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

type vol339Fixture struct {
	dir, vol                       string
	gen, baseGen                   uint64
	base, want, baseStates, states []byte
	orig                           map[[32]byte]bool
}

func vol339Setup(t *testing.T) vol339Fixture {
	t.Helper()
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || len(raw) < 9<<20 {
		t.Fatal(e)
	}
	const size = 32 << 20
	const n = 8 << 20
	const block = 4096
	f := vol339Fixture{dir: t.TempDir(), base: make([]byte, size), baseStates: make([]byte, size/block), orig: map[[32]byte]bool{}}
	copy(f.base, raw[1<<20:9<<20])
	for i := 0; i < n/block; i++ {
		p := f.base[i*block : (i+1)*block]
		if volIsZero(p) {
			f.baseStates[i] = 1
		} else {
			f.baseStates[i] = 2
			f.orig[sha256.Sum256(p)] = true
		}
	}
	s, e := OpenStore(f.dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v, e := s.VolumeCreate(size, VolumeGeometry{})
	if e != nil {
		t.Fatal(e)
	}
	f.vol = v.Volume
	w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if x, e := w.WriteAt(f.base[:n], 0); e != nil || x != n {
		t.Fatal(x, e)
	}
	v, e = w.Commit()
	w.Close()
	if e != nil {
		t.Fatal(e)
	}
	f.baseGen = v.Gen
	w, e = s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	f.want = bytes.Clone(f.base)
	f.states = bytes.Clone(f.baseStates)
	order := make([]int, n/block)
	for i := range order {
		order[i] = i
	}
	r := rand.New(rand.NewPCG(338, 30))
	r.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	selected := slices.Clone(order[:len(order)*95/100])
	slices.Sort(selected)
	for lo := 0; lo < len(selected); {
		hi := lo + 1
		for hi < len(selected) && selected[hi] == selected[hi-1]+1 {
			hi++
		}
		a, z := selected[lo], selected[hi-1]+1
		if e = w.Discard(int64(a*block), int64((z-a)*block)); e != nil {
			t.Fatal(e)
		}
		clear(f.want[a*block : z*block])
		clear(f.states[a:z])
		lo = hi
	}
	v, e = w.Commit()
	w.Close()
	if e != nil || v.Rows == 0 {
		t.Fatal("fixture native retained overlay", e)
	}
	f.gen = v.Gen
	s335check(t, s, v.Volume, v.Gen, f.want, f.states)
	return f
}

func TestBacklogVolCompact339Native(t *testing.T) {
	f := vol339Setup(t)
	s, e := OpenStore(f.dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	old, e := s.VolumeRootAt(f.vol, f.gen)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.VolumeCompact(f.vol, f.baseGen); !errors.Is(e, errVolumeConflict) {
		t.Fatal("stale expect", e)
	}
	pinned, e := s.VolumeOpenReader(f.vol, f.gen)
	if e != nil {
		t.Fatal(e)
	}
	got, e := s.VolumeCompact(f.vol, f.gen)
	if e != nil || got.Gen != old.Gen+1 || got.Rows != 0 || got.Parent != old.commit || got.ParentGen != old.Gen {
		t.Fatal("equivalent child", e, got)
	}
	if x, e := s.VolumeCompact(f.vol, got.Gen); e != nil || x.Gen != got.Gen || x.commit != got.commit {
		t.Fatal("folded idempotent", e, x)
	}
	s335check(t, s, f.vol, got.Gen, f.want, f.states)
	s335check(t, s, f.vol, old.Gen, f.want, f.states)
	s335check(t, s, f.vol, f.baseGen, f.base, f.baseStates)
	if _, e = s.VolumeRetain(f.vol, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = s.VolumeRootAt(f.vol, old.Gen); e != nil {
		t.Fatal("pinned old generation gone", e)
	}
	p := make([]byte, 4096)
	if n, e := pinned.ReadAt(p, 0); e != nil || n != len(p) || !bytes.Equal(p, f.want[:len(p)]) {
		t.Fatal("pinned reader", e)
	}
	pinned.Close()
	if _, e = s.VolumeRetain(f.vol, 1); e != nil {
		t.Fatal(e)
	}
	if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	missing := 0
	for k := range f.orig {
		if _, e := s.casStat(k); e != nil {
			missing++
		}
	}
	if missing < 1900 {
		t.Fatal("expected physical masked old blocks retired", missing)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(f.dir)
	if e != nil {
		t.Fatal(e)
	}
	d := s335check(t, s, f.vol, got.Gen, f.want, f.states)
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
	_, _, packBytes := s.packTotals()
	t.Logf("original_data=%d physically_retired=%d compact_gen=%d exact_sha=%x actual_pack_bytes=%d", len(f.orig), missing, got.Gen, d, packBytes)
}
func TestBacklogVolCompact339Child(t *testing.T) {
	if os.Getenv("ZEROS3_VOL339_CHILD") != "1" {
		return
	}
	dir, id, expect, cut := os.Getenv("ZEROS3_VOL339_DIR"), os.Getenv("ZEROS3_VOL339_ID"), os.Getenv("ZEROS3_VOL339_EXPECT"), os.Getenv("ZEROS3_VOL339_CUT")
	if cut != "" {
		testHook = func(p string) {
			if p == cut {
				os.Exit(91)
			}
		}
	}
	runVolume([]string{"compact", "-store", dir, "-expect", expect, id})
}
func TestBacklogVolCompact339Cuts(t *testing.T) {
	for _, cut := range []string{"", hookVolumeBlocksStored, hookVolumeRootStaged, hookVolumeRootRenamed} {
		t.Run(fmt.Sprint(cut), func(t *testing.T) {
			f := vol339Setup(t)
			cmd := exec.Command(os.Args[0], "-test.run", "^TestBacklogVolCompact339Child$")
			cmd.Env = append(os.Environ(), "ZEROS3_VOL339_CHILD=1", "ZEROS3_VOL339_DIR="+f.dir, "ZEROS3_VOL339_ID="+f.vol, "ZEROS3_VOL339_EXPECT="+strconv.FormatUint(f.gen, 10), "ZEROS3_VOL339_CUT="+cut)
			out, e := cmd.CombinedOutput()
			if cut == "" {
				if e != nil {
					t.Fatal(string(out), e)
				}
			} else {
				var x *exec.ExitError
				if !errors.As(e, &x) || x.ExitCode() != 91 {
					t.Fatal("process did not exit at hook", cut, e, string(out))
				}
			}
			s, e := OpenStore(f.dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			head, e := s.VolumeRootAt(f.vol, 0)
			if e != nil {
				t.Fatal(e)
			}
			wantGen := f.gen
			if cut == "" || cut == hookVolumeRootRenamed {
				wantGen++
			}
			if head.Gen != wantGen {
				t.Fatal("recovered committed generation", cut, head.Gen, wantGen)
			}
			if wantGen > f.gen && head.Rows != 0 {
				t.Fatal("committed compact child retained overlay")
			}
			s335check(t, s, f.vol, head.Gen, f.want, f.states)
			s335check(t, s, f.vol, f.gen, f.want, f.states)
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
			t.Logf("process_cut=%q recovered_head=%d previous=%d", cut, head.Gen, f.gen)
		})
	}
}
