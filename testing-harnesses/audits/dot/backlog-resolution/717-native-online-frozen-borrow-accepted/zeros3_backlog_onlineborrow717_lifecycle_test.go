package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type borrow717Pub struct {
	root *VolumeRoot
	seq  uint64
	err  error
}

func borrow717ExactSession(t *testing.T, d *VolumeSession, want []byte) {
	t.Helper()
	p := make([]byte, 64<<10)
	for off := 0; off < len(want); off += len(p) {
		n, e := d.ReadAt(p[:min(len(p), len(want)-off)], int64(off))
		if e != nil || !bytes.Equal(p[:n], want[off:off+n]) || n != min(len(p), len(want)-off) {
			t.Fatal("online exact", off, n, e)
		}
	}
}
func TestBacklogOnlineBorrowRoutes717(t *testing.T) {
	origPack, origSeg := volPackBytes, smallObjectSegments
	defer func() { volPackBytes, smallObjectSegments = origPack, origSeg }()
	for _, mode := range []string{"pack", "segment", "loose"} {
		t.Run(mode, func(t *testing.T) {
			volPackBytes, smallObjectSegments = origPack, true
			if mode != "pack" {
				volPackBytes = 1 << 60
			}
			if mode == "loose" {
				smallObjectSegments = false
			}
			var armed atomic.Bool
			entered := make(chan bool, 1)
			release := make(chan struct{})
			var once sync.Once
			var d *VolumeSession
			testHook = func(point string) {
				if point == hookVolumeBlocksStored && armed.CompareAndSwap(true, false) {
					entered <- d.w.frozenBorrow
					<-release
				}
			}
			defer func() { testHook = nil }()
			s, e := OpenStore(filepath.Join(t.TempDir(), "store"))
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			k := s.newVolSink(8<<20, &VolumeCommitStats{})
			if (mode == "pack") != (k.pack != nil) || (mode == "loose") != (k.loose != nil) || (mode == "segment") != (k.pack == nil && k.loose == nil) {
				t.Fatal("native sink route", mode)
			}
			k.abort()
			const size = 16 << 20
			v, e := s.VolumeCreate(size, VolumeGeometry{Block: 4096})
			if e != nil {
				t.Fatal(e)
			}
			d, e = s.VolumeOpenSession(v.Volume, v.Gen, [16]byte{7, 1, 7})
			if e != nil {
				t.Fatal(e)
			}
			defer d.Close()
			defer once.Do(func() { close(release) })
			want := make([]byte, size)
			payload := bytes.Repeat([]byte("native frozen owned buffer"), (8<<20)/len("native frozen owned buffer")+1)[:8<<20]
			copy(want, payload)
			if n, e := d.WriteAt(payload, 0); e != nil || n != len(payload) {
				t.Fatal(n, e)
			}
			clear(payload) // Caller may reuse its bytes after ACK.
			armed.Store(true)
			done := make(chan borrow717Pub, 1)
			go func() { r, seq, e := d.Publish(); done <- borrow717Pub{r, seq, e} }()
			select {
			case used := <-entered:
				if !used {
					t.Fatal("frozen loan not exercised")
				}
			case p := <-done:
				t.Fatal("checkpoint returned before hook", p.err)
			case <-time.After(30 * time.Second):
				t.Fatal("no checkpoint hook")
			}
			borrow717ExactSession(t, d, want)
			frozenWant := bytes.Clone(want)
			edit := bytes.Repeat([]byte{0x71}, 4096)
			if n, e := d.WriteAt(edit, 0); e != nil || n != len(edit) {
				t.Fatal(n, e)
			}
			copy(want, edit)
			borrow717ExactSession(t, d, want) // active overlay wins while old frozen source still visible
			once.Do(func() { close(release) })
			var p borrow717Pub
			select {
			case p = <-done:
			case <-time.After(30 * time.Second):
				t.Fatal("publish did not finish")
			}
			if p.err != nil {
				t.Fatal(p.err)
			}
			// The checkpoint writer must not retain/recycle the session-owned block buffers.
			d.w.mu.Lock()
			bad := d.w.frozenBorrow || len(d.w.dirty) != 0 || len(d.w.free) != 0
			d.w.mu.Unlock()
			if bad {
				t.Fatal("borrowed buffer escaped frozen transaction")
			}
			rd, e := s.VolumeOpenReader(v.Volume, p.root.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer rd.Close()
			volume713Check(t, rd, frozenWant)
			final, _, e := d.Publish()
			if e != nil {
				t.Fatal(e)
			}
			r2, e := s.VolumeOpenReader(v.Volume, final.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer r2.Close()
			volume713Check(t, r2, want)
			// Mixed hole and data fallback is still exact and must not affect older roots.
			if e = d.Discard(1<<20, 4096); e != nil {
				t.Fatal(e)
			}
			clear(want[1<<20 : (1<<20)+4096])
			if n, e := d.WriteAt(edit, 2<<20); e != nil || n != len(edit) {
				t.Fatal(n, e)
			}
			copy(want[2<<20:], edit)
			last, _, e := d.Publish()
			if e != nil {
				t.Fatal(e)
			}
			r3, e := s.VolumeOpenReader(v.Volume, last.Gen)
			if e != nil {
				t.Fatal(e)
			}
			volume713Check(t, r3, want)
			r3.Close()
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(v, e)
			}
			t.Logf("route %s exact frozen and next active generation, no writer recycle", mode)
		})
	}
}
func borrow717CutBody() []byte {
	return bytes.Repeat([]byte("durable frozen layer bytes and exact replay"), (2<<20)/len("durable frozen layer bytes and exact replay")+1)[:2<<20]
}
func TestBacklogOnlineBorrowCutChild717(t *testing.T) {
	point := os.Getenv("ZEROS3_BACKLOG_717_CUT")
	if point == "" {
		t.Skip("owned subprocess only")
	}
	s, e := OpenStore(os.Getenv("ZEROS3_BACKLOG_717_CUT_DIR"))
	if e != nil {
		t.Fatal(e)
	}
	id := os.Getenv("ZEROS3_BACKLOG_717_CUT_VOL")
	d, e := s.VolumeOpenSession(id, 0, [16]byte{7, 1, 8})
	if e != nil {
		t.Fatal(e)
	}
	body := borrow717CutBody()
	if n, e := d.WriteAt(body, 0); e != nil || n != len(body) {
		t.Fatal(n, e)
	}
	if e = d.Flush(); e != nil {
		t.Fatal(e)
	} // 2MiB < direct checkpoint threshold; synced native log.
	testHook = func(p string) {
		if p == point {
			if point == hookVolumeBlocksStored && !d.w.frozenBorrow {
				os.Exit(74)
			}
			os.Exit(73)
		}
	}
	_, _, e = d.Publish()
	t.Fatal("did not reach requested process cut", point, e)
}
func TestBacklogOnlineBorrowCuts717(t *testing.T) {
	for _, point := range []string{hookVolumeLogCreated, hookVolumeBlocksStored, hookVolumeRootStaged, hookVolumeRootRenamed} {
		t.Run(point, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "store")
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			v, e := s.VolumeCreate(8<<20, VolumeGeometry{Block: 4096})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			exe, e := os.Executable()
			if e != nil {
				t.Fatal(e)
			}
			cmd := exec.Command(exe, "-test.run", "^TestBacklogOnlineBorrowCutChild717$", "-test.v")
			cmd.Env = append(os.Environ(), "ZEROS3_BACKLOG_717_CUT="+point, "ZEROS3_BACKLOG_717_CUT_DIR="+dir, "ZEROS3_BACKLOG_717_CUT_VOL="+v.Volume)
			text, e := cmd.CombinedOutput()
			ee, ok := e.(*exec.ExitError)
			if !ok || ee.ExitCode() != 73 {
				t.Fatal("expected owned cut", point, e, string(text))
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			d, e := s.VolumeOpenSession(v.Volume, 0, [16]byte{7, 1, 9})
			if e != nil {
				t.Fatal(e)
			}
			defer d.Close()
			expected := make([]byte, 8<<20)
			copy(expected, borrow717CutBody())
			borrow717ExactSession(t, d, expected)
			p, _, e := d.Publish()
			if e != nil {
				t.Fatal(e)
			}
			r, e := s.VolumeOpenReader(v.Volume, p.Gen)
			if e != nil {
				t.Fatal(e)
			}
			volume713Check(t, r, expected)
			r.Close()
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(v, e)
			}
			t.Logf("process cut %s recovered exact previously flushed generation", point)
		})
	}
}
