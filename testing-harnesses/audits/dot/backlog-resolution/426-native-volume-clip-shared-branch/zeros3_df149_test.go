package main

// Online volumes (DF149, section 16z2): sessions, the flush log, recovery and the native API.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// df149Small shrinks the bounds, so that a short run freezes, logs, commits directly and stalls.
func df149Small(t testing.TB, layer, logMax, direct int64) {
	a, b, c := volLayerBytes, volLogBytes, volLogDirect
	volLayerBytes, volLogBytes, volLogDirect = layer, logMax, direct
	t.Cleanup(func() { volLayerBytes, volLogBytes, volLogDirect = a, b, c })
}

func df149ID(b byte) (id [16]byte) { id[0], id[15] = b, 1; return id }

// df149Op is one edit, applied to a session and to the byte oracle of DF140.
type df149Op struct {
	kind   byte // 'w'rite, 'z'ero, 'd'iscard, 'r'esize
	off, n int64
	data   []byte
}

func df149Next(rng *rand.Rand, size, bs, maxSize int64) df149Op {
	off := rng.Int64N(size)
	n := min(1+rng.Int64N(6*bs), size-off)
	switch rng.IntN(4) {
	case 0: // aligned
		off = off / bs * bs
		n = min((1+rng.Int64N(8))*bs, size-off)
	case 1: // sectors
		off = off / 512 * 512
		n = min(512, size-off)
	}
	switch k := rng.IntN(20); {
	case k < 15:
		return df149Op{'w', off, n, df140Payload(rng, int(n))}
	case k < 17:
		return df149Op{kind: 'z', off: off, n: min(n*8, size-off)}
	case k < 19:
		return df149Op{kind: 'd', off: off, n: min(n*8, size-off)}
	}
	return df149Op{kind: 'r', n: 5000 + rng.Int64N(maxSize-5000)}
}

func (o df149Op) model(m *df140Model) {
	switch o.kind {
	case 'w':
		m.write(o.data, o.off)
	case 'z':
		m.clear(o.off, o.n, 1)
	case 'd':
		m.clear(o.off, o.n, 0)
	case 'r':
		m.resize(o.n)
	}
}

func (o df149Op) apply(d *VolumeSession) (seq uint64, err error) {
	switch o.kind {
	case 'w':
		return d.edit(o.off, o.n, o.data, volData)
	case 'z':
		return d.edit(o.off, o.n, nil, volZero)
	case 'd':
		return d.edit(o.off, o.n, nil, volHole)
	}
	return d.Resize(o.n)
}

