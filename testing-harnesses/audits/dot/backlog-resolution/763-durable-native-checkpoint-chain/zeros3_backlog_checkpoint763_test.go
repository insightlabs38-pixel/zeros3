package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

const frame763Header = 8 + 32 + 32 + 8*5

type head763 struct {
	Seq    uint64
	Frames []string
	Target string
}

func frame763(t *testing.T, prev, next cd390Gen, reset bool, seq uint64) []byte {
	t.Helper()
	var parent [32]byte
	var before cd390Rows
	if !reset {
		parent = sha256.Sum256(prev.raw)
		before = prev.rows
	}
	target := sha256.Sum256(next.raw)
	delta := cd390Delta(before, next.rows)
	dz, tz := cd390Zip(t, delta), cd390Zip(t, next.tail)
	b := append([]byte("ZREF763!"), parent[:]...)
	b = append(b, target[:]...)
	for _, n := range []uint64{seq, uint64(len(delta)), uint64(len(next.tail)), uint64(len(dz)), uint64(len(tz))} {
		b = binary.LittleEndian.AppendUint64(b, n)
	}
	b = append(b, dz...)
	b = append(b, tz...)
	return b
}
func unzip763(b []byte, n uint64) ([]byte, error) {
	// Prototype fixture bound only; not a proposed native checkpoint size limit.
	if n > 64<<20 {
		return nil, fmt.Errorf("reference fixture size")
	}
	r := flate.NewReader(bytes.NewReader(b))
	defer r.Close()
	out, e := io.ReadAll(io.LimitReader(r, int64(n)+1))
	if e != nil || uint64(len(out)) != n {
		return nil, fmt.Errorf("frame length %v", e)
	}
	return out, nil
}
func parse763(b []byte) (parent, target [32]byte, seq uint64, delta, tail []byte, e error) {
	if len(b) < frame763Header || string(b[:8]) != "ZREF763!" {
		e = fmt.Errorf("frame header")
		return
	}
	copy(parent[:], b[8:40])
	copy(target[:], b[40:72])
	seq = binary.LittleEndian.Uint64(b[72:80])
	d, t, x, y := binary.LittleEndian.Uint64(b[80:88]), binary.LittleEndian.Uint64(b[88:96]), binary.LittleEndian.Uint64(b[96:104]), binary.LittleEndian.Uint64(b[104:112])
	b = b[frame763Header:]
	if x > uint64(len(b)) || y != uint64(len(b))-x {
		e = fmt.Errorf("frame length")
		return
	}
	delta, e = unzip763(b[:x], d)
	if e != nil {
		return
	}
	tail, e = unzip763(b[x:], t)
	return
}
func apply763(state *cd390Rows, b []byte) error {
	num := func() (uint64, error) {
		x, n := binary.Uvarint(b)
		if n <= 0 {
			return 0, fmt.Errorf("delta number")
		}
		var s [10]byte
		if binary.PutUvarint(s[:], x) != n {
			return 0, fmt.Errorf("noncanonical")
		}
		b = b[n:]
		return x, nil
	}
	take := func(n uint64) ([]byte, error) {
		if n > uint64(len(b)) {
			return nil, fmt.Errorf("short delta")
		}
		p := b[:n]
		b = b[n:]
		return p, nil
	}
	for j := range state {
		if state[j] == nil {
			state[j] = map[string][]byte{}
		}
		count, e := num()
		if e != nil || count > uint64(len(b)) {
			return fmt.Errorf("delta count")
		}
		var last string
		for k := uint64(0); k < count; k++ {
			n, e := num()
			if e != nil {
				return e
			}
			key, e := take(n)
			if e != nil {
				return e
			}
			s := string(key)
			if k > 0 && s <= last {
				return fmt.Errorf("delta order")
			}
			last = s
			sz, e := num()
			if e != nil {
				return e
			}
			if sz == 0 {
				delete(state[j], s)
			} else {
				p, e := take(sz - 1)
				if e != nil {
					return e
				}
				state[j][s] = bytes.Clone(p)
			}
		}
	}
	if len(b) != 0 {
		return fmt.Errorf("delta trailing bytes")
	}
	return nil
}
func write763(dir, prefix string, b []byte) (string, error) {
	f, e := os.CreateTemp(dir, prefix)
	if e != nil {
		return "", e
	}
	ok := false
	defer func() {
		if !ok {
			os.Remove(f.Name())
		}
	}()
	n, e := f.Write(b)
	if e == nil && n != len(b) {
		e = io.ErrShortWrite
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return "", e
	}
	ok = true
	return f.Name(), nil
}
func publish763(dir string, frame []byte, h head763, cut int) error {
	d := sha256.Sum256(frame)
	id := hex.EncodeToString(d[:])
	if len(h.Frames) == 0 || h.Frames[len(h.Frames)-1] != id {
		return fmt.Errorf("head/frame mismatch")
	}
	stage, e := write763(dir, "frame-", frame)
	if e != nil {
		return e
	}
	defer os.Remove(stage)
	fp := filepath.Join(dir, id+".frame")
	if old, e := os.ReadFile(fp); e == nil {
		if !bytes.Equal(old, frame) {
			return fmt.Errorf("immutable collision")
		}
	} else if os.IsNotExist(e) {
		if e = os.Rename(stage, fp); e != nil {
			return e
		}
	} else {
		return e
	}
	if e = syncDir(dir); e != nil {
		return e
	}
	if cut == 1 {
		os.Exit(93)
	}
	raw, e := json.Marshal(h)
	if e != nil {
		return e
	}
	ht, e := write763(dir, "head-", raw)
	if e != nil {
		return e
	}
	defer os.Remove(ht)
	if cut == 2 {
		os.Exit(93)
	}
	if e = os.Rename(ht, filepath.Join(dir, "HEAD")); e != nil {
		return e
	}
	if cut == 3 {
		os.Exit(93)
	}
	return syncDir(dir)
}
func restore763(t *testing.T, dir string) (head763, []byte, error) {
	t.Helper()
	var h head763
	raw, e := os.ReadFile(filepath.Join(dir, "HEAD"))
	if e != nil {
		return h, nil, e
	}
	if e = json.Unmarshal(raw, &h); e != nil || len(h.Frames) == 0 || len(h.Frames) > 4 {
		return h, nil, fmt.Errorf("reference head")
	}
	var state cd390Rows
	var last [32]byte
	var lastSeq uint64
	var rebuilt []byte
	for j, id := range h.Frames {
		v, e := hex.DecodeString(id)
		if e != nil || len(v) != 32 {
			return h, nil, fmt.Errorf("frame name")
		}
		b, e := os.ReadFile(filepath.Join(dir, id+".frame"))
		if e != nil {
			return h, nil, e
		}
		if sha256.Sum256(b) != [32]byte(v) {
			return h, nil, fmt.Errorf("frame digest")
		}
		parent, target, seq, delta, tail, e := parse763(b)
		if e != nil {
			return h, nil, e
		}
		if parent != last || (j > 0 && seq != lastSeq+1) {
			return h, nil, fmt.Errorf("frame chain")
		}
		if e = apply763(&state, delta); e != nil {
			return h, nil, e
		}
		rebuilt = cd390Rebuild(t, state, tail)
		if sha256.Sum256(rebuilt) != target {
			return h, nil, fmt.Errorf("native generation digest")
		}
		last, lastSeq = target, seq
	}
	if h.Target != hex.EncodeToString(last[:]) || h.Seq != lastSeq {
		return h, nil, fmt.Errorf("head target")
	}
	return h, rebuilt, nil
}
func TestBacklogCheckpointCut763(t *testing.T) {
	dir := os.Getenv("ZEROS3_CHECKPOINT_763_CUT_DIR")
	if dir == "" {
		t.Skip("child only")
	}
	b, e := os.ReadFile(os.Getenv("ZEROS3_CHECKPOINT_763_FRAME"))
	if e != nil {
		t.Fatal(e)
	}
	hraw, e := os.ReadFile(os.Getenv("ZEROS3_CHECKPOINT_763_HEAD"))
	if e != nil {
		t.Fatal(e)
	}
	var h head763
	if e = json.Unmarshal(hraw, &h); e != nil {
		t.Fatal(e)
	}
	cut := 0
	fmt.Sscanf(os.Getenv("ZEROS3_CHECKPOINT_763_CUT"), "%d", &cut)
	if e = publish763(dir, b, h, cut); e != nil {
		t.Fatal(e)
	}
}
func TestBacklogCheckpointChain763(t *testing.T) {
	scratch := os.Getenv("ZEROS3_BACKLOG_763_ROOT")
	ref, e := os.MkdirTemp(scratch, "checkpoint-chain763-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(ref)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.mu.Lock()
	s.ns.auto = false
	s.mu.Unlock()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 2048
	for j := 0; j < keys; j++ {
		if e = cd390Put(s, fmt.Sprintf("k/%06d", 2*j), []byte(fmt.Sprintf("native base %d", j%37))); e != nil {
			t.Fatal(e)
		}
	}
	var prev cd390Gen
	var head head763
	var total, full int64
	for epoch := 0; epoch < 8; epoch++ {
		if epoch > 0 {
			for j := 0; j < 24; j++ {
				k := (j*97 + epoch*13) % keys
				if e = cd390Put(s, fmt.Sprintf("k/%06d", 2*k), []byte(fmt.Sprintf("updated %d/%d", epoch, j))); e != nil {
					t.Fatal(e)
				}
			}
			if epoch >= 4 {
				for j := 0; j < 16; j++ {
					k := (j*113 + epoch*7) % keys
					if e = cd390Put(s, fmt.Sprintf("k/%06d", 2*k+1), []byte("insert")); e != nil {
						t.Fatal(e)
					}
				}
				for j := 0; j < 8; j++ {
					k := (j*131 + epoch*11) % keys
					if e = s.DeleteObject("b", fmt.Sprintf("k/%06d", 2*k)); e != nil {
						t.Fatal(e)
					}
				}
			}
		}
		g := cd390Capture(t, s)
		reset := epoch == 0 || len(head.Frames) == 4
		frame := frame763(t, prev, g, reset, uint64(epoch))
		id := sha256.Sum256(frame)
		target := sha256.Sum256(g.raw)
		next := head763{Seq: uint64(epoch), Target: hex.EncodeToString(target[:])}
		if !reset {
			next.Frames = append([]string(nil), head.Frames...)
		}
		next.Frames = append(next.Frames, hex.EncodeToString(id[:]))
		fraw := cd390Zip(t, g.raw)
		full += int64(len(fraw))
		hraw, _ := json.Marshal(next)
		total += int64(len(frame) + len(hraw))
		// Process cuts test old/new root visibility, not hardware power loss.
		if epoch == 2 || epoch == 4 {
			inputs := t.TempDir()
			fp, hp := filepath.Join(inputs, "frame"), filepath.Join(inputs, "head")
			if e = os.WriteFile(fp, frame, 0600); e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(hp, hraw, 0600); e != nil {
				t.Fatal(e)
			}
			for cut := 1; cut <= 3; cut++ {
				cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogCheckpointCut763$")
				cmd.Env = append(os.Environ(), "ZEROS3_CHECKPOINT_763_CUT_DIR="+ref, "ZEROS3_CHECKPOINT_763_FRAME="+fp, "ZEROS3_CHECKPOINT_763_HEAD="+hp, fmt.Sprintf("ZEROS3_CHECKPOINT_763_CUT=%d", cut))
				out, e := cmd.CombinedOutput()
				if x, ok := e.(*exec.ExitError); !ok || x.ExitCode() != 93 {
					t.Fatal("process cut", cut, e, string(out))
				}
				got, b, e := restore763(t, ref)
				want := prev.raw
				seq := uint64(epoch - 1)
				if cut == 3 {
					want = g.raw
					seq = uint64(epoch)
				}
				if e != nil || !bytes.Equal(b, want) || got.Seq != seq {
					t.Fatal("cut recovery", epoch, cut, e, got)
				}
			}
		}
		at := time.Now()
		if e = publish763(ref, frame, next, 0); e != nil {
			t.Fatal(e)
		}
		publishWall := time.Since(at)
		at = time.Now()
		got, b, e := restore763(t, ref)
		restoreWall := time.Since(at)
		if e != nil || got.Seq != uint64(epoch) || !bytes.Equal(b, g.raw) {
			t.Fatal("complete exact reconstruction", epoch, e)
		}
		f, e := os.CreateTemp(s.root, "native-replay-")
		if e != nil {
			t.Fatal(e)
		}
		if _, e = f.Write(b); e != nil {
			t.Fatal(e)
		}
		if e = f.Sync(); e != nil {
			t.Fatal(e)
		}
		ng, verify, e := openNSGen(f, s.ns.cache)
		if e != nil {
			t.Fatal(e)
		}
		if e = verify(); e != nil {
			t.Fatal(e)
		}
		ng.release()
		os.Remove(f.Name())
		var active int64
		for _, id := range got.Frames {
			st, e := os.Stat(filepath.Join(ref, id+".frame"))
			if e != nil {
				t.Fatal(e)
			}
			active += st.Size()
		}
		active += int64(len(hraw))
		t.Logf("chain763 epoch=%d reset=%v native=%d fullzip=%d frame=%d active=%d cumulative=%d full_cumulative=%d publish=%s restore=%s seq=%d", epoch, reset, len(g.raw), len(fraw), len(frame), active, total, full, publishWall, restoreWall, got.Seq)
		prev, head = g, next
	}
	// Missing immutable component is fail-closed, never returns partial native
	// contents. This is a separate owned copy of the reference artifact only.
	bad := t.TempDir()
	h, e := os.ReadFile(filepath.Join(ref, "HEAD"))
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(bad, "HEAD"), h, 0600); e != nil {
		t.Fatal(e)
	}
	if _, b, e := restore763(t, bad); e == nil || b != nil {
		t.Fatal("missing frame accepted")
	}
}
