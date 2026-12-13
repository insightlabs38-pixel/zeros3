package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type ma2708Sample struct {
	Lane, Arm     string
	Pair          int
	WallNS, CPUNS int64
	Bytes         int64
}

func ma2708Corpus(t *testing.T) (string, string, string) {
	t.Helper()
	dir := t.TempDir()
	st, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	if e = st.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	f, e := os.Open(os.Getenv("MA2708_CMAKE"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	for n := 0; n < 1900; {
		h, e := tr.Next()
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || h.Size < 1 || h.Size > 32768 {
			continue
		}
		data, e := io.ReadAll(tr)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = st.PutObject("b", h.Name, data, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
		n++
	}
	for i := 0; i < 4; i++ {
		body := bytes.Repeat([]byte{byte(i * 11), byte(i * 31), 2, 4, 8}, 48<<10)
		if _, e = st.PutObject("b", "large-"+string(rune('a'+i)), body, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	capture := func() string {
		entries, e := st.captureSnapshotEntries("b", "")
		if e != nil {
			t.Fatal(e)
		}
		id := newUUIDv7()
		if e = st.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
			t.Fatal(e)
		}
		return id
	}
	base := capture()
	r := rand.New(rand.NewPCG(2708, 29))
	patch := make([]byte, 81<<10)
	for i := range patch {
		patch[i] = byte(r.IntN(256))
	}
	if _, e = st.PutObject("b", "one-changed-large", patch, "application/octet-stream", nil); e != nil {
		t.Fatal(e)
	}
	target := capture()
	return dir, base, target
}

func ma2708Exec(t *testing.T, exe, root, target, base, out, comp string) (ma2708Sample, [32]byte, BundleStats) {
	t.Helper()
	args := []string{"bundle", "export", "-store", root, "-snapshot", target, "-out", out, "-compression", comp, "-json"}
	if base != "" {
		args = append(args, "-base-snapshot", base, "-changes-only")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	start := time.Now()
	c := exec.CommandContext(ctx, exe, args...)
	raw, e := c.Output()
	wall := time.Since(start)
	if e != nil {
		if exit, ok := e.(*exec.ExitError); ok {
			t.Fatal(e, string(exit.Stderr))
		}
		t.Fatal(e)
	}
	ps := c.ProcessState
	var stat BundleStats
	if e = json.Unmarshal(raw, &stat); e != nil {
		t.Fatal(e, string(raw))
	}
	f, e := os.Open(out)
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	n, e := io.Copy(h, f)
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Remove(out); e != nil {
		t.Fatal(e)
	}
	if n != stat.BundleBytes {
		t.Fatal(n, stat.BundleBytes)
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return ma2708Sample{WallNS: wall.Nanoseconds(), CPUNS: (ps.UserTime() + ps.SystemTime()).Nanoseconds(), Bytes: n}, sum, stat
}
func TestMA2708PairedBundleCLIs(t *testing.T) {
	before, after := os.Getenv("MA2708_BEFORE"), os.Getenv("MA2708_AFTER")
	for _, exe := range []string{before, after} {
		if _, e := os.Stat(exe); e != nil {
			t.Fatal(e)
		}
	}
	root, base, target := ma2708Corpus(t)
	out := filepath.Join(t.TempDir(), "export")
	var samples []ma2708Sample
	for _, l := range []struct{ name, target, base, comp string }{
		{"full-raw", target, "", "off"}, {"full-auto", target, "", "auto"},
		{"delta-unchanged", base, base, "auto"}, {"delta-small-change", target, base, "auto"},
	} {
		_, digest, want := ma2708Exec(t, before, root, l.target, l.base, out, l.comp)
		_, b, bs := ma2708Exec(t, after, root, l.target, l.base, out, l.comp)
		if b != digest || !reflect.DeepEqual(bs, want) {
			t.Fatal(l.name, b, digest, bs, want)
		}
		for i := 0; i < 8; i++ {
			arms := []struct{ name, exe string }{{"before", before}, {"after", after}}
			if i%2 == 1 {
				arms[0], arms[1] = arms[1], arms[0]
			}
			for _, a := range arms {
				s, d, stat := ma2708Exec(t, a.exe, root, l.target, l.base, out, l.comp)
				if d != digest || !reflect.DeepEqual(stat, want) {
					t.Fatal(l.name, a.name, i, d, digest, stat, want)
				}
				s.Arm = a.name
				s.Lane = l.name
				s.Pair = i
				samples = append(samples, s)
				raw, _ := json.Marshal(s)
				t.Logf("MA2708 %s", raw)
			}
		}
	}
	raw, e := json.MarshalIndent(samples, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(os.Getenv("MA2708_RESULT"), raw, 0600); e != nil {
		t.Fatal(e)
	}
}