func df149Session(t testing.TB, s *Store, vol string, id byte) *VolumeSession {
	t.Helper()
	d, err := s.VolumeOpenSession(vol, 0, df149ID(id))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// df149Same compares a device with the oracle: all bytes, random ranges, and the allocated extents.
func df149Same(t testing.TB, d VolumeDevice, m *df140Model, rng *rand.Rand) {
	t.Helper()
	size := int64(len(m.data))
	if got := d.Info().Size; got != size {
		t.Fatalf("size %d, want %d", got, size)
	}
	got := make([]byte, size)
	if n, err := d.ReadAt(got, 0); err != nil || int64(n) != size || !bytes.Equal(got, m.data) {
		i := 0
		for i < len(got) && got[i] == m.data[i] {
			i++
		}
		t.Fatalf("full read differs from byte %d of %d (n=%d err=%v)", i, size, n, err)
	}
	for range 4 {
		off := rng.Int64N(size)
		p := make([]byte, 1+rng.IntN(3*int(m.bs)))
		n, err := d.ReadAt(p, off)
		if want := min(int64(len(p)), size-off); int64(n) != want || (n < len(p)) != (err == io.EOF) || !bytes.Equal(p[:n], m.data[off:off+want]) {
			t.Fatalf("read %d+%d differs (n=%d err=%v)", off, len(p), n, err)
		}
	}
	state := make([]byte, len(m.alloc))
	for at := int64(0); at < size; {
		ext, next, err := d.Extents(at, size-at, 1+rng.IntN(20))
		if err != nil || next <= at {
			t.Fatalf("extents at %d: next %d, %v", at, next, err)
		}
		for _, e := range ext {
			if e.Off < at || e.Len <= 0 || e.Off%m.bs != 0 || e.Off+e.Len > size {
				t.Fatalf("extent %+v after %d", e, at)
			}
			at = e.Off + e.Len
			for b := e.Off / m.bs; b*m.bs < at; b++ {
				state[b] = 2
				if e.Zero {
					state[b] = 1
				}
			}
		}
		at = next
	}
	for b, k := range m.alloc {
		zero := volIsZeroAny(m.data[int64(b)*m.bs : min(int64(b+1)*m.bs, size)])
		if state[b] != k && !(k == 2 && zero && state[b] == 1) { // a checkpoint stores written zeros as such
			t.Fatalf("block %d of %d is %d, want %d", b, len(state), state[b], k)
		}
	}
}

func df149Reader(t testing.TB, s *Store, vol string, gen uint64) *VolumeReader {
	t.Helper()
	rd, err := s.VolumeOpenReader(vol, gen)
	if err != nil {
		t.Fatal(err)
	}
	return rd
}

// Random edits of any alignment, flushes, publications, reopens and offline commits against a byte model. Every
// published generation stays what it was, checkpoints leave no generations or logs behind, and the chunk store
// holds exactly what the generations name.
func TestDF149SessionDifferential(t *testing.T) {
	for _, g := range []struct {
		VolumeGeometry
		layer, log, direct int64
	}{{VolumeGeometry{4096, 16}, 96 << 10, 256 << 10, 48 << 10}, {VolumeGeometry{16384, 64}, 1 << 20, 1 << 20, 200 << 10}} {
		t.Run(fmt.Sprint(g.Block), func(t *testing.T) {
			df149Small(t, g.layer, g.log, g.direct)
			dir := t.TempDir()
			s := OpenStoreT(t, dir)
			defer func() { s.Close() }()
			const maxSize = 1500000
			rng := rand.New(rand.NewPCG(149, uint64(g.Block)))
			r, err := s.VolumeCreate(700001, g.VolumeGeometry)
			mustOK(t, err)
			bs := int64(g.Block)
			m := df140Model{make([]byte, 700001), make([]byte, (700001+bs-1)/bs), bs}
			kept := map[uint64]df140Model{1: m.clone()}
			d := df149Session(t, s, r.Volume, 1)
			seq, checkpoints, flushes := uint64(0), int64(0), int64(0)
			for i := range 1500 {
				op := df149Next(rng, int64(len(m.data)), bs, maxSize)
				old := int64(len(m.data))
				op.model(&m)
				got, err := op.apply(d)
				mustOK(t, err)
				if op.kind != 'r' || op.n != old {
					seq++
				}
				if got != seq {
					t.Fatalf("edit %d (%c) got sequence %d, want %d", i, op.kind, got, seq)
				}
				if rng.IntN(6) == 0 {
					dur, err := d.flush()
					if err != nil || dur != seq || d.Info().Durable != seq {
						t.Fatalf("flush: %d, want %d: %v", dur, seq, err)
					}
				}
				if i%25 == 0 {
					df149Same(t, d, &m, rng)
				}
				if rng.IntN(60) == 0 {
					root, at, err := d.Publish()
					if err != nil || at != seq {
						t.Fatalf("publish at %d: %d %v", seq, at, err)
					}
					kept[root.Gen] = m.clone()
				}
				switch {
				case i%400 == 399: // a clean close and a new session, on a store opened again
					checkpoints, flushes = checkpoints+d.Stats().Checkpoints, flushes+d.Stats().Flushes
					root, at, err := d.close()
					if err != nil || at != seq {
						t.Fatalf("close at %d: %d %v", seq, at, err)
					}
					kept[root.Gen] = m.clone()
					mustOK(t, s.Close())
					s = OpenStoreT(t, dir)
					d = df149Session(t, s, r.Volume, 2)
					if who, last := d.Recovered(); last != seq || who != df149ID(3) {
						t.Fatalf("after a clean close: session %x at %d, want %d", who, last, seq)
					}
				case i%400 == 150: // the offline writer in between
					root, _, err := d.close()
					mustOK(t, err)
					kept[root.Gen] = m.clone()
					w, err := s.VolumeOpenWriter(r.Volume, root.Gen)
					mustOK(t, err)
					_, err = w.WriteAt([]byte("offline"), 4090)
					mustOK(t, err)
					m.write([]byte("offline"), 4090)
					root, err = w.Commit()
					mustOK(t, err)
					mustOK(t, w.Close())
					kept[root.Gen] = m.clone()
					d = df149Session(t, s, r.Volume, 3)
					if who, last := d.Recovered(); last != 0 || who != ([16]byte{}) {
						t.Fatalf("a session still claims the edits of another writer: %x at %d", who, last)
					}
					seq = 0
				}
			}
			checkpoints, flushes = checkpoints+d.Stats().Checkpoints, flushes+d.Stats().Flushes
			root, _, err := d.close()
			mustOK(t, err)
			kept[root.Gen] = m.clone()
			t.Logf("%d checkpoints, %d log records, %d generations kept", checkpoints, flushes, len(kept))
			if checkpoints < 40 || flushes < 20 {
				t.Fatal("the bounds were not exercised")
			}
			gens, err := s.VolumeGenerations(r.Volume)
			mustOK(t, err)
			if len(gens) != len(kept) {
				t.Fatalf("generations %v, want %d", gens, len(kept))
			}
			for g, m := range kept {
				df140Check(t, s, r.Volume, g, m, rng)
			}
			if logs, _ := filepath.Glob(filepath.Join(s.volDir(r.Volume), "*"+volLogExt)); len(logs) > 1 {
				t.Fatalf("logs left: %v", logs)
			}
			mustOK(t, s.Close())
			_, err = gcCollect(dir, true)
			mustOK(t, err)
			s = OpenStoreT(t, dir)
			if res, err := s.Verify(true); err != nil || !res.OK() || res.UnreachableChunks != 0 {
				t.Fatalf("verify: %v %+v", err, res)
			}
		})
	}
}

// Callers at once: writers own interleaved 512-byte sectors, so nearly every block is written in part by several of
// them, while others read, flush, publish and discard. No edit is lost, a read never shows an older value than one
// that was acknowledged before it began, and each publication holds every edit acknowledged before it.
func TestDF149ConcurrentSession(t *testing.T) {
	df149Small(t, 128<<10, 512<<10, 64<<10)
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	defer s.Close()
	const writers, sectors = 6, 6 * 160
	r, err := s.VolumeCreate(sectors*512, VolumeGeometry{})
	mustOK(t, err)
	d := df149Session(t, s, r.Volume, 1)
	var acked [sectors]atomic.Uint32
	sector := func(i int, v uint32) []byte {
		return bytes.Repeat([]byte(fmt.Sprintf("%06d:%08d;", i, v)), 32)
	}
	parse := func(p []byte, i int) (uint32, error) {
		if volIsZeroAny(p) {
			return 0, nil
		}
		v, err := strconv.ParseUint(string(p[7:15]), 10, 32)
		if err == nil && !bytes.Equal(p, sector(i, uint32(v))) {
			err = errors.New("torn sector")
		}
		return uint32(v), err
	}
	atLeast := func(ra io.ReaderAt, i int, low uint32) error {
		p := make([]byte, 512)
		if _, err := ra.ReadAt(p, int64(i)*512); err != nil {
			return err
		}
		if v, err := parse(p, i); err != nil || v < low {
			return fmt.Errorf("sector %d holds %d, %d was acknowledged (%v)", i, v, low, err)
		}
		return nil
	}
	errs := make(chan error, 32)
	var wg, bg sync.WaitGroup
	stop := make(chan struct{})
	for w := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewPCG(uint64(w), 1))
			for v := uint32(1); v <= 500; v++ {
				i := rng.IntN(sectors/writers)*writers + w
				if _, err := d.WriteAt(sector(i, v), int64(i)*512); err != nil {
					errs <- err
					return
				}
				acked[i].Store(v)
				if rng.IntN(8) == 0 {
					if err := d.Flush(); err != nil {
						errs <- err
						return
					}
				}
			}
		}()
	}
	for g := range 3 {
		bg.Add(1)
		go func() {
			defer bg.Done()
			rng := rand.New(rand.NewPCG(uint64(g), 2))
			for {
				select {
				case <-stop:
					return
				default:
				}
				i := rng.IntN(sectors)
				low := acked[i].Load()
				err := atLeast(d, i, low)
				if err == nil && g == 0 {
					var root *VolumeRoot
					if root, _, err = d.Publish(); err == nil {
						var rd *VolumeReader
						if rd, err = s.VolumeOpenReader(r.Volume, root.Gen); err == nil {
							err = atLeast(rd, i, low)
							rd.Close()
						}
					}
				}
				if err != nil {
					errs <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(stop)
	bg.Wait()
	select {
	case err := <-errs:
		t.Fatal(err)
	default:
	}
	st := d.Stats()
	t.Logf("%+v", st)
	if st.Checkpoints < 3 || st.Flushes == 0 {
		t.Fatal("no checkpoint ran beside the edits")
	}
	mustOK(t, d.Close())
	rd := df149Reader(t, s, r.Volume, 0)
	defer rd.Close()
	for i := range sectors {
		p := make([]byte, 512)
		_, err := rd.ReadAt(p, int64(i)*512)
		mustOK(t, err)
		if v, err := parse(p, i); err != nil || v != acked[i].Load() {
			t.Fatalf("sector %d ends as %d, want %d (%v)", i, v, acked[i].Load(), err)
		}
	}
}

const (
	df149TwoLogs   = "two-logs"
	df149CrashSize = 300000
	df149CrashOps  = 260
)

// df149Script is the crash test's edits and the model's state after each one.
func df149Script(seed uint64) (ops []df149Op, states []df140Model) {
	rng := rand.New(rand.NewPCG(seed, 14900))
	m := df140Model{make([]byte, df149CrashSize), make([]byte, (df149CrashSize+4095)/4096), 4096}
	states = append(states, m.clone())
	for len(ops) < df149CrashOps {
		op := df149Next(rng, int64(len(m.data)), 4096, 2*df149CrashSize)
		if op.kind == 'r' && op.n == int64(len(m.data)) {
			continue
		}
		op.model(&m)
		ops, states = append(ops, op), append(states, m.clone())
	}
	return ops, states
}

// TestDF149HelperProcess applies the script and dies at a hook; it prints what was acknowledged.
func TestDF149HelperProcess(t *testing.T) {
	arg := strings.Split(os.Getenv("DF149_CHILD"), "|")
	if len(arg) != 5 {
		return // not started by TestDF149CrashCuts
	}
	seed, _ := strconv.ParseUint(arg[2], 10, 64)
	skip, _ := strconv.Atoi(arg[4])
	df149Small(t, 64<<10, 128<<10, 40<<10)
	if arg[3] == df149TwoLogs { // checkpoints start because the log is long, and edits never wait for them
		volLayerBytes, volLogBytes, volLogDirect = 4<<20, 32<<10, 4<<20
	}
	s, err := OpenStore(arg[0])
	mustOK(t, err)
	ops, _ := df149Script(seed)
	d := df149Session(t, s, arg[1], 7)
	if _, last := d.Recovered(); last != 0 {
		t.Fatal("not a new volume")
	}
	var n, after atomic.Int64
	after.Store(-1)
	die := func() { syscall.Kill(os.Getpid(), syscall.SIGKILL); select {} }
	testHook = func(p string) {
		if arg[3] == df149TwoLogs && p == hookVolumeRootStaged && after.Load() < 0 {
			d.mu.RLock()
			hold := d.f != nil && !d.f.lost
			d.mu.RUnlock()
			if hold && n.Add(1) > int64(skip) { // keep the checkpoint from committing while flushes go on
				after.Store(0)
				time.Sleep(3 * time.Second)
				die()
			}
		}
		if p == arg[3] && n.Add(1) > int64(skip) {
			die()
		}
	}
	rng := rand.New(rand.NewPCG(seed, 3))
	for i := range ops {
		seq, err := ops[i].apply(d)
		mustOK(t, err)
		if seq != uint64(i+1) {
			t.Fatalf("sequence %d, want %d", seq, i+1)
		}
		switch rng.IntN(12) {
		case 0, 1, 2:
			dur, err := d.flush()
			mustOK(t, err)
			fmt.Printf("durable %d\n", dur)
			if after.Load() >= 0 && after.Add(1) == 3 {
				die()
			}
		case 3:
			if after.Load() >= 0 {
				continue // it would wait for the checkpoint
			}
			root, at, err := d.Publish()
			mustOK(t, err)
			fmt.Printf("durable %d\npublished %d %d\n", at, root.Gen, at)
		}
	}
	fmt.Println("finished")
	mustOK(t, s.Close())
}

// A SIGKILL at every step of a flush and a checkpoint. The next writer finds the state after some edit at or past
// the last acknowledged flush and knows which one; publications are untouched; a collection before the recovery
// removes nothing that it needs.
func TestDF149CrashCuts(t *testing.T) {
	exe, err := os.Executable()
	mustOK(t, err)
	for _, point := range []string{hookVolumeLogWritten, hookVolumeLogSynced, hookVolumeLogCreated, hookVolumeBlocksStored, hookVolumeRootStaged,
		hookVolumeRootRenamed, hookVolumeDelete, df149TwoLogs} {
		for k, skip := range []int{0, 3, 9} {
			if point == df149TwoLogs {
				skip = k
			}
			t.Run(fmt.Sprintf("%s-%d", point, skip), func(t *testing.T) {
				t.Parallel()
				dir, seed := t.TempDir(), uint64(100*k+len(point))
				s, err := OpenStore(dir)
				mustOK(t, err)
				r, err := s.VolumeCreate(df149CrashSize, VolumeGeometry{4096, 16})
				mustOK(t, err)
				mustOK(t, s.Close())
				cmd := exec.Command(exe, "-test.run", "^TestDF149HelperProcess$")
				cmd.Env = append(os.Environ(), fmt.Sprintf("DF149_CHILD=%s|%s|%d|%s|%d", dir, r.Volume, seed, point, skip))
				out, err := cmd.CombinedOutput()
				if err == nil || !strings.Contains(err.Error(), "killed") {
					t.Fatalf("the cut was not reached: %v\n%s", err, out)
				}
				durable, published := uint64(0), map[uint64]uint64{1: 0}
				for line := range strings.Lines(string(out)) {
					var a, b uint64
					if n, _ := fmt.Sscanf(line, "durable %d", &a); n == 1 {
						durable = a
					}
					if n, _ := fmt.Sscanf(line, "published %d %d", &a, &b); n == 2 {
						published[a] = b
					}
				}
				_, states := df149Script(seed)
				if logs, _ := filepath.Glob(filepath.Join(dir, "volumes", r.Volume, "*"+volLogExt)); point == df149TwoLogs && len(logs) < 2 {
					t.Fatalf("logs %v", logs)
				}
				if k == 1 { // offline maintenance and a deep verify come first
					_, err = gcCollect(dir, true)
					mustOK(t, err)
				}
				s = OpenStoreT(t, dir)
				if res, err := s.Verify(true); err != nil || !res.OK() {
					t.Fatalf("verify before the recovery: %v %+v", err, res)
				}
				rng := rand.New(rand.NewPCG(seed, 4))
				last := uint64(0)
				if k == 2 { // the offline writer recovers, as `volume publish` does
					info, err := s.VolumeLog(r.Volume)
					mustOK(t, err)
					w, err := s.VolumeOpenWriter(r.Volume, 0)
					mustOK(t, err)
					last = w.logSeq
					if info.Records > 0 && info.Sequence != last {
						t.Fatalf("the log reports %+v, the writer recovered %d", info, last)
					}
					root, err := w.Commit()
					mustOK(t, err)
					mustOK(t, w.Close())
					df140Check(t, s, r.Volume, root.Gen, states[last], rng)
				} else {
					d := df149Session(t, s, r.Volume, 8)
					var who [16]byte
					if who, last = d.Recovered(); last > 0 && who != df149ID(7) {
						t.Fatalf("recovered session %x", who)
					}
					df149Same(t, d, &states[last], rng)
					// The client goes on where the crash left it.
					ops, _ := df149Script(seed)
					for _, op := range ops[last:] {
						_, err := op.apply(d)
						mustOK(t, err)
					}
					df149Same(t, d, &states[len(ops)], rng)
					mustOK(t, d.Close())
				}
				if last < durable {
					t.Fatalf("recovered edit %d, but %d was acknowledged as durable", last, durable)
				}
				t.Logf("acknowledged %d, recovered %d, %d publications", durable, last, len(published))
				for g, at := range published {
					df140Check(t, s, r.Volume, g, states[at], rng)
				}
				mustOK(t, s.Close())
				_, err = gcCollect(dir, true)
				mustOK(t, err)
				s = OpenStoreT(t, dir)
				defer s.Close()
				if res, err := s.Verify(true); err != nil || !res.OK() || res.UnreachableChunks != 0 {
					t.Fatalf("verify: %v %+v", err, res)
				}
			})
		}
	}
}

// df149Tail leaves dir with flushed edits that no generation holds: a copy of a store taken while a session is open
// and idle. It returns the volume and its bytes.
func df149Tail(t *testing.T, dir string, records int) (vol string, want []byte) {
	t.Helper()
	live := t.TempDir()
	s, err := OpenStore(live)
	mustOK(t, err)
	r, err := s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	want = make([]byte, 1<<20)
	d := df149Session(t, s, r.Volume, 5)
	for i := range records {
		p := bytes.Repeat([]byte{byte('a' + i)}, 5000)
		_, err := d.WriteAt(p, int64(i)*7000)
		mustOK(t, err)
		copy(want[i*7000:], p)
		mustOK(t, d.Flush())
	}
	mustOK(t, os.CopyFS(dir, os.DirFS(live)))
	mustOK(t, s.Close())
	return r.Volume, want
}

func df149Read(t *testing.T, s *Store, vol string, gen uint64) []byte {
	t.Helper()
	rd := df149Reader(t, s, vol, gen)
	defer rd.Close()
	p := make([]byte, rd.Size())
	_, err := rd.ReadAt(p, 0)
	mustOK(t, err)
	return p
}

// Damage in the log is told from an unfinished record, and an unread log is never passed over.
func TestDF149LogDamage(t *testing.T) {
	src := t.TempDir()
	vol, want := df149Tail(t, src, 3)
	logOf := func(dir string) string { return filepath.Join(dir, "volumes", vol, "0000000000000001.zvl") }
	raw, err := os.ReadFile(logOf(src))
	mustOK(t, err)
	var at []int
	for i := 0; i < len(raw); i++ {
		if bytes.HasPrefix(raw[i:], []byte(volLogRecMagic)) {
			at = append(at, i)
		}
	}
	if len(at) != 3 {
		t.Fatalf("records at %v", at)
	}
	open := func(t *testing.T, b []byte) (*Store, *VolumeWriter, error) {
		dir := t.TempDir()
		mustOK(t, os.CopyFS(dir, os.DirFS(src)))
		mustOK(t, os.WriteFile(logOf(dir), b, 0o644))
		s := OpenStoreT(t, dir)
		t.Cleanup(func() { s.Close() })
		w, err := s.VolumeOpenWriter(vol, 0)
		return s, w, err
	}
	flip := func(i int) []byte { b := bytes.Clone(raw); b[i] ^= 0x40; return b }
	for name, b := range map[string][]byte{"cut": raw[:at[2]+100], "cut in the magic": raw[:at[2]+2], "last record changed": flip(at[2] + 900), "zeros after it": append(bytes.Clone(raw[:at[2]]), make([]byte, 5000)...)} {
		t.Run(name, func(t *testing.T) {
			s, w, err := open(t, b)
			mustOK(t, err)
			info, err := s.VolumeLog(vol)
			if err != nil || info.Records != 2 || w.logSeq != 2 {
				t.Fatalf("%+v at %d: %v", info, w.logSeq, err)
			}
			r, err := w.Commit()
			mustOK(t, err)
			two := bytes.Clone(want)
			clear(two[14000:19000])
			if !bytes.Equal(df149Read(t, s, vol, r.Gen), two) {
				t.Fatal("the first two records are not what was recovered")
			}
		})
	}
	other := bytes.Clone(raw)
	other[40] ^= 1 // the parent's commitment, with a valid checksum
	h := volLogHead{base: 1, prev: [32]byte{1}, session: df149ID(5)}
	other = append(h.encode(vol, volGeo{12, 6}), raw[at[0]:]...)
	for name, b := range map[string][]byte{"header": flip(20), "first record": flip(at[0] + 900), "second record": flip(at[1] + 60), "a lost record": slices.Concat(raw[:at[1]], raw[at[2]:]),
		"another parent": other, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			s, _, err := open(t, b)
			if !errors.Is(err, errVolumeLog) {
				t.Fatalf("open: %v", err)
			}
			if _, err := s.VolumeOpenSession(vol, 0, df149ID(6)); !errors.Is(err, errVolumeLog) {
				t.Fatalf("a second open: %v", err)
			}
			res, err := s.Verify(false)
			if err != nil || res.Corrupt == 0 {
				t.Fatalf("verify: %v %+v", err, res)
			}
			df149Read(t, s, vol, 1) // committed generations stay readable
		})
	}
}

// What else meets a volume with flushed edits after its head: a bundle import, a handoff, a deletion, the CLI's
// listing, and a build without the feature.
func TestDF149TailRules(t *testing.T) {
	dir := t.TempDir()
	vol, want := df149Tail(t, dir, 4)
	replica := t.TempDir()
	mustOK(t, os.CopyFS(replica, os.DirFS(dir)))

	s := OpenStoreT(t, dir)
	if gens, err := s.VolumeGenerations(vol); err != nil || len(gens) != 1 {
		t.Fatalf("generations %v %v", gens, err)
	}
	if !slices.Contains(s.formatSnapshot().Features, volLogFeature) {
		t.Fatal("no store feature")
	}
	w, err := s.VolumeOpenWriter(vol, 1)
	mustOK(t, err)
	if got := w.LastCommit().Generation; got != 0 {
		t.Fatalf("opening a writer committed generation %d", got)
	}
	mustOK(t, w.Close()) // the edits stay in the log
	w, err = s.VolumeOpenWriter(vol, 1)
	mustOK(t, err)
	r2, err := w.Commit()
	mustOK(t, err)
	mustOK(t, w.Close())
	if !bytes.Equal(df149Read(t, s, vol, 0), want) {
		t.Fatal("the committed tail differs")
	}
	var bundle bytes.Buffer
	_, err = s.VolumeBundleExport(vol, r2.Gen, 1, &bundle)
	mustOK(t, err)
	mustOK(t, s.Close())

	s = OpenStoreT(t, replica)
	if _, err := s.VolumeBundleImport(bytes.NewReader(bundle.Bytes()), false); !errors.Is(err, errVolumeConflict) {
		t.Fatalf("an import over flushed edits: %v", err)
	}
	mustOK(t, s.Close())
	_, err = HandoffSeal(replica)
	mustOK(t, err)
	dst := filepath.Join(t.TempDir(), "D")
	df142Move(t, replica, dst)
	s = OpenStoreT(t, dst)
	defer func() { s.Close() }()
	d := df149Session(t, s, vol, 9)
	if who, last := d.Recovered(); who != df149ID(5) || last != 4 {
		t.Fatalf("after the move: %x at %d", who, last)
	}
	got := make([]byte, len(want))
	if _, err := d.ReadAt(got, 0); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("the moved tail differs: %v", err)
	}
	if err := s.VolumeDelete(vol); !errors.Is(err, errVolumeBusy) {
		t.Fatalf("deleting under a session: %v", err)
	}
	mustOK(t, d.Close())
	mustOK(t, s.VolumeDelete(vol))
	if _, err := os.Stat(s.volDir(vol)); !os.IsNotExist(err) {
		t.Fatalf("the volume's directory is left: %v", err)
	}
}

