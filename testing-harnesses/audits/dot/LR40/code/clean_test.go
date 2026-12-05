package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func lr40Select(t *testing.T, root, mode string, list []lr40Frame, p *lr40Lookup) map[lr40Key]bool {
	live := map[lr40Key]bool{}
	switch mode {
	case "bounded":
		for _, op := range []string{"hit", "touch"} {
			for _, k := range lr40Events(t, root, "bounded", op) {
				if _, ok := p.span(k); ok {
					live[k] = true
				}
			}
		}
	case "shift":
		for _, x := range list {
			if binary.BigEndian.Uint64(x.key[:8])%4 == 0 {
				live[x.key] = true
			}
		}
	case "region":
		for _, x := range list[:len(list)/4] {
			live[x.key] = true
		}
	case "sparse":
		smallest := map[uint32]lr40Range{}
		for _, r := range p.index {
			if x, ok := smallest[r.at.pack]; !ok || r.at.n < x.at.n {
				smallest[r.at.pack] = r
			}
		}
		for _, x := range smallest {
			live[x.key] = true
		}
	default:
		t.Fatal("unknown retention slice", mode)
	}
	if len(live) == 0 || len(live) == len(list) {
		t.Fatal("nonmeaningful retention slice", mode, len(live))
	}
	return live
}
func TestLR40CleanNative(t *testing.T) {
	base := os.Getenv("LR40_CAPTURE")
	if base == "" {
		t.Skip("native frame corpus required")
	}
	for _, family := range []string{"df32", "text-wide", "ladder-wide", "group-true"} {
		for _, kind := range []string{"native", "kind"} {
			src := filepath.Join(base, family)
			list := lr40Order(t, src, kind)
			for _, mode := range []string{"bounded", "shift", "region", "sparse"} {
				t.Run(family+"/"+kind+"/"+mode, func(t *testing.T) {
					parent := t.TempDir()
					dir := filepath.Join(parent, "original")
					lr40Must(t, lr40Build(dir, list, 256<<10))
					p, e := lr40Open(dir, false, false)
					lr40Must(t, e)
					live := lr40Select(t, src, mode, list, p)
					side := filepath.Join(parent, "retained")
					lr40Must(t, lr40WriteMask(side, p, live))
					p.close()
					stat, e := os.Stat(side)
					lr40Must(t, e)
					maskAlloc := stat.Sys().(*syscall.Stat_t).Blocks * 512
					for _, path := range p.dirFiles {
						x, e := os.OpenFile(path, os.O_RDWR, 0)
						lr40Must(t, e)
						lr40Must(t, x.Sync())
						lr40Must(t, x.Close())
					}
					before, e := lr40Usage(dir)
					lr40Must(t, e)
					ret := make([]lr40Frame, 0, len(live))
					var liveBytes int64
					for _, x := range list {
						if live[x.key] {
							ret = append(ret, x)
							liveBytes += int64(len(x.body))
						}
					}
					compact := filepath.Join(parent, "compacted")
					lr40Must(t, lr40Build(compact, ret, 256<<10))
					compactStat, e := lr40Usage(compact)
					lr40Must(t, e)
					q, e := lr40Open(compact, false, true)
					lr40Must(t, e)
					defer q.close()
					for _, x := range ret {
						got, e := q.get(x.key)
						lr40Must(t, e)
						if !bytes.Equal(got, x.body) {
							t.Fatal("compaction changed data")
						}
					}
					st, e := lr40Punch(dir, side)
					if errors.Is(e, syscall.EOPNOTSUPP) || errors.Is(e, syscall.ENOSYS) {
						t.Skipf("filesystem punching unsupported: %v", e)
					}
					lr40Must(t, e)
					after, e := lr40Usage(dir)
					lr40Must(t, e)
					v, e := lr40OpenLive(dir, side)
					lr40Must(t, e)
					defer v.pack.close()
					for _, x := range list {
						got, e := v.get(x.key)
						if live[x.key] {
							lr40Must(t, e)
							if !bytes.Equal(got, x.body) {
								t.Fatal("hole crossed a live frame")
							}
						} else if !os.IsNotExist(e) {
							t.Fatal("dead key did not miss", e)
						}
					}
					if after.logical != before.logical || after.files != before.files || after.allocated > before.allocated {
						t.Fatal("hole footprint invalid", before, after)
					}
					t.Logf("LR40CLEAN family=%s group=%s policy=%s entries=%d live=%d live_frame_B=%d initial_B=%d punch_B=%d punch_runs=%d after_B=%d stock_charge_B=%d mask_B=%d compact_B=%d compact_write_B=%d compact_peak_B=%d", family, kind, mode, len(list), len(live), liveBytes, before.allocated, st.requested, st.runs, after.allocated, after.charged, maskAlloc, compactStat.allocated, compactStat.logical, before.allocated+compactStat.allocated)
				})
			}
		}
	}
}
func TestLR40MaskBound(t *testing.T) {
	root := filepath.Join(t.TempDir(), "packs")
	i, j := lr40Fake("a", 256), lr40Fake("b", 4096)
	lr40Must(t, lr40Build(root, []lr40Frame{i, j}, 64<<10))
	p, e := lr40Open(root, false, false)
	lr40Must(t, e)
	defer p.close()
	path := filepath.Join(t.TempDir(), "mask")
	lr40Must(t, lr40WriteMask(path, p, map[lr40Key]bool{i.key: true}))
	v, e := lr40OpenLive(root, path)
	lr40Must(t, e)
	v.pack.close()
	other := filepath.Join(t.TempDir(), "other")
	lr40Must(t, lr40Build(other, []lr40Frame{j, i}, 64<<10))
	if v, e = lr40OpenLive(other, path); e == nil {
		v.pack.close()
		t.Fatal("stale layout mask attached to a different placement")
	}
	// The mask's own logical count and checksum are part of the authority
	// to reject an entry, even though the underlying cache is disposable.
	b, e := os.ReadFile(path)
	lr40Must(t, e)
	b[48] ^= 1
	lr40Must(t, os.WriteFile(path, b, 0600))
	if v, e = lr40OpenLive(root, path); e == nil {
		v.pack.close()
		t.Fatal("damaged mask was accepted")
	}
}
