package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const ma366UUID = "00000000-0000-0000-0000-000000000366"

func ma366ReuseFixture(t testing.TB, n int) (*bundleImporter, string, []byte) {
	t.Helper()
	d := t.TempDir()
	path := filepath.Join(d, "manifests")
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(path, ma366UUID+".json")
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*73 + i/1024)
	}
	if err := os.WriteFile(p, b, 0600); err != nil {
		t.Fatal(err)
	}
	return &bundleImporter{s: &Store{root: d}}, p, b
}

type ma366End struct{ err error }

func (r ma366End) Read(p []byte) (int, error) { return 0, r.err }
func TestMA366BundleManifestCollision(t *testing.T) {
	defer func() { ma366Mode = 0 }()
	im, p, src := ma366ReuseFixture(t, 96<<10)
	for _, mode := range []int{0, 1, 2} {
		ma366Mode = mode
		if err := im.manifest(ma366UUID, src); err != nil {
			t.Fatal(mode, err)
		}
		for _, at := range []int{0, 32768, len(src) - 1} {
			other := bytes.Clone(src)
			other[at] ^= 1
			if err := im.manifest(ma366UUID, other); err == nil || !strings.Contains(err.Error(), "identity collision") {
				t.Fatal(mode, at, err)
			}
		}
		if err := im.manifest(ma366UUID, src[:len(src)-1]); err == nil {
			t.Fatal("short input accepted")
		}
		if err := im.manifest(ma366UUID, append(bytes.Clone(src), 1)); err == nil {
			t.Fatal("long input accepted")
		}
		got, err := os.ReadFile(p)
		if err != nil || !bytes.Equal(got, src) {
			t.Fatal("existing source modified", err)
		}
	}
	witness := errors.New("late reader failure")
	r := io.MultiReader(bytes.NewBufferString("bad"), ma366End{witness})
	if same, err := bundleExactRead366(r, []byte("good"), make([]byte, 2)); same || !errors.Is(err, witness) {
		t.Fatal("lost late read error", same, err)
	}
}
func BenchmarkMA366BundleReuse(b *testing.B) {
	defer func() { ma366Mode = 0 }()
	for _, n := range []int{1024, 65536, 1048576, 4194304} {
		im, _, src := ma366ReuseFixture(b, n)
		for _, mode := range []int{0, 1, 2} {
			ma366Mode = mode
			b.Run(fmt.Sprintf("%d/%d", n, mode), func(b *testing.B) {
				b.ReportAllocs()
				if err := im.manifest(ma366UUID, src); err != nil {
					b.Fatal(err)
				}
				b.SetBytes(int64(n))
				for b.Loop() {
					if err := im.manifest(ma366UUID, src); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