// Checkpoints' generations go unless a reader holds them, also when the store stopped in between; online
// maintenance beside a session never takes what it needs.
func TestDF149GenerationsAndMaintenance(t *testing.T) {
	df149Small(t, 64<<10, 128<<10, 40<<10)
	dir := t.TempDir()
	s := b4OpenMaint(t, dir)
	r, err := s.VolumeCreate(4<<20, VolumeGeometry{4096, 16})
	mustOK(t, err)
	d := df149Session(t, s, r.Volume, 1)
	rng := rand.New(rand.NewPCG(149, 5))
	m := df140Model{make([]byte, 4<<20), make([]byte, 1024), 4096}
	step := func(n int) {
		for range n {
			p := df140Payload(rng, 1+rng.IntN(30000))
			off := rng.Int64N(4<<20 - int64(len(p)))
			_, err := d.WriteAt(p, off)
			mustOK(t, err)
			m.write(p, off)
		}
		mustOK(t, d.Flush())
	}
	stop, done := make(chan struct{}), make(chan error, 1)
	var passes atomic.Int64
	go func() {
		for i := 0; ; i++ {
			select {
			case <-stop:
				done <- nil
				return
			default:
			}
			opt := b4Opts()
			opt.reuse = i%3 != 2
			if rep, err := s.maintainOnline(context.Background(), opt); err != nil && !errors.Is(err, errMaintWait) {
				done <- fmt.Errorf("%w (%+v)", err, rep.Issues)
				return
			}
			passes.Add(1)
		}
	}()
	step(30)
	held := df149Reader(t, s, r.Volume, 0)
	heldGen, heldBytes := held.Root().Gen, df149Read(t, s, r.Volume, held.Root().Gen)
	for i := 0; i < 20 || passes.Load() < 4 && i < 400; i++ {
		step(10)
	}
	df149Same(t, d, &m, rng)
	close(stop)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	gens, err := s.VolumeGenerations(r.Volume)
	mustOK(t, err)
	if heldGen < 2 || !slices.Contains(gens, heldGen) || len(gens) > 4 {
		t.Fatalf("generations %v while %d is held", gens, heldGen)
	}
	got := make([]byte, len(heldBytes))
	if _, err := held.ReadAt(got, 0); err != nil || !bytes.Equal(got, heldBytes) {
		t.Fatalf("the held generation changed: %v", err)
	}
	held.Close()
	step(30)
	root, _, err := d.Publish()
	mustOK(t, err)
	d.bg.Wait()
	if gens, err = s.VolumeGenerations(r.Volume); err != nil || !slices.Equal(gens, []uint64{1, root.Gen}) {
		t.Fatalf("generations %v, want 1 and the published %d: %v", gens, root.Gen, err)
	}
	again, _, err := d.Publish()
	if err != nil || again.Gen != root.Gen {
		t.Fatalf("publishing nothing new: %d %v", again.Gen, err)
	}
	// Closing the store publishes what a session holds.
	step(3)
	_, err = d.Resize(5 << 20)
	mustOK(t, err)
	m.resize(5 << 20)
	root, _, err = d.close()
	mustOK(t, err)
	mustOK(t, s.Close())
	s = OpenStoreT(t, dir)
	defer s.Close()
	df140Check(t, s, r.Volume, root.Gen, m, rng)
}

