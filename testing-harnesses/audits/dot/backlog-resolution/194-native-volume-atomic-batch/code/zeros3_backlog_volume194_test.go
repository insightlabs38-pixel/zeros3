package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestBacklogVolume194Apply(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	const bs = 4096
	v, e := s.VolumeCreate(4<<20, VolumeGeometry{})
	if e != nil {
		t.Fatal(e)
	}
	batch := func(expect uint64, body []byte) (*VolumeRoot, error) {
		w, e := s.VolumeOpenWriter(v.Volume, expect)
		if e != nil {
			return nil, e
		}
		defer w.Close()
		if e = volumeApplyStream(w, bytes.NewReader(body)); e != nil {
			return nil, e
		}
		return w.Commit()
	}
	var b bytes.Buffer
	b.WriteString("ZS3VOLBATCH1\n")
	const initialWrite = (2 << 20) + bs
	fmt.Fprintf(&b, "write 0 %d\n", initialWrite)
	b.Write(raw[:initialWrite])
	b.WriteString("zero 4096 4096\ndiscard 8192 4096\nresize 5242880\n")
	fmt.Fprintf(&b, "write 4194304 %d\n", bs)
	b.Write(raw[initialWrite : initialWrite+bs])
	b.WriteString("commit\n")
	v2, e := batch(v.Gen, b.Bytes())
	if e != nil || v2.Gen != v.Gen+1 || v2.Size != 5<<20 {
		t.Fatal(v2, e)
	}
	want := make([]byte, 5<<20)
	copy(want, raw[:initialWrite])
	clear(want[bs : 3*bs])
	copy(want[4<<20:], raw[initialWrite:initialWrite+bs])
	check := func(root *VolumeRoot, expected []byte) {
		r, e := s.VolumeOpenReader(root.Volume, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer r.Close()
		got := make([]byte, len(expected))
		n, e := r.ReadAt(got, 0)
		if e != nil || n != len(got) || !bytes.Equal(got, expected) {
			t.Fatal("volume mismatch", root.Gen, n, e)
		}
	}
	check(v, make([]byte, 4<<20))
	check(v2, want)
	r, e := s.VolumeOpenReader(v2.Volume, v2.Gen)
	if e != nil {
		t.Fatal(e)
	}
	var ext []VolumeExtent
	if e = r.Extents(func(x VolumeExtent) error { ext = append(ext, x); return nil }); e != nil {
		t.Fatal(e)
	}
	r.Close()
	if !slices.ContainsFunc(ext, func(x VolumeExtent) bool { return x.Zero && x.Off <= bs && x.Off+x.Len >= 2*bs }) {
		t.Fatal("explicit zero not retained")
	}
	if slices.ContainsFunc(ext, func(x VolumeExtent) bool { return x.Off < 3*bs && x.Off+x.Len > 2*bs }) {
		t.Fatal("discard not a hole")
	}
	// Valid native prefix edits are never committed by an incomplete batch.
	invalid := []string{
		"ZS3VOLBATCH1\nzero 0 4096\n",
		"ZS3VOLBATCH1\nzero 0 4096\nwrite 0 5\nab",
		"ZS3VOLBATCH1\nzero 0 4096\ncommit\ntrailing",
		"ZS3VOLBATCH1\nwrite 5242880 1\nxcommit\n",
		"ZS3VOLBATCH1\nresize -1\ncommit\n",
		"ZS3VOLBATCH1\n" + strings.Repeat("x", 5000) + "\ncommit\n",
		"ZS3VOLBATCH1\nzero 0 4096\nunknown\ncommit\n",
	}
	for i, body := range invalid {
		if _, e := batch(v2.Gen, []byte(body)); e == nil {
			t.Fatal("accepted invalid batch", i)
		}
		head, e := s.VolumeRootAt(v.Volume, 0)
		if e != nil || head.Gen != v2.Gen || head.commit != v2.commit {
			t.Fatal("invalid batch published", i, e)
		}
	}
	if _, e := batch(v.Gen, b.Bytes()); e == nil {
		t.Fatal("stale generation accepted")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	check(v2, want)
	gens, e := s.VolumeGenerations(v.Volume)
	if e != nil || len(gens) != 2 {
		t.Fatal("surprise generations", len(gens), e)
	}
	proof, e := s.Verify(true)
	if e != nil || !proof.OK() {
		t.Fatal(e, proof.Issues)
	}
	t.Logf("one durable new generation; %d refused batches plus stale generation left head exact", len(invalid))
}

func TestBacklogVolume194Economics(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	const count = 64
	const bs = 4096
	const size = 8 << 20
	for rep := 0; rep < 2; rep++ {
		for _, batch := range []bool{rep%2 == 1, rep%2 == 0} {
			t.Run(fmt.Sprintf("%d/%t", rep, batch), func(t *testing.T) {
				dir, e := os.MkdirTemp(root, "volume194-")
				if e != nil {
					t.Fatal(e)
				}
				defer os.RemoveAll(dir)
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer func() { s.Close() }()
				v, e := s.VolumeCreate(size, VolumeGeometry{})
				if e != nil {
					t.Fatal(e)
				}
				var body bytes.Buffer
				body.WriteString("ZS3VOLBATCH1\n")
				want := make([]byte, size)
				for i := range count {
					off := (i * 47 % (size / bs)) * bs
					q := raw[i*bs : (i+1)*bs]
					fmt.Fprintf(&body, "write %d %d\n", off, bs)
					body.Write(q)
					copy(want[off:off+bs], q)
				}
				body.WriteString("commit\n")
				start := time.Now()
				if batch {
					w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
					if e != nil {
						t.Fatal(e)
					}
					if e = volumeApplyStream(w, bytes.NewReader(body.Bytes())); e != nil {
						w.Close()
						t.Fatal(e)
					}
					v, e = w.Commit()
					w.Close()
					if e != nil {
						t.Fatal(e)
					}
				} else {
					for i := range count {
						w, e := s.VolumeOpenWriter(v.Volume, v.Gen)
						if e != nil {
							t.Fatal(e)
						}
						off := (i * 47 % (size / bs)) * bs
						q := raw[i*bs : (i+1)*bs]
						if n, e := w.WriteAt(q, int64(off)); e != nil || n != bs {
							w.Close()
							t.Fatal(n, e)
						}
						v, e = w.Commit()
						w.Close()
						if e != nil {
							t.Fatal(e)
						}
					}
				}
				elapsed := time.Since(start)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				var allocated int64
				if e = filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
					if e != nil {
						return e
					}
					if !d.IsDir() {
						i, e := d.Info()
						if e != nil {
							return e
						}
						if st, ok := i.Sys().(*syscall.Stat_t); ok {
							allocated += st.Blocks * 512
						}
					}
					return nil
				}); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				r, e := s.VolumeOpenReader(v.Volume, v.Gen)
				if e != nil {
					t.Fatal(e)
				}
				got := make([]byte, size)
				n, e := r.ReadAt(got, 0)
				r.Close()
				if e != nil || n != size || !bytes.Equal(got, want) {
					t.Fatal("final", n, e)
				}
				proof, e := s.Verify(true)
				if e != nil || !proof.OK() {
					t.Fatal(e, proof.Issues)
				}
				t.Logf("rep=%d batch=%t edits=%d generations=%d wall=%s settled_allocated_bytes=%d", rep, batch, count, v.Gen, elapsed, allocated)
			})
		}
	}
}
