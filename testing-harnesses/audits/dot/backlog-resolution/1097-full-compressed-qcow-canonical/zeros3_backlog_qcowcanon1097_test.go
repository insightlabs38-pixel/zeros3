package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type clusterInput1097 struct {
	Guest, Host int64
	Stream      string
	StreamBytes int    `json:"stream_bytes"`
	StreamSHA   string `json:"stream_sha"`
	PlainSHA    string `json:"plain_sha"`
}
type imageInput1097 struct {
	Name, File  string
	HostSHA     string `json:"host_sha"`
	HostBytes   int    `json:"host_bytes"`
	Clusters    []clusterInput1097
	OracleExact *bool `json:"oracle_exact"`
	dir         string
}
type clusterRecipe1097 struct {
	Guest, Host int64
	N           int
	SHA, Plain  [32]byte
	Skeleton    []byte
	Units       [][]byte
}
type imageRecipe1097 struct {
	Volume            string
	Gen               uint64
	Commit, Raw, Host [32]byte
	HostBytes         int
	Opaque            []byte
	Clusters          []clusterRecipe1097
}

func restoreQcow1097(rec imageRecipe1097, raw io.ReaderAt) ([]byte, error) {
	if rec.HostBytes <= 0 || rec.HostBytes > 8<<20 || len(rec.Clusters) > 64 {
		return nil, fmt.Errorf("bounds")
	}
	z, e := zlib.NewReader(bytes.NewReader(rec.Opaque))
	if e != nil {
		return nil, e
	}
	b, e := io.ReadAll(io.LimitReader(z, int64(rec.HostBytes)+1))
	z.Close()
	if e != nil || len(b) != rec.HostBytes {
		return nil, fmt.Errorf("opaque")
	}
	var end int64
	for _, c := range rec.Clusters {
		if c.Host < end || c.N <= 0 || c.Host > int64(len(b)) || int64(c.N) > int64(len(b))-c.Host || c.Guest < 0 || c.Guest+65536 > 4<<20 {
			return nil, fmt.Errorf("cluster range")
		}
		plain := make([]byte, 65536)
		if n, e := raw.ReadAt(plain, c.Guest); e != nil || n != len(plain) || sha256.Sum256(plain) != c.Plain {
			return nil, fmt.Errorf("plain")
		}
		var out bytes.Buffer
		e = repIRReconstructStream(&out, c.Skeleton, func(i int) ([]byte, error) {
			if i < 0 || i >= len(c.Units) {
				return nil, fmt.Errorf("unit")
			}
			return c.Units[i], nil
		}, bytes.NewReader(plain), repIRStreamDecodeOptions{Workers: 1})
		if e != nil || out.Len() != c.N || sha256.Sum256(out.Bytes()) != c.SHA {
			return nil, fmt.Errorf("stream: %v", e)
		}
		copy(b[c.Host:c.Host+int64(c.N)], out.Bytes())
		end = c.Host + int64(c.N)
	}
	if sha256.Sum256(b) != rec.Host {
		return nil, fmt.Errorf("host")
	}
	return b, nil
}
func TestBacklogQcowCanon1097(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1097_ROOT")
	raw, e := os.ReadFile("/tmp/zs-imageformats1088/ext2.raw")
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "a6c2f0e39afe6c6ab432ca5465349fcefe8dc944398e97b2d957d3f89dbb5d80" {
		t.Fatal("raw", e)
	}
	var images []imageInput1097
	for _, spec := range [][2]string{{"qcowcompressed1090-study", "/tmp/zs-qcow1090-corpus"}, {"qcowgo1096-study", "/tmp/zs-qcowgo1096-corpus"}} {
		b, e := os.ReadFile(filepath.Join(w, spec[0], "receipts.json"))
		if e != nil {
			t.Fatal("missing controlled corpus", e)
		}
		var im []imageInput1097
		if e = json.Unmarshal(b, &im); e != nil {
			t.Fatal(e)
		}
		for _, x := range im {
			if x.OracleExact != nil && !*x.OracleExact {
				t.Logf("oracle refused %s", x.Name)
				continue
			}
			x.dir = spec[1]
			images = append(images, x)
		}
	}
	if len(images) < 4 {
		t.Fatal("expected valid zlib inputs")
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
			t.Fatal("snapshot entries", e, len(entries))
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
			t.Fatal("recipe/host read", n, e)
		}
		return b
	}
	settle := func(dir string) (int64, int64) {
		if _, e := compactStore(dir, defaultCompactOptions()); e != nil {
			t.Fatal(e)
		}
		before := measure(dir)
		if _, e := repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, KeepUnchanged: true, MinBenefit: .01}); e != nil {
			t.Fatal(e)
		}
		return before, measure(dir)
	}
	want := map[string][]byte{"raw": raw}
	for _, im := range images {
		b, e := os.ReadFile(filepath.Join(im.dir, im.File))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != im.HostSHA || len(b) != im.HostBytes {
			t.Fatal("valid source", im.Name, e)
		}
		want[im.Name] = b
	}
	var ordinaryBefore, ordinaryAfter int64
	t.Run("ordinary", func(t *testing.T) {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		var keys []string
		for k, b := range want {
			if _, e = s.PutObject("b", k, b, "", nil); e != nil {
				t.Fatal(e)
			}
			keys = append(keys, k)
		}
		id := capture(s, keys)
		s.Close()
		ordinaryBefore, ordinaryAfter = settle(dir)
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		for k, b := range want {
			if !bytes.Equal(read(s, id, k), b) {
				t.Fatal("ordinary recovery")
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("ordinary deep", v, e)
		}
	})
	if ordinaryAfter == 0 {
		t.Fatal("baseline")
	}
	t.Run("canonical", func(t *testing.T) {
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		defer func() {
			if s != nil {
				s.Close()
			}
		}()
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		r, e := s.VolumeImport(bytes.NewReader(raw), int64(len(raw)), VolumeGeometry{Block: 4096})
		if e != nil {
			t.Fatal(e)
		}
		recipes := map[string][]byte{}
		var keys []string
		for _, im := range images {
			host := want[im.Name]
			opaque := bytes.Clone(host)
			rec := imageRecipe1097{Volume: r.Volume, Gen: r.Gen, Commit: r.Commitment(), Raw: sha256.Sum256(raw), Host: sha256.Sum256(host), HostBytes: len(host)}
			for _, c := range im.Clusters {
				p, e := os.ReadFile(filepath.Join(im.dir, c.Stream))
				if e != nil || len(p) != c.StreamBytes || fmt.Sprintf("%x", sha256.Sum256(p)) != c.StreamSHA || !bytes.Equal(p, host[c.Host:c.Host+int64(len(p))]) {
					t.Fatal("stream", e)
				}
				plain := raw[c.Guest : c.Guest+65536]
				sink := &realSink1057{sha: sha256.New()}
				st, rest, e := repIREncodeStream(bytes.NewReader(p), repIRStreamConfig{Target: 64 << 10, Profile: repIRAutoProfile, Mode: "fast", Workers: 1, ProbeFirst: 1, ProbeEvery: 256}, sink)
				if e != nil || len(rest) != 0 || sink.n != 65536 || fmt.Sprintf("%x", sink.sha.Sum(nil)) != c.PlainSHA {
					t.Fatal("native parse", e)
				}
				rec.Clusters = append(rec.Clusters, clusterRecipe1097{c.Guest, c.Host, len(p), sha256.Sum256(p), sha256.Sum256(plain), st.Skeleton, sink.units})
				clear(opaque[c.Host : c.Host+int64(len(p))])
			}
			var zb bytes.Buffer
			z := zlib.NewWriter(&zb)
			if _, e = z.Write(opaque); e != nil {
				t.Fatal(e)
			}
			if e = z.Close(); e != nil {
				t.Fatal(e)
			}
			rec.Opaque = zb.Bytes()
			body, e := restoreQcow1097(rec, bytes.NewReader(raw))
			if e != nil || !bytes.Equal(body, host) {
				t.Fatal("prepublication exact", im.Name, e)
			}
			wire, e := json.Marshal(rec)
			if e != nil {
				t.Fatal(e)
			}
			recipes[im.Name] = wire
			keys = append(keys, im.Name)
			if _, e = s.PutObject("b", im.Name, wire, "", nil); e != nil {
				t.Fatal(e)
			}
			t.Logf("qcowcanon1097 name=%s full_actual_recipe=%d original=%d", im.Name, len(wire), len(host))
		}
		id := capture(s, keys)
		s.Close()
		s = nil
		before, after := settle(dir)
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		sum, rr, e := s.VolumeDigest(r.Volume, r.Gen)
		if e != nil || rr.Commitment() != r.Commitment() || sum != sha256.Sum256(raw) {
			t.Fatal("native volume", e)
		}
		vol, e := s.VolumeOpenReader(r.Volume, r.Gen)
		if e != nil {
			t.Fatal(e)
		}
		defer vol.Close()
		var total time.Duration
		for _, im := range images {
			b := read(s, id, im.Name)
			var rec imageRecipe1097
			if !bytes.Equal(b, recipes[im.Name]) || json.Unmarshal(b, &rec) != nil || rec.Volume != r.Volume || rec.Gen != r.Gen || rec.Commit != r.Commitment() || rec.Raw != sum {
				t.Fatal("root receipt")
			}
			at := time.Now()
			reconstructed, e := restoreQcow1097(rec, vol)
			total += time.Since(at)
			if e != nil || !bytes.Equal(reconstructed, want[im.Name]) {
				t.Fatal("native physical replay", im.Name, e)
			}
		}
		v, e := s.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("canonical deep", v, e)
		}
		t.Logf("qcowcanon1097 valid_variants=%d ordinary_before=%d ordinary_after=%d canonical_before=%d canonical_after=%d complete_original_replay_ns=%d", len(images), ordinaryBefore, ordinaryAfter, before, after, total.Nanoseconds())
	})
}