// A failed sync ends the session: nothing after it is acknowledged, and the next open has every earlier flush.
func TestDF149FailedSession(t *testing.T) {
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	defer s.Close()
	r, err := s.VolumeCreate(1<<20, VolumeGeometry{})
	mustOK(t, err)
	d := df149Session(t, s, r.Volume, 1)
	_, err = d.WriteAt([]byte("kept"), 100)
	mustOK(t, err)
	mustOK(t, d.Flush())
	_, err = d.WriteAt([]byte("lost"), 5000)
	mustOK(t, err)
	d.log.f.Close() // the next append fails
	if err := d.Flush(); !errors.Is(err, errVolumeFailed) {
		t.Fatalf("flush: %v", err)
	}
	if _, err := d.WriteAt([]byte("x"), 0); !errors.Is(err, errVolumeFailed) {
		t.Fatalf("write after the failure: %v", err)
	}
	if _, err := d.ReadAt(make([]byte, 4), 0); !errors.Is(err, errVolumeFailed) {
		t.Fatalf("read after the failure: %v", err)
	}
	if err := d.Close(); !errors.Is(err, errVolumeFailed) {
		t.Fatalf("close: %v", err)
	}
	d = df149Session(t, s, r.Volume, 2)
	p := make([]byte, 4)
	if _, err := d.ReadAt(p, 100); err != nil || string(p) != "kept" {
		t.Fatalf("%q %v", p, err)
	}
	if _, last := d.Recovered(); last != 1 {
		t.Fatalf("recovered %d", last)
	}
	mustOK(t, d.Close())
	if err := d.Flush(); !errors.Is(err, errVolumeClosed) {
		t.Fatalf("flush after close: %v", err)
	}
}

