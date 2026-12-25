package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type imageRecipe1093 struct {
	Version  int
	Format   string
	HostSize int64  `json:"host_size"`
	HostSHA  string `json:"host_sha"`
	RawSize  int64  `json:"raw_size"`
	RawSHA   string `json:"raw_sha"`
	Refs     [][3]int64
	Metadata [][]json.RawMessage
}
type imageReceipt1093 struct {
	Volume string
	Gen    uint64
	Commit [32]byte
	RawSHA string
}

func restoreImage1093(r io.ReaderAt, rec imageRecipe1093) ([]byte, error) {
	if rec.Version != 1 || rec.HostSize <= 0 || rec.HostSize > 8<<20 || rec.RawSize <= 0 || rec.RawSize > 8<<20 {
		return nil, fmt.Errorf("shape")
	}
	out := make([]byte, rec.HostSize)
	type span struct{ lo, hi int64 }
	var spans []span
	valid := func(o, n, limit int64) bool { return o >= 0 && n > 0 && o <= limit && n <= limit-o }
	for _, x := range rec.Refs {
		h, p, n := x[0], x[1], x[2]
		if !valid(h, n, rec.HostSize) || !valid(p, n, rec.RawSize) {
			return nil, fmt.Errorf("reference bound")
		}
		if got, e := r.ReadAt(out[h:h+n], p); e != nil || int64(got) != n {
			return nil, fmt.Errorf("reference read %d %v", got, e)
		}
		spans = append(spans, span{h, h + n})
	}
	for _, x := range rec.Metadata {
		if len(x) != 3 {
			return nil, fmt.Errorf("metadata shape")
		}
		var h, n int64
		var b64 string
		if json.Unmarshal(x[0], &h) != nil || json.Unmarshal(x[1], &n) != nil || json.Unmarshal(x[2], &b64) != nil || !valid(h, n, rec.HostSize) {
			return nil, fmt.Errorf("metadata bound")
		}
		b, e := base64.StdEncoding.DecodeString(b64)
		if e != nil {
			return nil, e
		}
		zr, e := zlib.NewReader(bytes.NewReader(b))
		if e != nil {
			return nil, e
		}
		data, e := io.ReadAll(io.LimitReader(zr, n+1))
		ce := zr.Close()
		if e != nil || ce != nil || int64(len(data)) != n {
			return nil, fmt.Errorf("metadata decode")
		}
		copy(out[h:h+n], data)
		spans = append(spans, span{h, h + n})
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].lo < spans[j].lo })
	var at int64
	for _, s := range spans {
		if s.lo != at {
			return nil, fmt.Errorf("coverage")
		}
		at = s.hi
	}
	if at != rec.HostSize || fmt.Sprintf("%x", sha256.Sum256(out)) != rec.HostSHA {
		return nil, fmt.Errorf("original identity")
	}
	return out, nil
}
func TestBacklogImageVolRepack1093(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1093_ROOT")
	p := filepath.Join(w, "imagevolrepack1093-study")
	source := "/tmp/zs-imageformats1088"
	names := []string{"ext2.qcow2", "ext2.vmdk"}
	raw, e := os.ReadFile(filepath.Join(source, "ext2.raw"))
	if e != nil {
		t.Fatal(e)
	}
	rawSHA := fmt.Sprintf("%x", sha256.Sum256(raw))
	if rawSHA != "a6c2f0e39afe6c6ab432ca5465349fcefe8dc944398e97b2d957d3f89dbb5d80" {
		t.Fatal("raw identity")
	}
	originals := map[string][]byte{"ext2.raw": raw}
	recipes := map[string][]byte{}
	for _, n := range names {
		b, e := os.ReadFile(filepath.Join(source, n))
		if e != nil {
			t.Fatal(e)
		}
		originals[n] = b
		b, e = os.ReadFile(filepath.Join(p, n+".recipe.json"))
		if e != nil {
			t.Fatal(e)
		}
		recipes[n] = b
	}
	measure := func(dir string) int64 {
		var n int64
		if e := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				f, e := d.Info()
				if e != nil {
					return e
				}
				n += f.Size()
			}
			return nil
		}); e != nil {
			t.Fatal(e)
		}
		return n
	}
	capture := func(s *Store, keys []string) string {
		entries, e := s.captureSnapshotEntries("b", "")
		if e != nil || len(entries) != len(keys) {
			t.Fatal("capture", e, len(entries))
		}
		id := newUUIDv7()
		if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}); e != nil {
			t.Fatal(e)
		}
		for _, k := range keys {
			if e = s.DeleteObject("b", k); e != nil {
				t.Fatal(e)
			}
		}
		return id
	}
	read := func(s *Store, id, k string) []byte {
		r, e := s.SnapshotOpenFile(id, k)
		if e != nil {
			t.Fatal(e)
		}
		b := make([]byte, r.Size)
		if n, e := r.ReadAt(b, 0); e != nil || n != len(b) {
			t.Fatal("native snapshot", n, e)
		}
		return b
	}
	var baseline, baselinePre int64
	t.Run("ordinary", func(t *testing.T) {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		keys := []string{"ext2.raw", "ext2.qcow2", "ext2.vmdk"}
		for _, k := range keys {
			if _, e = s.PutObject("b", k, originals[k], "", nil); e != nil {
				t.Fatal(e)
			}
		}
		id := capture(s, keys)
		s.Close()
		if _, e = compactStore(dir, defaultCompactOptions()); e != nil {
			t.Fatal(e)
		}
		baselinePre = measure(dir)
		rp, e := repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, KeepUnchanged: true, MinBenefit: .01})
		if e != nil {
			t.Fatal(e)
		}
		baseline = measure(dir)
		t.Logf("imagevolrepack1093 ordinary_before=%d after=%d report=%+v", baselinePre, baseline, rp)
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		for _, k := range keys {
			if !bytes.Equal(read(s, id, k), originals[k]) {
				t.Fatal("ordinary body")
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("ordinary deep", v, e)
		}
	})
	if baseline == 0 {
		t.Fatal("baseline missing")
	}
	for _, geom := range []int{4096, 65536} {
		t.Run(fmt.Sprint(geom), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			at := time.Now()
			root, e := s.VolumeImport(bytes.NewReader(raw), int64(len(raw)), VolumeGeometry{Block: geom})
			if e != nil {
				t.Fatal(e)
			}
			receipt, e := json.Marshal(imageReceipt1093{root.Volume, root.Gen, root.Commitment(), rawSHA})
			if e != nil {
				t.Fatal(e)
			}
			for _, k := range names {
				if _, e = s.PutObject("b", k, recipes[k], "", nil); e != nil {
					t.Fatal(e)
				}
			}
			if _, e = s.PutObject("b", "root", receipt, "", nil); e != nil {
				t.Fatal(e)
			}
			id := capture(s, append(append([]string{}, names...), "root"))
			s.Close()
			if _, e = compactStore(dir, defaultCompactOptions()); e != nil {
				t.Fatal(e)
			}
			pre := measure(dir)
			rp, e := repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, KeepUnchanged: true, MinBenefit: .01})
			if e != nil {
				t.Fatal(e)
			}
			physical := measure(dir)
			t.Logf("imagevolrepack1093 geom=%d before=%d after=%d report=%+v", geom, pre, physical, rp)
			build := time.Since(at)
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			b := read(s, id, "root")
			var r imageReceipt1093
			if !bytes.Equal(b, receipt) || json.Unmarshal(b, &r) != nil {
				t.Fatal("receipt")
			}
			at = time.Now()
			sum, vr, e := s.VolumeDigest(r.Volume, r.Gen)
			if e != nil || vr.Commitment() != r.Commit || fmt.Sprintf("%x", sum) != r.RawSHA {
				t.Fatal("native volume proof", e)
			}
			proof := time.Since(at)
			vol, e := s.VolumeOpenReader(r.Volume, r.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer vol.Close()
			var replay [2]int64
			for i, k := range names {
				b := read(s, id, k)
				var rec imageRecipe1093
				if !bytes.Equal(b, recipes[k]) || json.Unmarshal(b, &rec) != nil || rec.RawSHA != r.RawSHA {
					t.Fatal("recipe identity")
				}
				at = time.Now()
				rest, e := restoreImage1093(vol, rec)
				replay[i] = time.Since(at).Nanoseconds()
				if e != nil || !bytes.Equal(rest, originals[k]) {
					t.Fatal("exact physical", k, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", v, e)
			}
			t.Logf("imagevolrepack1093 geom=%d ordinary_settled=%d canonical_settled=%d receipt_bytes=%d build_ns=%d full_volume_proof_ns=%d replay_ns=%v", geom, baseline, physical, len(receipt), build.Nanoseconds(), proof.Nanoseconds(), replay)
		})
	}
}
