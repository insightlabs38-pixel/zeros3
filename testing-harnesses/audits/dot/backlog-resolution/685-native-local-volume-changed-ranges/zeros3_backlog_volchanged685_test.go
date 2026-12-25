package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"strconv"
	"testing"
)

func nativeChanged685Read(t *testing.T, r *VolumeReader) []byte {
	t.Helper()
	b := make([]byte, r.Size())
	n, e := r.ReadAt(b, 0)
	if e != nil && e != io.EOF || n != len(b) {
		t.Fatal(n, e)
	}
	return b
}
func nativeChanged685Check(t *testing.T, now, base *VolumeReader) []VolumeChangedRange {
	t.Helper()
	old, newb := nativeChanged685Read(t, base), nativeChanged685Read(t, now)
	var got []VolumeChangedRange
	if e := now.ChangedExtents(base, func(x VolumeChangedRange) error {
		if x.Off < 0 || x.Len <= 0 || x.Off+x.Len > now.Size() || len(got) > 0 && got[len(got)-1].Off+got[len(got)-1].Len >= x.Off {
			t.Fatal("range contract", x, got)
		}
		got = append(got, x)
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	covered := func(i int) bool {
		for _, x := range got {
			if int64(i) >= x.Off && int64(i) < x.Off+x.Len {
				return true
			}
		}
		return false
	}
	for i, b := range newb {
		if (i >= len(old) || old[i] != b) && !covered(i) {
			t.Fatal("false negative", i, got)
		}
	}
	return got
}
func TestBacklogVolumeChangedResize685(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root, e := s.VolumeCreate(3*4096+13, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.VolumeOpenWriter(root.Volume, 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.WriteAt(bytes.Repeat([]byte{31}, 4096), 0); e != nil {
		t.Fatal(e)
	}
	if _, e = w.WriteAt([]byte("tail-13-bytes"), 3*4096); e != nil {
		t.Fatal(e)
	}
	a, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Resize(5*4096 + 29); e != nil {
		t.Fatal(e)
	}
	if _, e = w.WriteAt(bytes.Repeat([]byte{92}, 4096), 4*4096); e != nil {
		t.Fatal(e)
	}
	if _, e = w.WriteAt([]byte("changed"), 123); e != nil {
		t.Fatal(e)
	}
	b, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Resize(2*4096 + 7); e != nil {
		t.Fatal(e)
	}
	c, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	base, e := s.VolumeOpenReader(a.Volume, a.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer base.Close()
	grow, e := s.VolumeOpenReader(b.Volume, b.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer grow.Close()
	shrink, e := s.VolumeOpenReader(c.Volume, c.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer shrink.Close()
	if x := nativeChanged685Check(t, grow, base); len(x) == 0 {
		t.Fatal("missing actual growth changes")
	}
	nativeChanged685Check(t, shrink, grow)
	if x := nativeChanged685Check(t, base, base); len(x) != 0 {
		t.Fatal("same immutable root", x)
	}
	stop := errors.New("stop consumer")
	count := 0
	if e = grow.ChangedExtents(base, func(x VolumeChangedRange) error { count++; return stop }); !errors.Is(e, stop) || count != 1 {
		t.Fatal("callback stop", count, e)
	}
	other, e := s.VolumeCreate(4096, VolumeGeometry{Block: 8192, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	o, e := s.VolumeOpenReader(other.Volume, other.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer o.Close()
	if x := nativeChanged685Check(t, grow, o); len(x) != 1 || x[0] != (VolumeChangedRange{0, grow.Size()}) {
		t.Fatal("different geometry conservative whole", x)
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep", e, v.Issues)
	}
}
func TestBacklogVolumeChangedCLIChild685(t *testing.T) {
	if os.Getenv("ZEROS3_BACKLOG_685_CHILD") != "1" {
		return
	}
	for i, x := range os.Args {
		if x == "--" {
			runVolume(os.Args[i+1:])
			os.Exit(0)
		}
	}
	t.Fatal("child arguments")
}
func TestBacklogVolumeChangedCLI685(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	a, e := s.VolumeCreate(4*4096, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.VolumeOpenWriter(a.Volume, 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = w.WriteAt(bytes.Repeat([]byte{91}, 4096), 4096); e != nil {
		t.Fatal(e)
	}
	b, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	s.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogVolumeChangedCLIChild685$", "--", "changed", "-store", dir, "-base", strconv.FormatUint(a.Gen, 10), "-gen", strconv.FormatUint(b.Gen, 10), a.Volume)
	cmd.Env = append(os.Environ(), "ZEROS3_BACKLOG_685_CHILD=1")
	out, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatal(e, string(out))
	}
	d := json.NewDecoder(bytes.NewReader(out))
	var h struct {
		Volume         string
		BaseGen        uint64 `json:"base_generation"`
		Gen            uint64 `json:"generation"`
		Size           int64
		BaseSize       int64  `json:"base_size"`
		BaseCommitment string `json:"base_commitment"`
		Commitment     string
	}
	if e = d.Decode(&h); e != nil || h.Volume != a.Volume || h.BaseGen != a.Gen || h.Gen != b.Gen || h.BaseSize != a.Size || h.Size != b.Size || len(h.BaseCommitment) != 64 || len(h.Commitment) != 64 {
		t.Fatal("exact CLI root receipt", h, e, string(out))
	}
	var x VolumeChangedRange
	if e = d.Decode(&x); e != nil || x != (VolumeChangedRange{4096, 4096}) {
		t.Fatal("exact CLI changed interval", x, e)
	}
	if e = d.Decode(&x); e != io.EOF {
		t.Fatal("unexpected trailing CLI record", e)
	}
}
