package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

type rb368Man struct {
	off int64
	n   int
	sha [32]byte
}
type rb368Index struct {
	size  int64
	sha   [32]byte
	etag  string
	frame []byte
	mans  map[string]rb368Man
	recs  map[[32]byte]bundleRec
}

func rb368Encode(v rb368Index) []byte {
	out := []byte("BIDX3681")
	out = binary.BigEndian.AppendUint64(out, uint64(v.size))
	out = append(out, v.sha[:]...)
	blob := func(p []byte) { out = binary.AppendUvarint(out, uint64(len(p))); out = append(out, p...) }
	blob([]byte(v.etag))
	blob(v.frame)
	keys := []string{}
	for k := range v.mans {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out = binary.AppendUvarint(out, uint64(len(keys)))
	for _, k := range keys {
		m := v.mans[k]
		out = append(out, []byte(k)...)
		out = append(out, m.sha[:]...)
		out = binary.BigEndian.AppendUint64(out, uint64(m.off))
		out = binary.BigEndian.AppendUint32(out, uint32(m.n))
	}
	sums := [][32]byte{}
	for k := range v.recs {
		sums = append(sums, k)
	}
	sort.Slice(sums, func(i, j int) bool { return bytes.Compare(sums[i][:], sums[j][:]) < 0 })
	out = binary.AppendUvarint(out, uint64(len(sums)))
	for _, k := range sums {
		r := v.recs[k]
		out = append(out, k[:]...)
		out = binary.BigEndian.AppendUint64(out, uint64(r.off))
		out = binary.BigEndian.AppendUint32(out, r.stored)
		out = binary.BigEndian.AppendUint32(out, r.logical)
		out = append(out, r.codec)
	}
	return out
}
func rb368Decode(t *testing.T, p []byte, expected [32]byte) rb368Index {
	t.Helper()
	if sha256.Sum256(p) != expected || len(p) < 48 || string(p[:8]) != "BIDX3681" {
		t.Fatal("trusted sidecar identity")
	}
	v := rb368Index{size: int64(binary.BigEndian.Uint64(p[8:16])), sha: [32]byte(p[16:48]), mans: map[string]rb368Man{}, recs: map[[32]byte]bundleRec{}}
	p = p[48:]
	num := func() uint64 {
		n, k := binary.Uvarint(p)
		if k <= 0 {
			t.Fatal("sidecar framing")
		}
		p = p[k:]
		return n
	}
	take := func(n uint64) []byte {
		if n > uint64(len(p)) {
			t.Fatal("sidecar bound")
		}
		b := p[:n]
		p = p[n:]
		return b
	}
	v.etag = string(take(num()))
	v.frame = take(num())
	n := num()
	if n > uint64(len(p))/80 {
		t.Fatal("manifest count")
	}
	for range n {
		b := take(80)
		id := string(b[:36])
		m := rb368Man{sha: [32]byte(b[36:68]), off: int64(binary.BigEndian.Uint64(b[68:76])), n: int(binary.BigEndian.Uint32(b[76:]))}
		if !validSnapshotUUID(id) || m.off < 0 || m.n < 0 || m.off > v.size-int64(m.n) {
			t.Fatal("manifest span")
		}
		v.mans[id] = m
	}
	n = num()
	if n > uint64(len(p))/49 {
		t.Fatal("record count")
	}
	for range n {
		b := take(49)
		r := bundleRec{off: int64(binary.BigEndian.Uint64(b[32:40])), stored: binary.BigEndian.Uint32(b[40:44]), logical: binary.BigEndian.Uint32(b[44:48]), codec: b[48]}
		if r.off < 0 || r.off > v.size-int64(r.stored) || checkPackLengths(r.codec, r.stored, r.logical) != nil {
			t.Fatal("native record span")
		}
		v.recs[[32]byte(b[:32])] = r
	}
	if len(p) != 0 {
		t.Fatal("sidecar trailing")
	}
	return v
}

type rb368HTTP struct {
	t                  *testing.T
	ts                 *httptest.Server
	signer             testSigner
	gets, heads, bytes int64
}

func (c *rb368HTTP) get(path, rangeHdr, etag string) []byte {
	hdr := map[string]string{}
	if rangeHdr != "" {
		hdr["Range"] = rangeHdr
	}
	if etag != "" {
		hdr["If-Match"] = "\"" + etag + "\""
	}
	r := doSignedRequest(c.t, c.ts.Client(), c.ts.URL, c.signer, "GET", path, nil, hdr)
	defer r.Body.Close()
	code := 200
	if rangeHdr != "" {
		code = 206
	}
	if r.StatusCode != code {
		c.t.Fatal("owned native S3 response", r.StatusCode, rangeHdr)
	}
	b, e := io.ReadAll(r.Body)
	if e != nil {
		c.t.Fatal(e)
	}
	c.gets++
	c.bytes += int64(len(b))
	return b
}
func (c *rb368HTTP) span(v rb368Index, off, n int64) []byte {
	if n <= 0 || off < 0 || off > v.size-n {
		c.t.Fatal("bounded span")
	}
	b := c.get("/b/bundle", fmt.Sprintf("bytes=%d-%d", off, off+n-1), v.etag)
	if int64(len(b)) != n {
		c.t.Fatal("exact remote range length")
	}
	return b
}
func TestBacklogRemoteBundle368(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	cldr, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	elf, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	expected := map[string][]byte{}
	for i := 0; i < 64; i++ {
		key := fmt.Sprintf("file/%03d", i)
		off := i * 97123
		n := 8192 + i%8*8192
		expected[key] = bytes.Clone(cldr[off : off+n])
	}
	expected["large"] = bytes.Clone(elf[1<<20 : 9<<20])
	for key, b := range expected {
		if _, e = s.PutObject("b", key, b, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
	}
	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b"}
	d.Entries, e = s.captureSnapshotEntries("b", "")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.publishSnapshot(d); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "native.bundle")
	f, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	_, e = s.exportBundle(d.SnapshotID, f, true)
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	bundle, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	v, e := openBundles([]string{path}, true)
	if e != nil {
		t.Fatal(e)
	}
	side := rb368Index{size: int64(len(bundle)), sha: sha256.Sum256(bundle), frame: bytes.Clone(v.bundles.snaps[d.SnapshotID].frame), mans: map[string]rb368Man{}, recs: map[[32]byte]bundleRec{}}
	for id, m := range v.bundles.mans {
		side.mans[id] = rb368Man{m.off, m.n, m.sha}
	}
	for _, file := range v.bundles.files {
		for i, sha := range file.sums {
			side.recs[sha] = file.recs[i]
		}
	}
	if e = closeBundles(v); e != nil {
		t.Fatal(e)
	}
	remote, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer remote.Close()
	if e = remote.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	ent, e := remote.PutObject("b", "bundle", bundle, "application/octet-stream", nil)
	if e != nil {
		t.Fatal(e)
	}
	side.etag = ent.etag
	sideBytes := rb368Encode(side)
	trustedIndex := sha256.Sum256(sideBytes)
	if _, e = remote.PutObject("b", "sidecar", sideBytes, "application/octet-stream", nil); e != nil {
		t.Fatal(e)
	}
	srv, signer := newTestServerAndSignerFor(t, remote)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	// Baseline actual signed full download, exact full SHA/native in-place read.
	c := rb368HTTP{t: t, ts: ts, signer: signer}
	got := c.get("/b/bundle", "", side.etag)
	if sha256.Sum256(got) != side.sha {
		t.Fatal("exact downloaded full bundle")
	}
	dst := filepath.Join(t.TempDir(), "downloaded.bundle")
	if e = os.WriteFile(dst, got, 0600); e != nil {
		t.Fatal(e)
	}
	full, e := openBundles([]string{dst}, true)
	if e != nil {
		t.Fatal(e)
	}
	for key, want := range expected {
		file, e := full.SnapshotOpenFile(d.SnapshotID, key)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(file, 0, int64(len(want))))
		sum := sha256.Sum256(want)
		if e != nil || n != int64(len(want)) || !bytes.Equal(h.Sum(nil), sum[:]) {
			t.Fatal("full native comparison", e)
		}
	}
	closeBundles(full)
	t.Logf("native_full_bundle=%d trusted_compact_sidecar=%d manifests=%d records=%d full_get_requests=%d full_get_bytes=%d", len(bundle), len(sideBytes), len(side.mans), len(side.recs), c.gets, c.bytes)
	for _, width := range []int{1, 8, 16, 65} {
		for _, merge := range []bool{false, true} {
			c = rb368HTTP{t: t, ts: ts, signer: signer}
			at := time.Now()
			head := doSignedRequest(t, ts.Client(), ts.URL, signer, "HEAD", "/b/bundle", nil, nil)
			if head.StatusCode != 200 || head.Header.Get("Etag") != "\""+side.etag+"\"" || head.Header.Get("Content-Length") != fmt.Sprint(side.size) {
				t.Fatal("exact native HEAD identity")
			}
			head.Body.Close()
			c.heads++
			ix := rb368Decode(t, c.get("/b/sidecar", "", ""), trustedIndex)
			if ix.sha != side.sha || ix.etag != side.etag || ix.size != side.size {
				t.Fatal("trusted exact source binding")
			}
			desc, e := decodeSnapshotDescriptor(ix.frame)
			if e != nil || desc.SnapshotID != d.SnapshotID {
				t.Fatal("snapshot root", e)
			}
			byKey := map[string]snapshotEntryV1{}
			for _, entry := range desc.Entries {
				byKey[entry.Key] = entry
			}
			keys := []string{}
			if width == 65 {
				keys = append(keys, "large")
				for i := 0; i < 64; i++ {
					keys = append(keys, fmt.Sprintf("file/%03d", i))
				}
			} else {
				for i := 0; i < width; i++ {
					keys = append(keys, fmt.Sprintf("file/%03d", (i*17)%64))
				}
			}
			var requested int64
			wanted := map[[32]byte]bundleRec{}
			manifests := map[string]manifestV1{}
			for _, key := range keys {
				entry := byKey[key]
				m, ok := ix.mans[entry.ManifestUUID]
				if !ok || hex.EncodeToString(m.sha[:]) != entry.ManifestSHA256 {
					t.Fatal("manifest root commitment")
				}
				p := c.span(ix, m.off, int64(m.n))
				manRaw, _, e := openListImage(p)
				if e != nil || sha256.Sum256(manRaw) != m.sha {
					t.Fatal("verified selected exact manifest", e)
				}
				var man manifestV1
				if e = unmarshalManifest(manRaw, &man); e != nil || man.TotalLength != entry.Size {
					t.Fatal("native manifest format", e)
				}
				manifests[key] = man
				requested += man.TotalLength
				for _, ch := range man.Chunks {
					raw, e := hex.DecodeString(ch.SHA256)
					if e != nil || len(raw) != 32 {
						t.Fatal(e)
					}
					sum := [32]byte(raw)
					r, ok := ix.recs[sum]
					if !ok || int64(r.logical) != ch.Length {
						t.Fatal("exact selected chunk index")
					}
					wanted[sum] = r
				}
			}
			type item struct {
				sum [32]byte
				r   bundleRec
			}
			var need []item
			for h, r := range wanted {
				need = append(need, item{h, r})
			}
			sort.Slice(need, func(i, j int) bool { return need[i].r.off < need[j].r.off })
			stored := map[[32]byte][]byte{}
			var needed int64
			for i := 0; i < len(need); {
				start := need[i].r.off
				end := start + int64(need[i].r.stored)
				j := i + 1
				if merge {
					for j < len(need) {
						r := need[j].r
						last := r.off + int64(r.stored)
						if r.off-end > 4096 || last-start > 128<<10 {
							break
						}
						end = last
						j++
					}
				}
				wire := c.span(ix, start, end-start)
				for k := i; k < j; k++ {
					v := need[k]
					p := wire[v.r.off-start : v.r.off-start+int64(v.r.stored)]
					needed += int64(v.r.stored)
					data, e := decodePackPayload(v.r.codec, p, v.r.logical, v.sum, nil)
					if e != nil {
						t.Fatal("native selected data full proof", e)
					}
					stored[v.sum] = data
				}
				i = j
			}
			for _, key := range keys {
				m := manifests[key]
				var out []byte
				for _, ch := range m.Chunks {
					raw, _ := hex.DecodeString(ch.SHA256)
					out = append(out, stored[[32]byte(raw)]...)
				}
				h := sha256.Sum256(out)
				if !bytes.Equal(out, expected[key]) || hex.EncodeToString(h[:]) != m.ObjectSHA256 || int64(len(out)) != m.TotalLength {
					t.Fatal("exact native remote selected whole", key)
				}
			}
			t.Logf("files=%d coalesced=%v requested_plain=%d unique_encoded_chunks=%d exact_needed_payload=%d actual_signed_gets=%d actual_heads=%d actual_response_bytes=%d wall=%s", width, merge, requested, len(need), needed, c.gets, c.heads, c.bytes, time.Since(at))
		}
	}
	vr, e := remote.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("owned backing store native deep", e, vr.Issues)
	}
}
