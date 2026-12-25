package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type d353State struct {
	m      manifestV1
	sh, mh []byte
}

func d353Digests(m manifestV1, sh, mh hash.Hash) error {
	if hex.EncodeToString(sh.Sum(nil)) != m.ObjectSHA256 || hex.EncodeToString(mh.Sum(nil)) != m.ETag {
		return fmt.Errorf("whole digest mismatch")
	}
	return nil
}
func d353Save(m manifestV1, sh, mh hash.Hash) (d353State, error) {
	if e := d353Digests(m, sh, mh); e != nil {
		return d353State{}, e
	}
	a, e := sh.(encoding.BinaryMarshaler).MarshalBinary()
	if e != nil {
		return d353State{}, e
	}
	b, e := mh.(encoding.BinaryMarshaler).MarshalBinary()
	if e != nil {
		return d353State{}, e
	}
	if m.resume == nil {
		return d353State{}, fmt.Errorf("actual native recorded state absent")
	}
	d := digestResumeOf(a, b, m.resume.open)
	if d == nil || *d != *m.resume {
		return d353State{}, fmt.Errorf("recorded state differs from independently verified stream")
	}
	return d353State{m, a, b}, nil
}
func d353Full(s *Store, m manifestV1) (d353State, error) {
	sh, mh := sha256.New(), md5.New()
	r := s.newManifestReaderAt(m)
	defer r.close()
	n, e := io.Copy(io.MultiWriter(sh, mh), io.NewSectionReader(r, 0, m.TotalLength))
	if e != nil || n != m.TotalLength {
		return d353State{}, fmt.Errorf("native full read: %d %v", n, e)
	}
	return d353Save(m, sh, mh)
}