// ---- the API --------------------------------------------------------------------

type df149Lab struct {
	t   *testing.T
	srv *Server
	c   volClient
	ts  *httptest.Server
}

func newDF149Lab(t *testing.T, s *Store) *df149Lab {
	cred := Credentials{"df149", "secret-of-df149"}
	l := &df149Lab{t: t, srv: NewServer(s, cred, "us-east-1")}
	l.ts = httptest.NewServer(l.srv)
	t.Cleanup(l.ts.Close)
	l.c = volClient{syncClientConfig{Endpoint: l.ts.URL, Creds: cred, Region: "us-east-1"}}
	return l
}

// call returns the status, the error code and the body.
func (l *df149Lab) call(method, op string, q string, body any) (int, string, []byte) {
	l.t.Helper()
	b, ok := body.([]byte)
	if !ok && body != nil {
		var err error
		if b, err = json.Marshal(body); err != nil {
			l.t.Fatal(err)
		}
	}
	path := zeros3VolumePrefix + op
	if q != "" {
		path += "?" + q
	}
	resp, data, err := l.c.cfg.signAndDo(context.Background(), method, path, b, nil)
	if err != nil {
		l.t.Fatal(err)
	}
	var e syncErrorBody
	if resp.StatusCode != http.StatusOK {
		json.Unmarshal(data, &e)
	}
	return resp.StatusCode, e.Code, data
}

