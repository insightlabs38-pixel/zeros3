package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func lr813Encode(es []agEnt, arm int) []byte {
	if arm == 0 {
		return agSealPayload(es)
	}
	b := binary.AppendUvarint(nil, uint64(len(es)))
	start := len(b)
	n := (len(es) + 7) / 8
	if arm >= 2 {
		b = append(b, make([]byte, n)...)
	}
	if arm == 3 {
		b = append(b, make([]byte, n)...)
	}
	prev := int64(agHeaderLen)
	for i, e := range es {
		if e.loc.off < prev {
			panic("nonmonotone native seal input")
		}
		delta := uint64(e.loc.off - prev)
		kind := e.loc.kind
		if arm < 2 {
			b = append(b, kind)
		} else if kind == agTombFrame {
			b[start+i/8] |= 1 << uint(i%8)
		}
		b = append(b, e.sha[:]...)
		if arm != 3 || delta != 0 {
			if arm == 3 {
				b[start+n+i/8] |= 1 << uint(i%8)
			}
			b = binary.AppendUvarint(b, delta)
		}
		b = binary.AppendUvarint(b, uint64(e.loc.n))
		prev = e.loc.off + e.loc.n
	}
	return b
}

func lr813Decode(raw []byte, seq uint64, arm int) ([]agEnt, bool) {
	cnt, k := binary.Uvarint(raw)
	if k <= 0 {
		return nil, false
	}
	raw = raw[k:]
	n := (int(cnt) + 7) / 8
	var kinds, gaps []byte
	if arm >= 2 {
		if len(raw) < n {
			return nil, false
		}
		kinds = raw[:n]
		raw = raw[n:]
	}
	if arm == 3 {
		if len(raw) < n {
			return nil, false
		}
		gaps = raw[:n]
		raw = raw[n:]
	}
	out := make([]agEnt, 0, int(cnt))
	prev := int64(agHeaderLen)
	for i := 0; i < int(cnt); i++ {
		if arm < 2 && len(raw) < 33 || len(raw) < 32 {
			return nil, false
		}
		kind := byte(agRecordFrame)
		if arm < 2 {
			kind = raw[0]
			raw = raw[1:]
		} else if kinds[i/8]&(1<<uint(i%8)) != 0 {
			kind = agTombFrame
		}
		e := agEnt{loc: agLoc{seq: seq, kind: kind}}
		copy(e.sha[:], raw[:32])
		raw = raw[32:]
		off := uint64(0)
		if arm != 3 || gaps[i/8]&(1<<uint(i%8)) != 0 {
			u, l := binary.Uvarint(raw)
			if l <= 0 {
				return nil, false
			}
			off = u
			raw = raw[l:]
		}
		ln, l := binary.Uvarint(raw)
		if l <= 0 {
			return nil, false
		}
		raw = raw[l:]
		e.loc.off, e.loc.n = int64(off), int64(ln)
		if arm != 0 {
			e.loc.off += prev
		}
		if e.loc.off < prev || e.loc.n < agFrameOver {
			return nil, false
		}
		prev = e.loc.off + e.loc.n
		out = append(out, e)
	}
	return out, len(raw) == 0
}

func TestLR813ExactAuthoritySealModel(t *testing.T) {
	root := filepath.Join("..", "..", "ma2885", "tmp", "native-authority-groups")
	ls, e := os.ReadDir(root)
	mustOK(t, e)
	shadow, e := os.MkdirTemp(filepath.Join("..", "tmp"), "seal-model-ext4.")
	mustOK(t, e)
	defer os.RemoveAll(shadow)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(shadow, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("ext4 was required", fs.Type)
	}
	type sample struct {
		native []byte
		raw    [4][]byte
		seq    uint64
	}
	var samples []sample
	var disk [4]int64
	for _, f := range ls {
		id, ok := strings.CutSuffix(f.Name(), agSuffix)
		if !ok || f.IsDir() {
			continue
		}
		seq, e := strconv.ParseUint(id, 16, 64)
		mustOK(t, e)
		g, e := agOpenGroup(filepath.Join(root, f.Name()), seq)
		mustOK(t, e)
		st, e := g.f.Stat()
		mustOK(t, e)
		physical := st.Sys().(*syscall.Stat_t).Blocks * 512
		disk[0] += physical
		if !g.sealed {
			for a := 1; a < 4; a++ {
				disk[a] += physical
			}
			mustOK(t, g.f.Close())
			continue
		}
		var trailer [agTrailerLen]byte
		_, e = g.f.ReadAt(trailer[:], g.size-agTrailerLen)
		mustOK(t, e)
		at := int64(binary.LittleEndian.Uint64(trailer[:]))
		v := sample{native: agSealPayload(g.ents), seq: seq}
		for a := range 4 {
			v.raw[a] = lr813Encode(g.ents, a)
			decoded, ok := lr813Decode(v.raw[a], seq, a)
			if !ok || !bytes.Equal(v.native, agSealPayload(decoded)) {
				t.Fatal("seal metadata was not reconstructed exactly", a, seq)
			}
			if a == 0 {
				continue
			}
			w, e := os.CreateTemp(shadow, "model.")
			mustOK(t, e)
			n, e := io.Copy(w, io.NewSectionReader(g.f, 0, at))
			mustOK(t, e)
			if n != at {
				t.Fatal("body copy changed")
			}
			m, e := w.Write(v.raw[a])
			mustOK(t, e)
			if m != len(v.raw[a]) {
				t.Fatal("short model write")
			}
			// Model charges the original frame and trailer sizes; no valid native magic.
			_, e = w.Write(make([]byte, agFrameOver+agTrailerLen))
			mustOK(t, e)
			mustOK(t, w.Sync())
			stat, e := w.Stat()
			mustOK(t, e)
			disk[a] += stat.Sys().(*syscall.Stat_t).Blocks * 512
			mustOK(t, w.Close())
		}
		samples = append(samples, v)
		mustOK(t, g.f.Close())
	}
	if len(samples) < 2 {
		t.Fatal("missing sealed group fixture")
	}
	t.Logf("LR813 blocks stock=%d gap=%d bitmap=%d zero=%d sealed_groups=%d", disk[0], disk[1], disk[2], disk[3], len(samples))
	for pair := range 7 {
		for order := range 4 {
			arm := (pair + order) % 4
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			c, w := df72CPU(), time.Now()
			var count int
			for range 48 {
				for _, s := range samples {
					v, ok := lr813Decode(s.raw[arm], s.seq, arm)
					if !ok {
						t.Fatal("timed decode error")
					}
					count += len(v)
				}
			}
			cpu, wall := df72CPU()-c, time.Since(w)
			runtime.ReadMemStats(&z)
			t.Logf("LR813 lane=ext4 pair=%d arm=%s cpu=%d wall=%d alloc=%d mallocs=%d entries=%d", pair, []string{"stock", "gap", "bitmap", "zero"}[arm], cpu.Nanoseconds(), wall.Nanoseconds(), z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs, count)
		}
	}
}
