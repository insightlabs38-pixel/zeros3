package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os/exec"

	"fmt"
	"io"
	"io/fs"

	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeArchiveCat2616(t *testing.T) {
	if raw := os.Getenv("ZS_ARCHIVE_CAT_2616"); raw != "" {
		var args []string
		if e := json.Unmarshal([]byte(raw), &args); e != nil {
			t.Fatal(e)
		}
		runBundleView("cat", args)
		os.Exit(0)
	}

	for _, binary := range []bool{true} {
		label := "gzip-source"
		if binary {
			label = "raw-ELF"
		}
		t.Run(label, func(t *testing.T) { nativeArchiveForward2616(t, binary) })
	}
}
func nativeArchiveForward2616(t *testing.T, binary bool) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	// Real source bytes, deterministic ordering, retaining a manifest of source names/hashes.
	bankCount := 160
	if binary {
		bankCount = 192
	}
	const bankSize = 384 << 10
	var raw []byte
	sourceHash := sha256.New()
	files := 0
	dirs := []string{"src"}
	if binary {
		dirs = []string{"bin", "pkg/tool"}
	}
	for _, sub := range dirs {
		e := filepath.WalkDir(filepath.Join(runtime.GOROOT(), sub), func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if len(raw) >= bankCount*bankSize {
				return fs.SkipAll
			}
			if d.IsDir() || !d.Type().IsRegular() {
				return nil
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if binary && (len(b) < 4 || !bytes.Equal(b[:4], []byte{0x7f, 69, 76, 70})) {
				return nil
			}
			rel, e := filepath.Rel(runtime.GOROOT(), p)
			if e != nil {
				return e
			}
			fmt.Fprintf(sourceHash, "%s %x\n", rel, sha256.Sum256(b))
			files++
			raw = append(raw, b...)
			return nil
		})
		must(e)
	}
	if len(raw) < bankCount*bankSize {
		t.Fatal("insufficient genuine source", len(raw))
	}
	raw = raw[:bankCount*bankSize]
	t.Logf("actual Go corpus files=%d corpus sha=%x source inventory=%x bytes=%d", files, sha256.Sum256(raw), sourceHash.Sum(nil), len(raw))
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "source"))
	must(e)
	defer s.Close()
	must(s.CreateBucket("bank"))
	must(s.CreateBucket("restore"))
	for i := 0; i < bankCount; i++ {
		_, e = s.PutObject("bank", fmt.Sprintf("part-%04d", i), raw[i*bankSize:(i+1)*bankSize], "", nil)
		must(e)
	}
	snapshot := func(bucket string) string {
		ss, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: bucket}, s.publishSnapshotData)
		must(e)
		return ss.SnapshotID
	}
	baseID := snapshot("bank")
	codec := uint8(archGzip)
	if binary {
		codec = archRaw
	}
	write := func(path, id string, base *Store) {
		f, e := os.Create(path)
		must(e)
		st, e := writeArchive(s, base, []archiveRoot{{Kind: "snapshot", ID: id}}, f, archiveOptions{codec: codec, workers: 2})
		must(e)
		must(f.Close())
		fi, e := os.Stat(path)
		must(e)
		t.Logf("actual archive %s records=%d external=%d bytes=%d", filepath.Base(path), st.Records, st.External, fi.Size())
	}
	basePath := filepath.Join(dir, "base.tar")
	write(basePath, baseID, nil)
	base, e := openBundles([]string{basePath}, false)
	must(e)
	a := base.bundles.archives[0]
	byBlock := map[int][]int{}
	for i := 0; i < bankCount; i++ {
		f, e := base.SnapshotOpenFile(baseID, fmt.Sprintf("part-%04d", i))
		must(e)
		if f.sm.chunkCount() == 0 {
			t.Fatal("empty bank")
		}
		sum := f.sm.sum(0)
		k, ok := a.find(&sum)
		if !ok {
			t.Fatal("body missing")
		}
		block := a.blockOf(k)
		byBlock[block] = append(byBlock[block], i)
	}
	if len(byBlock) <= archiveCacheBlocks {
		t.Fatal("insufficient physical fragmentation control", len(byBlock))
	}
	var blocks []int
	for b := range byBlock {
		blocks = append(blocks, b)
	}
	slices.Sort(blocks)
	var concentrated, fragmented []int
	for _, b := range blocks {
		concentrated = append(concentrated, byBlock[b]...)
	}
	for j := 0; len(fragmented) < bankCount; j++ {
		for _, b := range blocks {
			if j < len(byBlock[b]) {
				fragmented = append(fragmented, byBlock[b][j])
			}
		}
	}

	cases := []struct {
		name  string
		order []int
	}{{"fragmented", fragmented}, {"short", concentrated[:2]}}
	expected := map[string][32]byte{}
	for _, c := range cases {
		req := ComposeRequest{Version: 2, Bucket: "restore", Key: c.name + "/body", CutAtRanges: true}
		h := sha256.New()
		for rep := 0; rep < 2; rep++ {
			for _, i := range c.order {
				req.Sources = append(req.Sources, ComposeSource{Bucket: "bank", Key: fmt.Sprintf("part-%04d", i)})
				h.Write(raw[i*bankSize : (i+1)*bankSize])
			}
		}
		var digest [32]byte
		copy(digest[:], h.Sum(nil))
		expected[c.name] = digest
		req.SHA256 = fmt.Sprintf("%x", digest)
		cr, e := s.Compose(t.Context(), req)
		must(e)
		if cr.Reused != int64(2*len(c.order)*bankSize) {
			t.Fatal("fixture did not preserve native chunks", cr.Reused, len(c.order)*bankSize)
		}
	}
	deltaID := snapshot("restore")
	deltaPath := filepath.Join(dir, "thin.tar")
	write(deltaPath, deltaID, base)
	must(closeBundles(base))
	// Archives must remain sufficient after original owned scratch source is closed and removed.
	must(s.Close())
	must(os.RemoveAll(filepath.Join(dir, "source")))
	v, e := openBundles([]string{deltaPath, basePath}, false)
	must(e)
	f, e := v.SnapshotOpenFile(deltaID, "fragmented/body")
	must(e)
	stock, forward, ok := f.archiveForwardCosts()
	if !ok || forward >= stock-stock/4 {
		t.Fatal("actual fixture not admitted", stock, forward)
	}
	must(closeBundles(v))
	exe, e := os.Executable()
	must(e)
	for _, q := range []struct {
		name, key   string
		off, length int64
	}{
		{"whole", "fragmented", 0, 0}, {"whole-explicit", "fragmented", 0, int64(2 * bankCount * bankSize)}, {"partial", "fragmented", 4<<20 + 333, 1<<20 + 17}, {"short", "short", 0, 0},
	} {
		var order []int
		for _, c := range cases {
			if c.name == q.key {
				order = c.order
			}
		}
		total := int64(2 * len(order) * bankSize)
		length := q.length
		if length == 0 {
			length = total - q.off
		}
		// Independent selected original logical bytes in exact intended compose order.
		h := sha256.New()
		for pos := q.off; pos < q.off+length; {
			i := int(pos/int64(bankSize)) % len(order)
			start := int(pos % int64(bankSize))
			n := min(int64(bankSize-start), q.off+length-pos)
			block := raw[order[i]*bankSize : (order[i]+1)*bankSize]
			h.Write(block[start : start+int(n)])
			pos += n
		}
		expected := h.Sum(nil)
		args := []string{"-snapshot", deltaID, "-key", q.key + "/body", "-offset", fmt.Sprint(q.off), "-length", fmt.Sprint(q.length), deltaPath, basePath}
		j, e := json.Marshal(args)
		must(e)
		cmd := exec.Command(exe, "-test.run", "^TestBacklogNativeArchiveCat2616$")
		cmd.Env = append(os.Environ(), "ZS_ARCHIVE_CAT_2616="+string(j))
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		received := sha256.New()
		count := &countWriter2616{w: received}
		cmd.Stdout = count
		if e = cmd.Run(); e != nil {
			t.Fatal(e, stderr.String())
		}
		if count.n != length || !bytes.Equal(received.Sum(nil), expected) {
			t.Fatal("CLI output identity", q.name, count.n, length, fmt.Sprintf("%x/%x", received.Sum(nil), expected))
		}
		t.Logf("actual native bundle cat %s bytes=%d sha=%x modeled fragmented=%d/%d", q.name, count.n, received.Sum(nil), stock, forward)
	}
}

type countWriter2616 struct {
	w io.Writer
	n int64
}

func (w *countWriter2616) Write(p []byte) (int, error) {
	n, e := w.w.Write(p)
	w.n += int64(n)
	return n, e
}
