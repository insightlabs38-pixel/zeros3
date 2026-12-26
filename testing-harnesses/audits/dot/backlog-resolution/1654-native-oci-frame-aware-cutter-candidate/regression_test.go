package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestBacklogOCIFrameGrouping1654(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	const stem = "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	const diff = "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4"
	const man = "e7a15ac417a13d1df055ab76d1bde8781254de89c770c5990f205b11b83990b6"
	dir := os.Getenv("ZEROS3_1596_FIXTURES")
	raw, e := os.ReadFile(filepath.Join(dir, stem+".zst"))
	ok(e)
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	decode := func(b []byte) []byte {
		c := exec.Command("zstd", "-q", "-d", "-c")
		c.Stdin = bytes.NewReader(b)
		v, e := c.Output()
		ok(e)
		return v
	}
	if sha(raw) != stem || sha(decode(raw)) != diff {
		t.Fatal("independent exact full identities")
	}
	mb, e := os.ReadFile(filepath.Join(dir, man+".json"))
	ok(e)
	if sha(mb) != man {
		t.Fatal("manifest")
	}
	var doc struct {
		Layers []struct{ Annotations map[string]string }
	}
	ok(json.Unmarshal(mb, &doc))
	foot := raw[len(raw)-48:]
	u := binary.LittleEndian
	off, cl, ul := int64(u.Uint64(foot[8:])), int64(u.Uint64(foot[16:])), int64(u.Uint64(foot[24:]))
	if u.Uint32(foot) != 0x184d2a50 || u.Uint32(foot[4:]) != 40 || u.Uint64(foot[32:]) != 1 || string(foot[40:]) != "GnUlInUx" || off <= 8 || cl <= 0 || off+cl != int64(len(raw)-48) {
		t.Fatal("historical metadata")
	}
	tocRaw := decode(raw[off : off+cl])
	if int64(len(tocRaw)) != ul || doc.Layers[0].Annotations["containerd.io/snapshot/stargz/toc.digest"] != "sha256:"+sha(tocRaw) {
		t.Fatal("TOC proof")
	}
	type entry struct {
		Name, Type, Digest string
		Size, Offset       int64
	}
	var toc struct{ Entries []entry }
	ok(json.Unmarshal(tocRaw, &toc))
	var selected []entry
	for _, x := range toc.Entries {
		if x.Type == "reg" && x.Size > 0 {
			selected = append(selected, x)
		}
	}
	slices.SortFunc(selected, func(a, b entry) int {
		if a.Offset < b.Offset {
			return -1
		}
		if a.Offset > b.Offset {
			return 1
		}
		return 0
	})
	if len(selected) != 70 {
		t.Fatal("fixture range inventory")
	}
	for i, x := range selected {
		end := off - 8
		if i+1 < len(selected) {
			end = selected[i+1].Offset
		}
		b := decode(raw[x.Offset:end])
		if int64(len(b)) < x.Size || "sha256:"+sha(b[:x.Size]) != x.Digest {
			t.Fatal("selected exact decoded file", x.Name)
		}
	}
	path := ociBlobDir + stem
	allocated := func(root string) int64 {
		var n int64
		e := filepath.WalkDir(root, func(_ string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			i, e := d.Info()
			if e != nil {
				return e
			}
			if st, ok := i.Sys().(*syscall.Stat_t); ok {
				n += st.Blocks * 512
			}
			return nil
		})
		ok(e)
		return n
	}
	for _, target := range []int64{0, -1} {
		storeDir := t.TempDir()
		s, e := OpenStore(storeDir)
		ok(e)
		tree, e := s.FileTreeCreate()
		ok(e)
		baseline := allocated(storeDir)
		var file ociFile
		if target <= 0 {
			f, e := os.Open(filepath.Join(dir, stem+".zst"))
			ok(e)
			var src map[[32]byte]ociSrc
			if target == 0 {
				file, src, e = ociCutStock1654(f, int64(len(raw)), sha256.Sum256(raw), path)
			} else {
				frames := ociZstdFrames(f, int64(len(raw)))
				if len(frames) < 8 {
					t.Fatal("actual original frame geometry", len(frames))
				}
				file, src, e = ociCut(f, int64(len(raw)), sha256.Sum256(raw), path)
			}
			ok(e)
			for id, v := range src {
				b, e := v.read(f)
				ok(e)
				if sha256.Sum256(b) != id {
					t.Fatal("native CDC")
				}
				_, e = s.casWriteSum(id, b)
				ok(e)
			}
			f.Close()
		} else {
			file = ociFile{path: path, size: int64(len(raw)), sum: sha256.Sum256(raw), how: ociChunks}
			index := map[[32]byte]int{}
			at := int64(0)
			put := func(end int64) {
				if end == at {
					return
				}
				if end < at || end-at > target {
					t.Fatal("cell geometry")
				}
				b := raw[at:end]
				id := sha256.Sum256(b)
				i, seen := index[id]
				if !seen {
					i = len(file.chunks)
					index[id] = i
					file.chunks = append(file.chunks, chunkSum{id, int64(len(b))})
					_, e = s.casWriteSum(id, b)
					ok(e)
				}
				file.pieces = append(file.pieces, ociPiece{i, 0, end - at})
				at = end
			}
			// Greedy group complete small compressed frames; split large frames
			// without ever changing the original bytes. Isolate verified TOC.
			boundaries := []int64{0}
			for _, v := range selected {
				boundaries = append(boundaries, v.Offset)
			}
			boundaries = append(boundaries, off-8, int64(len(raw)))
			for i := 1; i < len(boundaries); i++ {
				prev, end := boundaries[i-1], boundaries[i]
				if end <= prev {
					t.Fatal("nonmonotone frame")
				}
				if prev == off-8 {
					put(prev)
				}
				if end-at > target && at < prev {
					put(prev)
				}
				for end-at > target {
					put(at + target)
				}
			}
			put(int64(len(raw)))
			if at != int64(len(raw)) {
				t.Fatal("coverage")
			}
		}
		res, e := s.ociCommit(tree.Tree, &ociSet{gen: tree.Gen, commit: tree.commit, files: []ociFile{file}}, 0)
		ok(e)
		if res.Status != "committed" {
			t.Fatal(res.Status)
		}
		initial := allocated(storeDir)
		start := time.Now()
		rr, e := s.reachabilityScan(false, nil)
		ok(e)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		co := defaultCompactOptions()
		co.TargetBytes = 1 << 20
		co.MinBytes = 1 << 16
		co.PackSmall = true
		_, e = s.compactLive(rr.liveSet(), co)
		ok(e)
		ok(s.Close())
		settled := allocated(storeDir)
		s, e = OpenStore(storeDir)
		ok(e)
		t.Logf("group1654 target=%d initial_alloc_delta=%d compacted_alloc_delta=%d maintenance_ns=%d", target, initial-baseline, settled-baseline, time.Since(start).Nanoseconds())
		cred := Credentials{AccessKeyID: "LOCAL1642", SecretAccessKey: "OwnedFrameGroupingFixture"}
		srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
		client := func() *ociClient {
			c, e := newOCIClient(ociConfig{Peer: syncClientConfig{Endpoint: srv.URL, Bucket: "b", Key: "k", Creds: cred, Region: "us-east-1"}, Tree: tree.Tree, Dir: t.TempDir(), Log: io.Discard})
			ok(e)
			return c
		}
		get := func(c *ociClient) *ociFile {
			set, e := c.get(t.Context(), 0, "", 0, path)
			ok(e)
			if len(set.files) != 1 || set.files[0].size != int64(len(raw)) {
				t.Fatal("native identity")
			}
			return &set.files[0]
		}
		fetch := func(c *ociClient, file *ociFile, lo, hi int64) []byte {
			var out bytes.Buffer
			ok(c.stream(t.Context(), file, lo, hi, &out))
			if !bytes.Equal(out.Bytes(), raw[lo:hi]) {
				t.Fatal("native bytes")
			}
			return out.Bytes()
		}
		full := client()
		ff := get(full)
		if sha(fetch(full, ff, 0, ff.size)) != stem {
			t.Fatal("whole original")
		}
		t.Logf("group1654 target=%d actual_chunks=%d pieces=%d plan_wire=%d full_fetched=%d full_wire=%d", target, len(file.chunks), len(file.pieces), full.stats.MessageBytes, full.stats.FetchedBytes, full.stats.FetchedWire)
		for _, name := range []string{"bin/busybox", "lib/ld-musl-x86_64.so.1", "etc/alpine-release", "etc/apk/repositories", "etc/passwd"} {
			i := slices.IndexFunc(selected, func(x entry) bool { return x.Name == name })
			if i < 0 {
				t.Fatal(name)
			}
			x := selected[i]
			end := off - 8
			if i+1 < len(selected) {
				end = selected[i+1].Offset
			}
			c := client()
			f := get(c)
			fetch(c, f, f.size-48, f.size)
			fetch(c, f, off-8, off+cl)
			meta, wire := c.stats.FetchedBytes, c.stats.FetchedWire
			v := decode(fetch(c, f, x.Offset, end))
			if int64(len(v)) < x.Size || "sha256:"+sha(v[:x.Size]) != x.Digest {
				t.Fatal("selected proof", name)
			}
			t.Logf("group1654 target=%d name=%s body=%d nominal=%d meta=%d meta_wire=%d selected_fetch=%d selected_wire=%d", target, name, x.Size, end-x.Offset, meta, wire, c.stats.FetchedBytes-meta, c.stats.FetchedWire-wire)
		}
		v, e := s.Verify(true)
		ok(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		srv.Close()
		ok(s.Close())
	}
}

func TestBacklogOCIFrameControls1654(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := os.Getenv("ZEROS3_1596_FIXTURES")
	raw, e := os.ReadFile(filepath.Join(dir, "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.zst"))
	ok(e)
	// Modern footer geometry over actual historical standard frame payload,
	// opaque manifest/tarsplit frames in the documented 64-byte footer shape.
	// Tests the cutter only, not modern producer metadata interoperability.
	data := append([]byte(nil), raw[:len(raw)-48]...)
	addSkip := func(payload []byte) {
		data = binary.LittleEndian.AppendUint32(data, repZSmagicSkip)
		data = binary.LittleEndian.AppendUint32(data, uint32(len(payload)))
		data = append(data, payload...)
	}
	cmd := exec.Command("zstd", "-q", "-c")
	cmd.Stdin = bytes.NewReader([]byte("{}\n"))
	ts, e := cmd.Output()
	ok(e)
	tsOff := len(data) + 8
	addSkip(ts)
	footer := make([]byte, 64)
	copy(footer[:32], raw[len(raw)-40:len(raw)-8])
	binary.LittleEndian.PutUint64(footer[32:], uint64(tsOff))
	binary.LittleEndian.PutUint64(footer[40:], uint64(len(ts)))
	binary.LittleEndian.PutUint64(footer[48:], 3)
	copy(footer[56:], []byte("GNUlInUx"))
	addSkip(footer)
	if f := ociZstdFrames(bytes.NewReader(data), int64(len(data))); len(f) < 8 || !f[len(f)-1].skip {
		t.Fatal("modern structural footer", len(f))
	}
	// Ordinary Zstd without chunked footer remains exact stock layout.
	ordinary := raw[:len(raw)-48]
	if ociZstdFrames(bytes.NewReader(ordinary), int64(len(ordinary))) != nil {
		t.Fatal("ordinary zstd not preserved")
	}
	// Exact local raw byte partition for candidate and stock, including the
	// short footer and all original data. No trust in the metadata offsets.
	for _, body := range [][]byte{ordinary, data} {
		p := filepath.Join(t.TempDir(), "body")
		ok(os.WriteFile(p, body, 0600))
		f, e := os.Open(p)
		ok(e)
		x, source, e := ociCut(f, int64(len(body)), sha256.Sum256(body), "raw")
		ok(e)
		chunks := map[int][]byte{}
		for j, c := range x.chunks {
			src := source[c.sum]
			b, e := src.read(f)
			ok(e)
			if sha256.Sum256(b) != c.sum {
				t.Fatal("chunk proof")
			}
			chunks[j] = b
		}
		var out bytes.Buffer
		for _, piece := range x.pieces {
			if piece.chunk < 0 {
				out.Write(make([]byte, piece.n))
			} else {
				b := chunks[piece.chunk]
				out.Write(b[piece.off : piece.off+piece.n])
			}
		}
		if !bytes.Equal(out.Bytes(), body) {
			t.Fatal("cut changed opaque bytes")
		}
		if len(body) == len(ordinary) {
			stock, _, e := ociCutStock1654(f, int64(len(body)), sha256.Sum256(body), "raw")
			ok(e)
			if !slices.Equal(stock.pieces, x.pieces) || !slices.Equal(stock.chunks, x.chunks) {
				t.Fatal("ordinary fallback changed")
			}
		}
		ok(f.Close())
	}
	t.Log("frame1654 ordinary unchanged, generated modern footer geometry opaque exact")
}