func (l *df149Lab) must(method, op, q string, body any) map[string]any {
	l.t.Helper()
	st, code, data := l.call(method, op, q, body)
	if st != http.StatusOK {
		l.t.Fatalf("%s %s?%s: %d %s %s", method, op, q, st, code, data)
	}
	m := map[string]any{}
	json.Unmarshal(data, &m)
	return m
}

func (l *df149Lab) refused(want, method, op, q string, body any) {
	l.t.Helper()
	if st, code, data := l.call(method, op, q, body); code != want {
		l.t.Fatalf("%s %s?%s: %d %q, want %s: %.200s", method, op, q, st, code, want, data)
	}
}

func TestDF149API(t *testing.T) {
	s := OpenStoreT(t, t.TempDir())
	defer s.Close()
	l := newDF149Lab(t, s)
	vol := l.must("POST", "create", "", map[string]any{"size": 1 << 20})["volume"].(string)
	h := strings.Repeat("ab", 16)
	open := map[string]any{"volume": vol, "mode": "write", "generation": 1, "handle": h}
	o := l.must("POST", "open", "", open)
	if o["handle"] != h || o["size"] != float64(1<<20) || o["block"] != 4096.0 || o["last_sequence"] != 0.0 || o["session"] == h {
		t.Fatalf("open: %v", o)
	}
	if again := l.must("POST", "open", "", open); again["session"] != o["session"] { // a lost reply
		t.Fatalf("a repeated open: %v", again)
	}
	l.refused("VolumeConflict", "POST", "open", "", map[string]any{"volume": vol, "mode": "read", "handle": h})
	l.refused("VolumeBusy", "POST", "open", "", map[string]any{"volume": vol, "mode": "write"})
	l.refused("VolumeBusy", "DELETE", "delete", "volume="+vol, nil)

	data := bytes.Repeat([]byte("block data "), 1000)
	if r := l.must("PUT", "write", "handle="+h+"&offset=1000&flush=1", data); r["sequence"] != 1.0 || r["durable_sequence"] != 1.0 {
		t.Fatalf("write: %v", r)
	}
	if r := l.must("POST", "zero", "handle="+h+"&offset=2000&length=100", nil); r["sequence"] != 2.0 || r["durable_sequence"] != 1.0 {
		t.Fatalf("zero: %v", r)
	}
	want := make([]byte, 1<<20)
	copy(want[1000:], data)
	clear(want[2000:2100])
	read := func(q string) []byte {
		t.Helper()
		st, code, b := l.call("GET", "read", q, nil)
		if st != 200 {
			t.Fatalf("read %s: %d %s", q, st, code)
		}
		return b
	}
	if !bytes.Equal(read("handle="+h+"&offset=0&length=1048576"), want) {
		t.Fatal("the session's state differs")
	}
	if !bytes.Equal(read("volume="+vol+"&offset=0&length=1048576"), make([]byte, 1<<20)) {
		t.Fatal("uncommitted edits are visible outside the session")
	}
	p := l.must("POST", "publish", "handle="+h, nil)
	if p["sequence"] != 2.0 {
		t.Fatalf("publish: %v", p)
	}
	gen := fmt.Sprint(uint64(p["generation"].(float64)))
	if !bytes.Equal(read("volume="+vol+"&generation="+gen+"&offset=990&length=13000"), want[990:13990]) {
		t.Fatal("the published generation differs")
	}
	rh := l.must("POST", "open", "", map[string]any{"volume": vol, "mode": "read"})["handle"].(string)
	l.must("POST", "discard", "handle="+h+"&offset=0&length=1048576", nil)
	l.must("POST", "resize", "handle="+h+"&size=2097152&flush=1", nil)
	if !bytes.Equal(read("handle="+rh+"&offset=0&length=1048576"), want) {
		t.Fatal("a reader's handle moved")
	}
	ext := l.must("GET", "extents", "handle="+h+"&offset=0&length=2097152", nil)
	if len(ext["extents"].([]any)) != 0 || ext["next_offset"] != 2097152.0 {
		t.Fatalf("extents after discarding all: %v", ext)
	}
	if ext = l.must("GET", "extents", "handle="+rh+"&offset=0&length=1048576", nil); len(ext["extents"].([]any)) != 1 {
		t.Fatalf("extents: %v", ext)
	}

	for _, c := range [][4]string{
		{"InvalidArgument", "PUT", "write", "handle=" + h + "&offset=0&fua=1"}, // a flag nobody honours
		{"InvalidArgument", "PUT", "write", "handle=" + h + "&offset=0&flush=yes"},
		{"InvalidArgument", "PUT", "write", "handle=" + h + "&offset=-1"},
		{"InvalidArgument", "PUT", "write", "handle=" + h + "&offset=0&offset=1"},
		{"InvalidArgument", "PUT", "write", "handle=" + h},
		{"NoSuchHandle", "PUT", "write", "handle=feed&offset=0"},
		{"ReadOnlyHandle", "PUT", "write", "handle=" + rh + "&offset=0"},
		{"ReadOnlyHandle", "POST", "flush", "handle=" + rh},
		{"InvalidRange", "PUT", "write", "handle=" + h + "&offset=2097151"},
		{"InvalidRange", "POST", "discard", "handle=" + h + "&offset=1&length=9223372036854775807"},
		{"InvalidRange", "GET", "read", "handle=" + h + "&offset=2097152&length=1"},
		{"InvalidRange", "GET", "read", "handle=" + rh + "&offset=1048575&length=2"},
		{"InvalidArgument", "GET", "read", "handle=" + h + "&offset=0&length=8388609"},
		{"InvalidArgument", "GET", "read", "handle=" + h + "&volume=" + vol + "&offset=0&length=1"},
		{"NoSuchVolume", "GET", "read", "volume=" + vol + "&generation=99&offset=0&length=1"},
		{"NoSuchVolume", "GET", "show", "volume=../../etc"},
		{"InvalidArgument", "POST", "resize", "handle=" + h + "&size=0"},
		{"UnknownOperation", "GET", "write", ""},
		{"UnknownOperation", "POST", "mount", ""},
	} {
		var body any
		if c[1] == "PUT" {
			body = []byte("xy")
		}
		l.refused(c[0], c[1], c[2], c[3], body)
	}
	l.refused("InvalidArgument", "POST", "open", "", map[string]any{"volume": vol, "mode": "write", "multi_writer": true})
	l.refused("InvalidArgument", "POST", "open", "", map[string]any{"volume": vol, "mode": "write", "ttl_seconds": 90000})
	l.refused("InvalidArgument", "POST", "create", "", map[string]any{"size": 1 << 20, "block": 1000})
	l.refused("InvalidArgument", "PUT", "write", "handle="+h+"&offset=0", make([]byte, volMaxIO+1<<20))
	if st := l.must("GET", "status", "handle="+h, nil); st["sequence"] != 4.0 {
		t.Fatalf("a refused request changed the volume: %v", st)
	}
	bad := l.c
	bad.cfg.Creds.SecretAccessKey = "other"
	if _, _, err := bad.do("GET", "list", nil, nil, nil); err == nil {
		t.Fatal("an unsigned request was served")
	}

	// A takeover closes the other writer, whose handle is then unknown.
	o = l.must("POST", "open", "", map[string]any{"volume": vol, "mode": "write", "take_over": true})
	l.refused("NoSuchHandle", "PUT", "write", "handle="+h+"&offset=0", []byte("late"))
	if o["last_sequence"] != 4.0 || o["last_session"] == "" || o["size"] != 2097152.0 {
		t.Fatalf("takeover: %v", o)
	}
	h = o["handle"].(string)
	l.must("PUT", "write", "handle="+h+"&offset=0", []byte("end"))
	fin := l.must("POST", "close", "handle="+h, nil)
	l.refused("NoSuchHandle", "POST", "close", "handle="+h, nil)
	mustOK(t, s.CreateBucket("exports"))
	x := l.must("POST", "export-object", "", map[string]any{"volume": vol, "generation": fin["generation"], "bucket": "exports", "key": "disk"})
	if x["size"] != 2097152.0 {
		t.Fatalf("export: %v", x)
	}
	f := l.must("POST", "fork", "", map[string]any{"volume": vol, "generation": p["generation"]})
	if !bytes.Equal(read("volume="+f["volume"].(string)+"&offset=0&length=1048576"), want) {
		t.Fatal("the fork differs")
	}
	l.must("POST", "close", "handle="+rh, nil)
	l.must("POST", "retain", "", map[string]any{"volume": vol, "keep": 1})
	if g := l.must("GET", "generations", "volume="+vol, nil); len(g["generations"].([]any)) != 1 {
		t.Fatalf("generations: %v", g)
	}
	l.must("DELETE", "delete", "volume="+vol, nil)
	if n := len(l.must("GET", "list", "", nil)["volumes"].([]any)); n != 1 {
		t.Fatalf("%d volumes listed", n)
	}

	_, info, err := l.c.cfg.signAndDo(context.Background(), "GET", zeros3SyncInfoPath, nil, nil)
	var caps syncDiscoveryResponse
	if err != nil || json.Unmarshal(info, &caps) != nil || caps.Volumes == nil || caps.Volumes.MaxIO != volMaxIO || caps.Volumes.Writers != 1 {
		t.Fatalf("discovery: %v %s", err, info)
	}
	l.srv.readOnly = "test"
	l.must("GET", "list", "", nil)
	if st, _, _ := l.call("POST", "create", "", map[string]any{"size": 1 << 20}); st != http.StatusForbidden {
		t.Fatalf("a read-only server: %d", st)
	}
}

