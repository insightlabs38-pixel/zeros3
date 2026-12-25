package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

type rl373Event struct {
	typ, op byte
	id      string
	gen     uint64
	raw     []byte
}

func (e rl373Event) key() string { return fmt.Sprintf("%d-%s-%016x", e.typ, e.id, e.gen) }
func rl373Encode(e rl373Event, seq uint64, prev [32]byte) ([]byte, [32]byte) {
	payload := binary.LittleEndian.AppendUint64(nil, seq)
	payload = append(payload, e.typ, e.op)
	payload = append(payload, prev[:]...)
	if e.op == 1 {
		payload = append(payload, e.raw...)
	} else {
		payload = append(payload, e.id...)
		payload = binary.LittleEndian.AppendUint64(payload, e.gen)
	}
	sum := sha256.Sum256(payload)
	body := binary.LittleEndian.AppendUint32(nil, uint32(len(payload)+32))
	body = append(body, payload...)
	body = append(body, sum[:]...)
	return body, sum
}
func rl373Replay(in []byte) (map[string][]byte, int, error) {
	out := map[string][]byte{}
	var prev [32]byte
	var count int
	for len(in) > 0 {
		if len(in) < 4 {
			return out, count, nil
		}
		n := int(binary.LittleEndian.Uint32(in))
		if n < 74 || n > volRootMaxSize+74 {
			return nil, count, errors.New("record size")
		}
		if n > len(in)-4 {
			return out, count, nil
		}
		b := in[4 : 4+n]
		in = in[4+n:]
		p := b[:n-32]
		sum := sha256.Sum256(p)
		if !bytes.Equal(sum[:], b[n-32:]) || binary.LittleEndian.Uint64(p) != uint64(count+1) || !bytes.Equal(p[10:42], prev[:]) {
			return nil, count, errors.New("root journal receipt")
		}
		prev = sum
		count++
		typ, op := p[8], p[9]
		data := p[42:]
		var id string
		var gen uint64
		if typ != 1 && typ != 2 {
			return nil, count, errors.New("root type")
		}
		switch op {
		case 1:
			if typ == 1 {
				r, e := parseVolumeRoot(data)
				if e != nil {
					return nil, count, e
				}
				id, gen = r.Volume, r.Gen
			} else {
				r, e := parseFileTreeRoot(data)
				if e != nil {
					return nil, count, e
				}
				id, gen = r.Tree, r.Gen
			}
		case 2:
			if len(data) != 44 {
				return nil, count, errors.New("tombstone length")
			}
			id = string(data[:36])
			gen = binary.LittleEndian.Uint64(data[36:])
			if !validSnapshotUUID(id) || gen == 0 {
				return nil, count, errors.New("tombstone identity")
			}
		default:
			return nil, count, errors.New("record operation")
		}
		key := rl373Event{typ: typ, id: id, gen: gen}.key()
		if op == 1 {
			if _, ok := out[key]; ok {
				return nil, count, errors.New("duplicate root")
			}
			out[key] = bytes.Clone(data)
		} else {
			if _, ok := out[key]; !ok {
				return nil, count, errors.New("missing deleted root")
			}
			delete(out, key)
		}
	}
	return out, count, nil
}
func rl373Equal(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if !bytes.Equal(v, b[k]) {
			return false
		}
	}
	return true
}
func rl373Physical(t *testing.T, p string) int64 {
	t.Helper()
	var n int64
	e := filepath.WalkDir(p, func(_ string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		n += i.Sys().(*syscall.Stat_t).Blocks * 512
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return n
}
func TestBacklogRootLog373(t *testing.T) {
	fixture, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var events []rl373Event
	addVol := func(r *VolumeRoot) {
		events = append(events, rl373Event{typ: 1, op: 1, id: r.Volume, gen: r.Gen, raw: bytes.Clone(r.raw)})
	}
	addTree := func(r *FileTreeRoot) {
		events = append(events, rl373Event{typ: 2, op: 1, id: r.Tree, gen: r.Gen, raw: bytes.Clone(r.raw)})
	}
	v, e := s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	addVol(v)
	f, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	addTree(f)
	vw, e := s.VolumeOpenWriter(v.Volume, v.Gen)
	if e != nil {
		t.Fatal(e)
	}
	tw, e := s.FileTreeOpen(f.Tree, f.Gen)
	if e != nil {
		t.Fatal(e)
	}
	file, e := tw.OpenFile("data", os.O_CREATE|os.O_RDWR, 0644)
	if e != nil {
		t.Fatal(e)
	}
	for i := range 128 {
		off := int64((i * 13 % 256) * 4096)
		p := fixture[1<<20+i*4096 : 1<<20+(i+1)*4096]
		if _, e = vw.WriteAt(p, off); e != nil {
			t.Fatal(e)
		}
		v, e = vw.Commit()
		if e != nil {
			t.Fatal(e)
		}
		addVol(v)
		if _, e = file.WriteAt(p, off); e != nil {
			t.Fatal(e)
		}
		f, e = tw.Commit()
		if e != nil {
			t.Fatal(e)
		}
		addTree(f)
	}
	file.Close()
	tw.Close()
	vw.Close()
	for i := 1; i <= 96; i++ {
		gen := uint64(i)
		if e = s.VolumeDeleteGeneration(v.Volume, gen); e != nil {
			t.Fatal(e)
		}
		events = append(events, rl373Event{typ: 1, op: 2, id: v.Volume, gen: gen})
		if e = s.FileTreeDeleteGeneration(f.Tree, gen); e != nil {
			t.Fatal(e)
		}
		events = append(events, rl373Event{typ: 2, op: 2, id: f.Tree, gen: gen})
	}
	native := map[string][]byte{}
	for i, k := range []*rootKind{volumeKind, fileTreeKind} {
		id := v.Volume
		if i == 1 {
			id = f.Tree
		}
		gens, e := s.rootGenerations(k, id)
		if e != nil {
			t.Fatal(e)
		}
		for _, gen := range gens {
			b, e := os.ReadFile(s.rootPath(k, id, gen))
			if e != nil {
				t.Fatal(e)
			}
			native[rl373Event{typ: byte(i + 1), id: id, gen: gen}.key()] = b
		}
	}
	check, e := s.Verify(true)
	if e != nil || !check.OK() {
		t.Fatal(e, check.Issues)
	}
	var wire []byte
	offsets := []int{0}
	var prev [32]byte
	for i, r := range events {
		b, h := rl373Encode(r, uint64(i+1), prev)
		prev = h
		wire = append(wire, b...)
		offsets = append(offsets, len(wire))
	}
	out, c, e := rl373Replay(wire)
	if e != nil || c != len(events) || !rl373Equal(out, native) {
		t.Fatal("full replay", e, c, len(out), len(native))
	}
	// Every truncation position in representative records retains the preceding exact prefix.
	for _, i := range []int{0, 1, 17, 128, 257, len(events) - 1} {
		want, n, e := rl373Replay(wire[:offsets[i]])
		if e != nil || n != i {
			t.Fatal(e, n)
		}
		for pos := offsets[i]; pos < offsets[i+1]; pos++ {
			got, n, e := rl373Replay(wire[:pos])
			if e != nil || n != i || !rl373Equal(got, want) {
				t.Fatal("tail cut", i, pos, n, e)
			}
		}
	}
	// Complete damaged record refuses rather than silently skipping.
	bad := bytes.Clone(wire)
	bad[offsets[17]+30] ^= 1
	if _, _, e = rl373Replay(bad); e == nil {
		t.Fatal("damaged record accepted")
	}
	for _, where := range []string{os.TempDir(), os.Getenv("ZEROS3_ROOTLOG_EXT4_ROOT")} {
		if where == "" {
			continue
		}
		dir, e := os.MkdirTemp(where, "rootlog373-")
		if e != nil {
			t.Fatal(e)
		}
		files := filepath.Join(dir, "files")
		if e = os.Mkdir(files, 0700); e != nil {
			t.Fatal(e)
		}
		logdir := filepath.Join(dir, "log")
		if e = os.Mkdir(logdir, 0700); e != nil {
			t.Fatal(e)
		}
		if e = syncDir(dir); e != nil {
			t.Fatal(e)
		}
		// Root file arm follows actual native fsync, rename and directory sync.
		start := time.Now()
		var writeTimes []time.Duration
		var fileAt int64
		for _, r := range events {
			now := time.Now()
			name := filepath.Join(files, r.key())
			if r.op == 1 {
				q, e := os.CreateTemp(files, "stage-")
				if e != nil {
					t.Fatal(e)
				}
				if n, e := q.Write(r.raw); n != len(r.raw) || e != nil {
					t.Fatal(n, e)
				}
				if e = q.Sync(); e != nil {
					t.Fatal(e)
				}
				if e = q.Close(); e != nil {
					t.Fatal(e)
				}
				if e = os.Rename(q.Name(), name); e != nil {
					t.Fatal(e)
				}
				if e = syncDir(files); e != nil {
					t.Fatal(e)
				}
				writeTimes = append(writeTimes, time.Since(now))
			} else {
				if e = os.Remove(name); e != nil {
					t.Fatal(e)
				}
				if e = syncDir(files); e != nil {
					t.Fatal(e)
				}
			}
			if r.op == 1 {
				fileAt += int64(len(r.raw))
			}
		}
		fw := time.Since(start)
		fileBytes := rl373Physical(t, files)
		// One append barrier per publication; creation directory barrier charged separately.
		path := filepath.Join(logdir, "roots.log")
		q, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		if e = syncDir(logdir); e != nil {
			t.Fatal(e)
		}
		start = time.Now()
		var logTimes []time.Duration
		for i, r := range events {
			now := time.Now()
			p := wire[offsets[i]:offsets[i+1]]
			if n, e := q.Write(p); n != len(p) || e != nil {
				t.Fatal(n, e)
			}
			if e = q.Sync(); e != nil {
				t.Fatal(e)
			}
			if r.op == 1 {
				logTimes = append(logTimes, time.Since(now))
			}
		}
		lw := time.Since(start)
		if e = q.Close(); e != nil {
			t.Fatal(e)
		}
		logBytes := rl373Physical(t, logdir)
		got, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(got, wire) {
			t.Fatal("actual log", e)
		}
		replay, n, e := rl373Replay(got)
		if e != nil || n != len(events) || !rl373Equal(replay, native) {
			t.Fatal("actual log replay", e)
		}
		for k, v := range native {
			b, e := os.ReadFile(filepath.Join(files, k))
			if e != nil || !bytes.Equal(b, v) {
				t.Fatal("actual file", e)
			}
		}
		// median from actual root publication only, deletion time included in total.
		slices.Sort(writeTimes)
		slices.Sort(logTimes)
		var stat syscall.Statfs_t
		syscall.Statfs(dir, &stat)
		t.Logf("fs_type=%x root_puts=%d events=%d live=%d original_root_bytes=%d log_bytes=%d root_files_physical=%d append_log_physical=%d files_total_wall=%s log_total_wall=%s put_median_files=%s put_median_log=%s", stat.Type, len(writeTimes), len(events), len(native), fileAt, len(wire), fileBytes, logBytes, fw, lw, writeTimes[len(writeTimes)/2], logTimes[len(logTimes)/2])
		if e = os.RemoveAll(dir); e != nil {
			t.Fatal(e)
		}
	}
}