// Reference for content identity only, not payload availability or a replacement
// for the native whole integrity audit. Local old state has been verified in
// full. Shared prefix chunk digests and lengths must match, and any old
// residual suffix is independently compared against the candidate bytes.
func d353Extend(s *Store, old d353State, m manifestV1) (d353State, int64, int64, int, error) {
	if m.TotalLength < old.m.TotalLength {
		return d353State{}, 0, 0, 0, fmt.Errorf("not append")
	}
	var prefix int64
	i := 0
	for i < len(old.m.Chunks) && i < len(m.Chunks) && old.m.Chunks[i] == m.Chunks[i] {
		prefix += m.Chunks[i].Length
		i++
	}
	tail := old.m.TotalLength - prefix
	if tail < 0 || tail > int64(2*cdcMaxChunkSize) {
		return d353State{}, 0, 0, i, fmt.Errorf("prefix not established; use full proof")
	}
	oldR := s.newManifestReaderAt(old.m)
	defer oldR.close()
	newR := s.newManifestReaderAt(m)
	defer newR.close()
	if tail > 0 {
		a, b := make([]byte, tail), make([]byte, tail)
		if n, e := oldR.ReadAt(a, prefix); e != nil || n != len(a) {
			return d353State{}, 0, 0, i, fmt.Errorf("old tail: %d %v", n, e)
		}
		if n, e := newR.ReadAt(b, prefix); e != nil || n != len(b) || !bytes.Equal(a, b) {
			return d353State{}, 0, 0, i, fmt.Errorf("candidate not same prefix")
		}
	}
	sh, mh := sha256.New(), md5.New()
	if e := sh.(encoding.BinaryUnmarshaler).UnmarshalBinary(old.sh); e != nil {
		return d353State{}, 0, 0, i, e
	}
	if e := mh.(encoding.BinaryUnmarshaler).UnmarshalBinary(old.mh); e != nil {
		return d353State{}, 0, 0, i, e
	}
	added := m.TotalLength - old.m.TotalLength
	n, e := io.Copy(io.MultiWriter(sh, mh), io.NewSectionReader(newR, old.m.TotalLength, added))
	if e != nil || n != added {
		return d353State{}, 0, 0, i, fmt.Errorf("new suffix %d %v", n, e)
	}
	st, e := d353Save(m, sh, mh)
	return st, added, 2*tail + added, i, e
}
func TestBacklogDigest353(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_302_ROOT")
	for _, f := range []struct{ name, path string }{{"cldr", "ingest84/corpus/real-cldr-crd-concat"}, {"elf", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"}} {
		t.Run(f.name, func(t *testing.T) {
			src, e := os.ReadFile(filepath.Join(root, f.path))
			if e != nil {
				t.Fatal(e)
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			size := 64<<20 + 17
			var readers []io.Reader
			for remaining := size; remaining > 0; {
				n := min(remaining, len(src))
				readers = append(readers, bytes.NewReader(src[:n]))
				remaining -= n
			}
			ent, e := s.appendObject(appendRequest{bucket: "b", key: "log", size: int64(size)}, io.MultiReader(readers...))
			if e != nil {
				t.Fatal(e)
			}
			entries := []*objectEntry{ent}
			for i, n := range []int{1, 63, 4093, 65539, 262147, 32769, 131073, 33, 1048577, 17, 8193, 262139} {
				off := i * 4096
				ent, e = s.appendObject(appendRequest{bucket: "b", key: "log", off: ent.size, size: int64(n)}, bytes.NewReader(src[off:off+n]))
				if e != nil {
					t.Fatal(e)
				}
				entries = append(entries, ent)
			}
			// Valid different object: ordinary native ingestion, independently verified.
			other := bytes.Clone(src)
			other[0] ^= 1
			var rr []io.Reader
			for remain := int(ent.size); remain > 0; {
				n := min(remain, len(other))
				rr = append(rr, bytes.NewReader(other[:n]))
				remain -= n
			}
			ctrl, e := s.appendObject(appendRequest{bucket: "b", key: "other", size: ent.size}, io.MultiReader(rr...))
			if e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			var manifests []manifestV1
			var meta time.Duration
			for _, en := range entries {
				at := time.Now()
				m, raw, e := s.readManifestSHA(en.manifestUUID, en.manifestSHA256)
				meta += time.Since(at)
				if e != nil || !isPagedManifest(raw) {
					t.Fatal("real paged manifest", e)
				}
				manifests = append(manifests, m)
			}
			base, e := d353Full(s, manifests[0])
			if e != nil {
				t.Fatal(e)
			}
			ctrlM, _, e := s.readManifestSHA(ctrl.manifestUUID, ctrl.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = d353Full(s, ctrlM); e != nil {
				t.Fatal(e)
			}
			if _, _, _, _, e = d353Extend(s, base, ctrlM); e == nil {
				t.Fatal("legitimate nonappend accepted")
			}
			for rot := 0; rot < 2; rot++ {
				old := base
				var fullWall, incWall time.Duration
				var fullBytes, incBytes, hashBytes, rows int64
				for _, m := range manifests[1:] {
					var a, b d353State
					full := func() {
						s.purgeReadCaches()
						at := time.Now()
						a, e = d353Full(s, m)
						fullWall += time.Since(at)
						if e != nil {
							t.Fatal(e)
						}
						fullBytes += m.TotalLength
					}
					inc := func() {
						s.purgeReadCaches()
						at := time.Now()
						var h, n int64
						var i int
						b, h, n, i, e = d353Extend(s, old, m)
						incWall += time.Since(at)
						if e != nil {
							t.Fatal(e)
						}
						hashBytes += h
						incBytes += n
						rows += int64(i)
					}
					if rot == 0 {
						full()
						inc()
					} else {
						inc()
						full()
					}
					if !bytes.Equal(a.sh, b.sh) || !bytes.Equal(a.mh, b.mh) {
						t.Fatal("independent native full digest-state identity")
					}
					old = b
				}
				t.Logf("family=%s rot=%d base_bytes=%d exact_appends=%d shared_rows=%d full_logical_read=%d resumed_logical_read=%d appended_hashed=%d full_wall=%s resumed_wall=%s full_manifest_expansion_wall=%s final_sha=%s", f.name, rot, size, len(manifests)-1, rows, fullBytes, incBytes, hashBytes, fullWall, incWall, meta, old.m.ObjectSHA256)
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", e, v.Issues)
			}
		})
	}
}