// Handles end by themselves, are bounded, and a store's Close publishes the open sessions.
func TestDF149HandleLifecycle(t *testing.T) {
	old := volMaxWriters
	volMaxWriters = 2
	defer func() { volMaxWriters = old }()
	dir := t.TempDir()
	s := OpenStoreT(t, dir)
	l := newDF149Lab(t, s)
	var vols []string
	for range 3 {
		vols = append(vols, l.must("POST", "create", "", map[string]any{"size": 100000})["volume"].(string))
	}
	h := l.must("POST", "open", "", map[string]any{"volume": vols[0], "mode": "write", "ttl_seconds": 1})["handle"].(string)
	for range 6 { // requests keep it
		l.must("PUT", "write", "handle="+h+"&offset=0", []byte("idle client"))
		time.Sleep(300 * time.Millisecond)
	}
	for i := 0; ; i++ {
		time.Sleep(100 * time.Millisecond)
		if st, code, _ := l.call("POST", "open", "", map[string]any{"volume": vols[0], "mode": "write", "ttl_seconds": 60}); st == 200 {
			break
		} else if code != "VolumeBusy" || i > 60 {
			t.Fatalf("the abandoned handle stays: %d %s", st, code)
		}
	}
	l.refused("NoSuchHandle", "GET", "status", "handle="+h, nil)
	if got := df149Read(t, s, vols[0], 0); string(got[:11]) != "idle client" {
		t.Fatalf("the expired session's edits: %q", got[:11])
	}
	h = l.must("POST", "open", "", map[string]any{"volume": vols[1], "mode": "write"})["handle"].(string)
	l.refused("TooManyHandles", "POST", "open", "", map[string]any{"volume": vols[2], "mode": "write"})
	l.must("POST", "open", "", map[string]any{"volume": vols[2], "mode": "read"})
	l.must("PUT", "write", "handle="+h+"&offset=5", []byte("unflushed at shutdown"))
	mustOK(t, s.Close())
	l.refused("ServiceUnavailable", "POST", "open", "", map[string]any{"volume": vols[2], "mode": "read"})
	s = OpenStoreT(t, dir)
	defer s.Close()
	if got := df149Read(t, s, vols[1], 0); string(got[5:26]) != "unflushed at shutdown" {
		t.Fatalf("after the shutdown: %q", got[5:26])
	}
	if info, err := s.VolumeLog(vols[1]); err != nil || info.Records != 0 {
		t.Fatalf("a clean shutdown left %+v %v", info, err)
	}
}

