package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func captureOK1623(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBacklogProtectCapture1653(t *testing.T) {
	// Existing native legacy layout test control, not read-only shared open.
	oldSegments := smallObjectSegments
	smallObjectSegments = false
	defer func() { smallObjectSegments = oldSegments }()
	t.Setenv("ZEROS3_PUBLICATION", "split")
	root := t.TempDir()
	s, err := OpenStore(root)
	captureOK1623(t, err)
	captureOK1623(t, s.CreateBucket("capture"))
	source, err := os.ReadFile("/tmp/zs-base203/zeros3.go")
	captureOK1623(t, err)
	for i := 0; i < 128; i++ {
		body := source[i*1031 : i*1031+1024+(i%19)*113]
		_, err = s.PutObject("capture", fmt.Sprintf("data/%04d", i), body, "application/octet-stream", nil)
		captureOK1623(t, err)
	}
	_, err = s.FileTreeCreate()
	captureOK1623(t, err)
	captureOK1623(t, s.Close())
	captureOK1623(t, protectInit(root, protInitOptions{M: 2}))
	s, err = OpenStore(root)
	captureOK1623(t, err)
	defer s.Close()
	mark := func() (*liveSet, error) {
		r, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		return r.liveSet(), nil
	}
	rep, err := s.protectSync(context.Background(), 0, mark, nil)
	captureOK1623(t, err)
	if rep.Meta == nil || !rep.Meta.Published || s.protMeta == nil || len(s.protMeta.ents) == 0 {
		t.Fatalf("native protection did not publish: %+v", rep)
	}
	old := map[string]*protMetaEnt{}
	have := map[[32]byte]uint64{}
	var names []string
	for i := range s.protMeta.ents {
		e := &s.protMeta.ents[i]
		if e.kind != protEntFile || e.size > protMetaPiece {
			continue
		}
		// Avoid journal append tails and files the original path captured as a prefix.
		if mendGrows(e.path) || e.path == "journal/visibility.log" {
			continue
		}
		if fi, err := os.Stat(filepath.Join(root, e.path)); err != nil || !fi.Mode().IsRegular() || fi.Size() != e.size {
			continue
		}
		old[e.path] = e
		for _, r := range e.rows {
			if r.pack != 0 {
				have[r.sum] = r.pack
			}
		}
		names = append(names, e.path)
	}
	if len(names) < 100 {
		t.Fatalf("not enough actual small native files: %d", len(names))
	}
	run := func(stock bool) ([]protMetaEnt, int64, time.Duration, uint64, uint64, uint64) {
		c := &protCapture{protPieces: &protPieces{rep: &protMetaReport{}, have: have, buf: make([]byte, protMetaPiece)}, ctx: context.Background(), root: root, old: map[string]*protMetaEnt{}, started: time.Now()}
		// Retain previous content witness while disabling the unchanged file shortcut.
		for k, o := range old {
			v := *o
			v.ctime = 0
			c.old[k] = &v
		}
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		i0, c0 := procRead1653(t)
		start := time.Now()
		for _, name := range names {
			f, e := os.Open(filepath.Join(root, name))
			captureOK1623(t, e)
			if stock {
				e = c.openStock1623(name, f)
			} else {
				e = c.open(name, f)
			}
			f.Close()
			captureOK1623(t, e)
		}
		elapsed := time.Since(start)
		i1, c1 := procRead1653(t)
		runtime.ReadMemStats(&b)
		return c.ents, c.rep.ReadBytes, elapsed, b.TotalAlloc - a.TotalAlloc, i1 - i0, c1 - c0
	}
	for i := 0; i < 6; i++ {
		var a, b []protMetaEnt
		var ar, br int64
		var at, bt time.Duration
		var aa, ba, ai, bi, ac, bc uint64
		if i%2 == 0 {
			a, ar, at, aa, ai, ac = run(true)
			b, br, bt, ba, bi, bc = run(false)
		} else {
			b, br, bt, ba, bi, bc = run(false)
			a, ar, at, aa, ai, ac = run(true)
		}
		if ar != br || len(a) != len(b) || !slices.EqualFunc(a, b, func(x, y protMetaEnt) bool { return x.same(&y) && slices.Equal(x.rows, y.rows) }) {
			t.Fatal("actual native rows differ")
		}
		t.Logf("capture1653 trial=%d files=%d read=%d stock_ns=%d candidate_ns=%d stock_alloc=%d candidate_alloc=%d stock_syscr=%d candidate_syscr=%d stock_rchar=%d candidate_rchar=%d", i, len(a), ar, at.Nanoseconds(), bt.Nanoseconds(), aa, ba, ai, bi, ac, bc)
	}
	// Real protected generation, reopen and whole-object/deep verification.
	r, err := s.Verify(true)
	captureOK1623(t, err)
	if !r.OK() {
		t.Fatal(r.Issues)
	}
	for _, i := range []int{0, 63, 127} {
		_, body, e := s.GetObject("capture", fmt.Sprintf("data/%04d", i))
		captureOK1623(t, e)
		if !bytes.Equal(body, source[i*1031:i*1031+1024+(i%19)*113]) {
			t.Fatal("body mismatch")
		}
	}
	t.Logf("capture1623 generation=%d metadata_files=%d bytes=%d read=%d", rep.Meta.Seq, rep.Meta.Files, rep.Meta.Bytes, rep.Meta.ReadBytes)
}

func TestBacklogProtectCaptureGeometry1653(t *testing.T) {
	root := t.TempDir()
	type input struct {
		name    string
		data    []byte
		prior   []protMetaRow
		invalid bool
		hole    bool
	}
	buf := bytes.Repeat([]byte{0x5a}, protMetaPiece)
	digest := sha256.Sum256(buf)
	rows := []protMetaRow{{n: int64(len(buf)), sum: digest, pack: 7}}
	for i, tc := range []input{
		{"unknown", buf, rows, false, false},
		{"unknown", buf, nil, false, false},
		{"unknown", nil, nil, false, false},
		{"unknown", make([]byte, protMetaPiece), nil, false, true},
		{"unknown", make([]byte, 4096), nil, false, false},
		{"FORMAT.json", []byte("{}"), nil, false, false},
		{"config.json", []byte("{"), nil, true, false},
		{"chunks/aa/" + fmt.Sprintf("%x", digest), buf, nil, false, false},
		{"chunks/aa/" + fmt.Sprintf("%x", sha256.Sum256(make([]byte, 4096))), make([]byte, 4096), nil, false, true},
		{"chunks/aa/" + fmt.Sprintf("%x", sha256.Sum256(nil)), nil, nil, false, false},
		{"unknown", buf, []protMetaRow{{n: int64(len(buf)), pack: 0}}, true, false},
	} {
		p := filepath.Join(root, fmt.Sprint(i))
		f, err := os.Create(p)
		captureOK1623(t, err)
		if tc.hole {
			captureOK1623(t, f.Truncate(int64(len(tc.data))))
		} else {
			_, err = f.Write(tc.data)
			captureOK1623(t, err)
		}
		have := map[[32]byte]uint64{sha256.Sum256(tc.data): 7}
		makeC := func() *protCapture {
			c := &protCapture{protPieces: &protPieces{rep: &protMetaReport{}, have: have, buf: make([]byte, protMetaPiece)}, ctx: context.Background(), old: map[string]*protMetaEnt{}, started: time.Now()}
			if tc.prior != nil {
				c.old[tc.name] = &protMetaEnt{path: tc.name, size: int64(len(tc.data)), rows: tc.prior}
			}
			return c
		}
		a, b := makeC(), makeC()
		ea, eb := a.openStock1623(tc.name, f), b.open(tc.name, f)
		f.Close()
		if (ea != nil) != tc.invalid || (eb != nil) != tc.invalid {
			t.Fatal(i, tc.name, ea, eb)
		}
		if tc.invalid {
			if !errors.Is(ea, errProtMetaDamaged) || !errors.Is(eb, errProtMetaDamaged) {
				t.Fatal(i, ea, eb)
			}
			continue
		}
		if len(a.ents) != 1 || len(b.ents) != 1 || !a.ents[0].same(&b.ents[0]) || !slices.Equal(a.ents[0].rows, b.ents[0].rows) || a.rep.ReadBytes != b.rep.ReadBytes {
			t.Fatal(i, strings.Split(tc.name, "/")[0], a.ents, b.ents, a.rep.ReadBytes, b.rep.ReadBytes)
		}
	}
}

func procRead1653(t *testing.T) (calls, bytes uint64) {
	t.Helper()
	b, e := os.ReadFile("/proc/self/io")
	captureOK1623(t, e)
	for _, line := range strings.Split(string(b), "\n") {
		p := strings.Fields(line)
		if len(p) != 2 {
			continue
		}
		if p[0] == "syscr:" || p[0] == "rchar:" {
			n, e := strconv.ParseUint(p[1], 10, 64)
			captureOK1623(t, e)
			if p[0] == "syscr:" {
				calls = n
			} else {
				bytes = n
			}
		}
	}
	if calls == 0 || bytes == 0 {
		t.Fatal("kernel process read counters unavailable")
	}
	return
}
