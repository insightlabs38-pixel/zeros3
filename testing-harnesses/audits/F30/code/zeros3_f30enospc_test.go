//go:build f30lab

package main

// F30 lab: disk-full (ENOSPC) injection at the segment write seam.
//
// For each target the workload runs on a fresh store; after a warm-up the
// segment write seam starts returning ENOSPC on its k-th call and keeps
// failing (a full disk). Frozen criteria (code/FROZEN.md, E1-E4):
//   E1 the failure is reported to the caller of flush/sync (never swallowed);
//   E2 after the seam is restored and the store reopened, the visible state is
//      an oracle state in {lastAck, lastAck+1}, reachability is clean and the
//      file system fsck is clean;
//   E3 the reopened store accepts the rest of the workload (block: the final
//      state equals the oracle replay; fs: a create+sync succeeds and fscks);
//   E4 while the disk is still full, a second flush/sync on the same handle
//      fails too (no silent success after a failed commit).

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"testing"
)

type enospcResult struct {
	Target      string `json:"target"`
	Pub         string `json:"pub"`
	K           int    `json:"k"`
	Armed       bool   `json:"armed_hit"`
	Surfaced    bool   `json:"e1_surfaced"`
	SecondFails bool   `json:"e4_second_fails"`
	LastAck     int    `json:"last_ack"`
	Matched     int    `json:"matched"`
	ReachOK     bool   `json:"reach_ok"`
	Continued   bool   `json:"e3_continued"`
	OK          bool   `json:"ok"`
	Detail      string `json:"detail,omitempty"`
}

func TestF30ENOSPC(t *testing.T) {
	if os.Getenv("F30_ENOSPC") == "" {
		t.Skip("set F30_ENOSPC=dev|confirm")
	}
	ks, seed, armAt := []int{1, 2, 3, 5, 8}, uint64(7), 120
	if os.Getenv("F30_ENOSPC") == "confirm" {
		ks, seed, armAt = []int{1, 4, 7, 11}, 1007, 200
	}
	targets := []string{"blk-tree", "blk-log", "fs-root", "fs-part"}
	bad := 0
	for _, pub := range []string{"txn", "split"} {
		for _, tg := range targets {
			for _, k := range ks {
				r := runENOSPC(t, pub, tg, k, seed, armAt)
				appendRaw(t, "enospc.jsonl", r)
				t.Logf("%s %s k=%d hit=%v e1=%v e4=%v ack=%d matched=%d reach=%v e3=%v ok=%v %s",
					pub, tg, k, r.Armed, r.Surfaced, r.SecondFails, r.LastAck, r.Matched, r.ReachOK, r.Continued, r.OK, r.Detail)
				if !r.OK {
					bad++
				}
			}
		}
	}
	if bad > 0 {
		t.Errorf("%d ENOSPC cases failed a frozen criterion", bad)
	}
}

