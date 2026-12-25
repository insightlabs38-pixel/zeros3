package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

type ml376Prefix struct {
	bytes   []byte
	seq     uint64
	records int
}

func ml376Parse(raw []byte, base *VolumeRoot) (ml376Prefix, error) {
	if len(raw) == 0 {
		return ml376Prefix{}, errors.New("absent mirror")
	}
	h, n, seed, e := parseVolLogHead(raw, base.Volume, base.geo)
	if e != nil || h.base != base.Gen || h.prev != base.Parent {
		return ml376Prefix{}, errors.New("wrong native log identity")
	}
	valid := ml376Prefix{bytes: raw[:n], seq: h.seq}
	// Exactly the native record parser and monotonic sequence. Detect a valid
	// later record after an unreadable one rather than treating it as a tail.
	for n < len(raw) {
		r, k, ok := parseVolLogRec(raw[n:], seed, base.geo)
		if !ok {
			for at := n + 1; at < len(raw); {
				q := bytes.Index(raw[at:], []byte(volLogRecMagic))
				if q < 0 {
					break
				}
				at += q
				if rr, _, ok := parseVolLogRec(raw[at:], seed, base.geo); ok && rr.prev >= valid.seq {
					return ml376Prefix{}, errors.New("unreadable interior native record")
				}
				at++
			}
			break
		}
		if r.prev != valid.seq {
			return ml376Prefix{}, errors.New("native sequence discontinuity")
		}
		n += k
		valid.seq = r.seq
		valid.records++
		valid.bytes = raw[:n]
	}
	return valid, nil
}
func ml376Pick(a, b []byte, base *VolumeRoot, ack uint64, want [32]byte) (ml376Prefix, error) {
	va, ea := ml376Parse(a, base)
	vb, eb := ml376Parse(b, base)
	if ea == nil && eb == nil {
		n := min(len(va.bytes), len(vb.bytes))
		if !bytes.Equal(va.bytes[:n], vb.bytes[:n]) {
			return ml376Prefix{}, errors.New("divergent mirror histories")
		}
	}
	var best ml376Prefix
	if ea == nil {
		best = va
	}
	if eb == nil && vb.seq > best.seq {
		best = vb
	}
	if best.seq != ack || sha256.Sum256(best.bytes) != want {
		return ml376Prefix{}, errors.New("acknowledged prefix not recovered exactly")
	}
	return best, nil
}
func TestBacklogMirroredVolumeLog376(t *testing.T) {
	fixture, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_251_ROOT"), "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	base, e := s.VolumeCreate(2<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	var bundle bytes.Buffer
	if _, e = s.VolumeBundleExport(base.Volume, base.Gen, 0, &bundle); e != nil {
		t.Fatal(e)
	}
	d, e := s.VolumeOpenSession(base.Volume, base.Gen, [16]byte{1})
	if e != nil {
		t.Fatal(e)
	}
	want := make([]byte, 2<<20)
	var pieces [][]byte
	var prior int
	var seq uint64
	for i := range 128 {
		off := int64((i * 37 % 512) * 4096)
		p := fixture[1<<20+i*4096 : 1<<20+(i+1)*4096]
		if i%13 == 5 {
			if e = d.WriteZeroes(off, 4096); e != nil {
				t.Fatal(e)
			}
			clear(want[off : off+4096])
		} else {
			if _, e = d.WriteAt(p, off); e != nil {
				t.Fatal(e)
			}
			copy(want[off:off+4096], p)
		}
		if i%8 == 7 {
			seq, e = d.flush()
			if e != nil {
				t.Fatal(e)
			}
			if d.head.Gen != base.Gen || d.log == nil {
				t.Fatal("unexpected checkpoint during reference")
			}
			raw, e := os.ReadFile(s.volLogPath(base.Volume, base.Gen))
			if e != nil {
				t.Fatal(e)
			}
			n := int(d.log.size)
			pieces = append(pieces, bytes.Clone(raw[prior:n]))
			prior = n
		}
	}
	full := bytes.Join(pieces, nil)
	wantSHA := sha256.Sum256(full)
	native, e := s.VolumeLog(base.Volume)
	if e != nil || native.Sequence != seq || native.Records != len(pieces) {
		t.Fatal("native log receipt", native, e)
	}
	if e = d.Close(); e != nil {
		t.Fatal(e)
	}
	// Exercise the existing native recovery machinery from the verified mirror
	// rather than merely comparing log bytes.
	recover := func(name string, raw []byte) {
		t.Helper()
		dir := t.TempDir()
		dst, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		defer dst.Close()
		if _, e = dst.VolumeBundleImport(bytes.NewReader(bundle.Bytes()), false); e != nil {
			t.Fatal(e)
		}
		path := dst.volLogPath(base.Volume, base.Gen)
		if e = os.WriteFile(path, raw, 0600); e != nil {
			t.Fatal(e)
		}
		x, e := dst.VolumeOpenSession(base.Volume, base.Gen, [16]byte{2})
		if e != nil {
			t.Fatal("native recovery", name, e)
		}
		if _, n := x.Recovered(); n != seq {
			t.Fatal(name, "recovered sequence", n)
		}
		got := make([]byte, len(want))
		if n, e := x.ReadAt(got, 0); e != nil || n != len(got) || !bytes.Equal(got, want) {
			t.Fatal(name, "native recovered exact bytes", e)
		}
		if e = x.Close(); e != nil {
			t.Fatal(e)
		}
		q, _, e := dst.VolumeDigest(base.Volume, 0)
		if e != nil || q != sha256.Sum256(want) {
			t.Fatal(name, "published exact", e)
		}
		report, e := dst.Verify(true)
		if e != nil || !report.OK() {
			t.Fatal(name, e, report.Issues)
		}
	}
	truncated := full[:len(full)-len(pieces[len(pieces)-1])/2]
	damaged := bytes.Clone(full)
	damaged[len(pieces[0])+100] ^= 1
	for _, c := range []struct {
		name string
		a, b []byte
	}{
		{"primary absent", nil, full}, {"secondary absent", full, nil}, {"primary tail truncated", truncated, full}, {"secondary interior damaged", full, damaged},
	} {
		v, e := ml376Pick(c.a, c.b, base, seq, wantSHA)
		if e != nil || v.records != native.Records {
			t.Fatal(c.name, e)
		}
		recover(c.name, v.bytes)
	}
	if _, e = ml376Pick(truncated, truncated, base, seq, wantSHA); e == nil {
		t.Fatal("cannot claim lost acknowledged prefix")
	}
	// Local separate filesystem surfaces, not genuinely independent fault domains.
	primary := t.TempDir()
	other, e := os.MkdirTemp(os.Getenv("ZEROS3_MIRROR_EXT4_ROOT"), "mirror376-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(other)
	for _, parallel := range []bool{false, true} {
		p, e := os.OpenFile(filepath.Join(primary, fmt.Sprint(parallel)), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		q, e := os.OpenFile(filepath.Join(other, fmt.Sprint(parallel)), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		if e = syncDir(primary); e != nil {
			t.Fatal(e)
		}
		if e = syncDir(other); e != nil {
			t.Fatal(e)
		}
		do := func(f *os.File, b []byte) error {
			if n, e := f.Write(b); e != nil || n != len(b) {
				return fmt.Errorf("append %d: %w", n, e)
			}
			return syscall.Fdatasync(int(f.Fd()))
		}
		var ds []time.Duration
		start := time.Now()
		for _, b := range pieces {
			now := time.Now()
			if parallel {
				var a, bErr error
				var wg sync.WaitGroup
				wg.Add(2)
				go func() { defer wg.Done(); a = do(p, b) }()
				go func() { defer wg.Done(); bErr = do(q, b) }()
				wg.Wait()
				if e = errors.Join(a, bErr); e != nil {
					t.Fatal(e)
				}
			} else {
				if e = do(p, b); e != nil {
					t.Fatal(e)
				}
				if e = do(q, b); e != nil {
					t.Fatal(e)
				}
			}
			ds = append(ds, time.Since(now))
		}
		wall := time.Since(start)
		p.Close()
		q.Close()
		a, e := os.ReadFile(p.Name())
		if e != nil {
			t.Fatal(e)
		}
		b, e := os.ReadFile(q.Name())
		if e != nil {
			t.Fatal(e)
		}
		if !bytes.Equal(a, full) || !bytes.Equal(b, full) {
			t.Fatal("actual dual copy")
		}
		slices.Sort(ds)
		t.Logf("parallel=%v actual_native_records=%d acknowledged_sequence=%d per_copy_bytes=%d dual_copy_bytes=%d dual_sync_wall=%s median=%s p95=%s recovered_four_fault_cases=exact", parallel, len(pieces), seq, len(full), 2*len(full), wall, ds[len(ds)/2], ds[len(ds)*95/100])
	}
}
