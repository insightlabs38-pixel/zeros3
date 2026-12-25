package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type oz1055File struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	SHA  string `json:"sha"`
}

func TestBacklogOCIZstd1055(t *testing.T) {
	p := os.Getenv("ZEROS3_BACKLOG_1055_ROOT")
	base := "/tmp/zs-oci1055-corpus/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	raw, e := os.ReadFile(base + ".zst")
	if e != nil {
		t.Fatal(e)
	}
	plain, e := os.ReadFile(base + ".tar")
	if e != nil {
		t.Fatal(e)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff" || fmt.Sprintf("%x", sha256.Sum256(plain)) != "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4" {
		t.Fatal("public descriptor/config DiffID")
	}
	var b, u, q bytes.Buffer
	start := time.Now()
	r, e := repZSParse(bytes.NewReader(raw), &b, &u, repZSOptions{repZSLimits: repZstdLimits()})
	if e != nil {
		t.Fatal(e)
	}
	dt := time.Since(start)
	if !bytes.Equal(b.Bytes(), plain) {
		t.Fatal("native plain")
	}
	start = time.Now()
	n, e := repZSReplay(&q, r.Raw, bytes.NewReader(u.Bytes()), bytes.NewReader(plain), repZstdLimits())
	if e != nil || n != int64(len(raw)) || !bytes.Equal(q.Bytes(), raw) {
		t.Fatal("native exact skippable replay", e, n)
	}
	t.Logf("ocizstd1055 native frames=%d skippable=%d blocks=%v raw=%d plain=%d skeleton=%d units=%d parse_ns=%d replay_ns=%d", r.Stats.Frames, r.Stats.Skippable, r.Stats.Blocks, len(raw), len(plain), len(r.Raw), u.Len(), dt, time.Since(start))
	var expected []oz1055File
	x, e := os.ReadFile(filepath.Join(p, "tar-file-receipts.json"))
	if e != nil || json.Unmarshal(x, &expected) != nil {
		t.Fatal("independent tar index")
	}
	var got []oz1055File
	tr := tar.NewReader(bytes.NewReader(b.Bytes()))
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA {
			continue
		}
		hh := sha256.New()
		n, e := io.Copy(hh, tr)
		if e != nil || n != h.Size {
			t.Fatal("tar body", e)
		}
		got = append(got, oz1055File{h.Name, h.Size, fmt.Sprintf("%x", hh.Sum(nil))})
	}
	if !slices.Equal(expected, got) {
		t.Fatalf("tar file index differs %d/%d", len(expected), len(got))
	}
	t.Logf("ocizstd1055 exact_tar_files=%d", len(got))
	for _, explicit := range []bool{false, true} {
		t.Run(fmt.Sprint("explicit-", explicit), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.repEnsure()
			b := s.newRepBuilder(int64(len(raw)), nil, nil)
			defer b.close()
			b.depth = 1
			b.seek = true
			b.canon = &repCanon{}
			defer b.canon.close()
			b.zstdExplicit = explicit
			start := time.Now()
			rp, e := b.encodeZstd(bytes.NewReader(raw), int64(len(raw)))
			if e != nil {
				if errors.Is(e, errRepUnsupported) || errors.Is(e, errRepLimit) {
					t.Logf("ocizstd1055 native builder explicit=%t refused=%v", explicit, e)
					return
				}
				t.Fatal(e)
			}
			id, e := b.finishRep(rp)
			if e != nil {
				t.Fatal(e)
			}
			if e = b.flush(); e != nil {
				t.Fatal(e)
			}
			if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
				t.Fatal("native representation original proof", e)
			}
			build := time.Since(start)
			if b.canon.File == nil || b.canon.Size != int64(len(plain)) || b.canon.SHA != sha256.Sum256(plain) {
				t.Fatal("canonical DiffID")
			}
			c := b.env.call(id, rp, 1, nil, io.Discard)
			var out bytes.Buffer
			start = time.Now()
			if e = c.writeMemberAt(len(rp.Members)-1, &out); e != nil || !bytes.Equal(out.Bytes(), plain) {
				t.Fatal("native canonical body exact", e)
			}
			bodytime := time.Since(start)
			b.env.Cache = newRepReadCache(8 << 20)
			c = b.env.call(id, rp, 1, nil, io.Discard)
			seek, e := repSeekerOf(c)
			if e != nil || seek == nil {
				t.Fatal("compressed range", e)
			}
			start = time.Now()
			for j := 0; j < 12; j++ {
				off := int64(j) * int64(len(raw)-4096) / 11
				var buf bytes.Buffer
				if e = seek.readRange(c, off, 4096, &buf); e != nil || !bytes.Equal(buf.Bytes(), raw[off:off+4096]) {
					t.Fatal("original compressed range", j, e)
				}
			}
			t.Logf("ocizstd1055 native builder explicit=%t accepted build_and_proof_ns=%d canonical_read_ns=%d compressed_12_range_ns=%d rep_members=%d recipe=%d", explicit, build, bodytime, time.Since(start), len(rp.Members), len(rp.Recipe))
		})
	}
}