// The command line against a running server, and `volume publish` for a store whose server was killed.
func TestDF149CLI(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "zeros3")
	if out, err := exec.Command("go", "build", "-o", bin, "zeros3.go").CombinedOutput(); err != nil {
		t.Skipf("build: %v %s", err, out)
	}
	dir := filepath.Join(t.TempDir(), "store")
	srv := exec.Command(bin, "serve", "-store", dir, "-addr", "127.0.0.1:0")
	pipe, err := srv.StderrPipe()
	mustOK(t, err)
	mustOK(t, srv.Start())
	defer srv.Process.Kill()
	var url string
	sc := bufio.NewScanner(pipe)
	for url == "" && sc.Scan() {
		if _, rest, ok := strings.Cut(sc.Text(), "listening on "); ok {
			url = "http://" + strings.Fields(rest)[0]
		}
	}
	go io.Copy(io.Discard, pipe)
	run := func(stdin []byte, args ...string) (string, error) {
		cmd := exec.Command(bin, append([]string{"volume"}, args...)...)
		cmd.Stdin = bytes.NewReader(stdin)
		var e bytes.Buffer
		cmd.Stderr = &e
		out, err := cmd.Output()
		if err != nil {
			err = fmt.Errorf("%w: %s", err, e.String())
		}
		return string(out), err
	}
	ok := func(stdin []byte, args ...string) string {
		t.Helper()
		out, err := run(stdin, args...)
		if err != nil {
			t.Fatalf("volume %v: %v", args, err)
		}
		return out
	}
	var r struct {
		Volume     string
		Generation uint64
	}
	mustOK(t, json.Unmarshal([]byte(ok(nil, "create", "-endpoint", url, "-size", "20M")), &r))
	img := make([]byte, 9<<20+77)
	rng := rand.New(rand.NewPCG(1, 149))
	for i := range img {
		img[i] = byte(rng.Uint32())
	}
	mustOK(t, json.Unmarshal([]byte(ok(img, "write", "-endpoint", url, "-offset", "3000", "-expect", "1", r.Volume)), &r))
	if r.Generation < 2 {
		t.Fatalf("%+v", r)
	}
	if _, err := run([]byte("x"), "write", "-endpoint", url, "-expect", "1", r.Volume); err == nil || !strings.Contains(err.Error(), "VolumeConflict") {
		t.Fatalf("a stale expectation: %v", err)
	}
	ok(nil, "discard", "-endpoint", url, "-offset", "1M", "-length", "1M", r.Volume)
	want := make([]byte, 20<<20)
	copy(want[3000:], img)
	clear(want[1<<20 : 2<<20])
	raw := filepath.Join(t.TempDir(), "disk.raw")
	ok(nil, "export", "-endpoint", url, "-out", raw, r.Volume)
	if got, err := os.ReadFile(raw); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("the exported image differs: %v", err)
	}
	if got := ok(nil, "read", "-endpoint", url, "-offset", "2097100", "-length", "100", r.Volume); got != string(want[2097100:2097200]) {
		t.Fatal("read differs")
	}
	if _, err := run(nil, "digest", "-endpoint", url, r.Volume); err == nil {
		t.Fatal("an offline command was accepted with -endpoint")
	}

	c := volClient{syncClientConfig{Endpoint: url, Creds: Credentials{defaultAccessKeyID, defaultSecretAccessKey}, Region: defaultRegion}}
	h, err := c.open(r.Volume, "write", 0)
	mustOK(t, err)
	_, _, err = c.do("PUT", "write", volValues("handle", h.Handle, "offset", 1<<20, "flush", 1), []byte("flushed, then killed"), nil)
	mustOK(t, err)
	mustOK(t, srv.Process.Kill())
	srv.Wait()
	copy(want[1<<20:], "flushed, then killed")
	if got := ok(nil, "read", "-store", dir, "-offset", "1M", "-length", "4", r.Volume); got != "\x00\x00\x00\x00" {
		t.Fatalf("the head shows an uncommitted edit: %q", got)
	}
	mustOK(t, json.Unmarshal([]byte(ok(nil, "publish", "-store", dir, r.Volume)), &r))
	if got := ok(nil, "read", "-store", dir, "-length", "20M", r.Volume); got != string(want) {
		t.Fatal("the flushed edit was not recovered")
	}
}

// Arbitrary bytes never pass the record decoder as something the encoder does not write.
func FuzzDF149LogRecord(f *testing.F) {
	vol := "01890a5d-ac96-774b-bcce-b302099a8057"
	geo := volGeo{12, 6}
	h := volLogHead{base: 3, seq: 9, session: df149ID(3), own: []uint64{2, 3}}
	head := h.encode(vol, geo)
	d := &VolumeSession{geo: geo, seq: 9, logged: 9, a: newVolLayer(1 << 20)}
	d.apply(5000, 9000, bytes.Repeat([]byte("q"), 4000), volData, nil)
	d.apply(40960, 81920, nil, volHole, nil)
	d.apply(81920, 90112, nil, volZero, nil)
	d.seq = 12
	f.Add(head, d.record())
	f.Add(head[:40], []byte(volLogRecMagic))
	f.Fuzz(func(t *testing.T, a, b []byte) {
		if h, n, _, err := parseVolLogHead(a, vol, geo); err == nil && !bytes.Equal(h.encode(vol, geo), a[:n]) {
			t.Fatalf("header %s is not canonical", hex.EncodeToString(a))
		}
		if len(b) >= 8 { // give the checksum, which random input would never get right
			r, n, ok := parseVolLogRec(b, 0, geo)
			if !ok {
				b = bytes.Clone(b)
				binary.LittleEndian.PutUint32(b[4:], crc32.Update(0, castagnoliTable, b[8:]))
				r, n, ok = parseVolLogRec(b, 0, geo)
			}
			if ok && (n > len(b) || n != volRecHeader+16*len(r.rows)+len(r.blocks)*(8+4096) || len(r.data) != 4096*len(r.blocks)) {
				t.Fatalf("record of %d bytes: %d rows, %d blocks, %d data bytes", n, len(r.rows), len(r.blocks), len(r.data))
			}
		}
	})
}