func runENOSPC(t *testing.T, pub, target string, k int, seed uint64, armAt int) (r enospcResult) {
	r = enospcResult{Target: target, Pub: pub, K: k, Matched: -1}
	t.Setenv("ZEROS3_PUBLICATION", pub)
	dir := t.TempDir()
	s, x := labOpen(t, dir, true)
	orig := segWriteAt
	defer func() { segWriteAt = orig }()
	calls, failing := 0, false
	segWriteAt = func(f *os.File, b []byte, off int64) (int, error) {
		if failing {
			calls++
			if calls >= k {
				r.Armed = true
				// a short write followed by ENOSPC, as a full file system does
				n := len(b) / 2
				if n > 0 {
					f.WriteAt(b[:n], off)
				}
				return n, syscall.ENOSPC
			}
		}
		return orig(f, b, off)
	}
	sp := crashSpec{Kind: "block", Profile: "churn", Seed: seed, Ops: 400, Page: 4096, Fan: 64}
	if strings.HasPrefix(target, "fs") {
		sp = crashSpec{Kind: "fs", Seed: seed, Ops: 400, Page: 4096, Fan: 64, Part: target == "fs-part"}
	}
	if target == "blk-log" {
		sp.Mode = xdModeLog
	}
	if sp.Kind == "block" {
		ops := crashBlockOps(sp)
		pol := xdPolicy{mode: sp.Mode, sealBytes: 64 << 10, directMin: sp.Page}
		v, err := createVolume(x, "vol", crashCap, xmParams{sp.Page, sp.Fan}, pol)
		if err != nil {
			t.Fatal(err)
		}
		ackOp := []int{-1} // op index of each acknowledged state
		failIdx := -1
		for i, o := range ops {
			if i == armAt {
				failing = true
			}
			switch o.Kind {
			case 'W':
				err = v.Write(bdata(o.Seed, o.Off, o.N), o.Off, o.FUA)
			case 'Z':
				err = v.WriteZeroes(o.Off, o.N, o.FUA)
			case 'T':
				err = v.Trim(o.Off, o.N)
			case 'F':
				err = v.Flush()
			}
			if err != nil {
				failIdx = i
				r.Surfaced = true
				break
			}
			if o.Kind == 'F' || o.FUA {
				ackOp = append(ackOp, i)
			}
		}
		r.LastAck = len(ackOp) - 1
		if !r.Armed {
			r.Detail = "seam never failed"
			return
		}
		if failIdx < 0 {
			r.Detail = "E1: failure not surfaced"
			return
		}
		// E4: still full, a second flush on the same handle must fail
		v.Write(bdata(99, 0, 4096), 0, false)
		r.SecondFails = v.Flush() != nil
		failing = false
		s.Close()
		// states: replay of ops up to each ack
		state := func(upto int) *bmodel {
			m := newBModel(crashCap, uint64(sp.Page))
			for _, o := range ops[:upto+1] {
				m.apply(o)
			}
			return m
		}
		s2, x2 := labOpen(t, dir, true)
		defer s2.Close()
		v2, err := openVolume(x2, "vol", pol)
		if err != nil {
			r.Detail = "E2: open volume: " + err.Error()
			return
		}
		got, err := volumeDigest(v2, crashCap)
		if err != nil {
			r.Detail = "E2: read: " + err.Error()
			return
		}
		var m *bmodel
		if got == state(ackOp[r.LastAck]).digest() {
			r.Matched, m = r.LastAck, state(ackOp[r.LastAck])
		} else if failIdx >= 0 && got == state(failIdx).digest() {
			r.Matched, m = r.LastAck+1, state(failIdx)
		} else {
			r.Detail = "E2: state matches neither last ack nor the failed flush"
			return
		}
		rr, err := s2.reachabilityScan(false, nil)
		r.ReachOK = err == nil && rr.OK()
		// E3: continue the workload after the failed op
		for _, o := range ops[failIdx+1:] {
			m.apply(o)
			switch o.Kind {
			case 'W':
				err = v2.Write(bdata(o.Seed, o.Off, o.N), o.Off, o.FUA)
			case 'Z':
				err = v2.WriteZeroes(o.Off, o.N, o.FUA)
			case 'T':
				err = v2.Trim(o.Off, o.N)
			case 'F':
				err = v2.Flush()
			}
			if err != nil {
				r.Detail = "E3: " + err.Error()
				return
			}
		}
		if err := v2.Flush(); err != nil {
			r.Detail = "E3: " + err.Error()
			return
		}
		got, err = volumeDigest(v2, crashCap)
		r.Continued = err == nil && got == m.digest()
	} else {
		ops := crashFSOps(sp)
		o := xfsOpts{page: xmParams{sp.Page, sp.Fan}, maxNode: 4096, partitioned: sp.Part}
		f, err := mkfs(x, "fs", o)
		if err != nil {
			t.Fatal(err)
		}
		m := newFSModel()
		states := []string{m.dump()}
		slots := map[int]int{}
		failed := false
		for i, op := range ops {
			if i == armAt {
				failing = true
			}
			e1 := m.apply(op, nil)
			e2 := applyFS(f, slots, op)
			if isSync(op) && e1 == nil {
				states = append(states, m.dump())
				if e2 != nil {
					failed = true
					r.Surfaced = true
					break
				}
				r.LastAck = len(states) - 1
				continue
			}
			if errClass(e1) != errClass(e2) {
				if failing && r.Armed {
					// a non-sync op may fail once the disk is full; treat as surfaced
					failed, r.Surfaced = true, true
					break
				}
				r.Detail = fmt.Sprintf("semantic divergence at op %d: %s vs %s", i, errClass(e1), errClass(e2))
				return
			}
		}
		if !r.Armed {
			r.Detail = "seam never failed"
			return
		}
		if !failed {
			r.Detail = "E1: failure not surfaced"
			return
		}
		f.Mkdir("/enospc-probe", 0o755)
		r.SecondFails = f.Sync() != nil
		failing = false
		s.Close()
		s2, x2 := labOpen(t, dir, true)
		defer s2.Close()
		f2, err := mount(x2, "fs", o)
		if err != nil {
			r.Detail = "E2: mount: " + err.Error()
			return
		}
		got, err := dumpFS(f2)
		if err != nil {
			r.Detail = "E2: dump: " + err.Error()
			return
		}
		for _, i := range []int{r.LastAck, r.LastAck + 1} {
			if i < len(states) && states[i] == got {
				r.Matched = i
			}
		}
		if r.Matched < 0 {
			r.Detail = "E2: state matches neither last ack nor the failed sync"
			return
		}
		if err := f2.fsck(); err != nil {
			r.Detail = "E2: fsck: " + err.Error()
			return
		}
		rr, err := s2.reachabilityScan(false, nil)
		r.ReachOK = err == nil && rr.OK()
		fd, err := f2.Create("/after-enospc", 0o644, true, false)
		if err == nil {
			err = f2.Write(fd, []byte("ok"), 0)
		}
		if err == nil {
			err = f2.Sync()
		}
		if err == nil {
			err = f2.fsck()
		}
		r.Continued = err == nil
		if err != nil {
			r.Detail = "E3: " + err.Error()
		}
	}
	r.OK = r.Surfaced && r.SecondFails && r.Matched >= 0 && r.ReachOK && r.Continued
	return
}
