package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Test-only local stream framing reference, exact one immutable view. No new
// network protocol or production format; each record has an exact body digest.
func TestBacklogDatasetBatchInterchange2825(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2806/fixtures"
	catalog, e := os.ReadFile(filepath.Join(dir, "catalog.json"))
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(catalog)) != "40a3fab20640d08c795a459d3d6025be7aa3b0a779c01b9f00feb14690a3295d" {
		t.Fatal("catalog identity")
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	bindings := map[string]ComposeSource{}
	for i, h := range []string{"678cd145fa3f38d7a72b3d9ff116bcc7cb617ea167329681420a3e94c10e6e2f", "7af05616cf462a3daa2ff43232ee8cc14ac80b4560ed35c04853cea4aa532fdb", "715d74634c72f1cf7d344bbc6ef16f546afe24fb661a635ab4fff649e7da6c93", "5ee4bb8ad13998a9d66b9e3500229c7978a09a52a3dc0c2f7974868515f035a5"} {
		label := fmt.Sprintf("aligned-%d.h5", i)
		b, e := os.ReadFile(filepath.Join(dir, label))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != h {
			t.Fatal("actual source identity")
		}
		ent, e := s.PutObject("fixture", label, b, "", nil)
		must(e)
		bindings[label] = ComposeSource{Bucket: "fixture", Key: label, Version: ent.manifestUUID, ETag: ent.etag}
	}
	root, e := s.DatasetViewCreate(t.Context(), newUUIDv7(), catalog, bindings)
	must(e)
	v, e := s.DatasetViewOpen(root.Tree, root.Gen, root.Commitment())
	must(e)
	defer v.Close()
	keys := v.Keys()
	path := "/tmp/zs-resume/studies/2825/fixtures/batch.bin"
	f, e := os.Create(path)
	must(e)
	buf := bufio.NewWriterSize(f, 256<<10)
	all := sha256.New()
	w := io.MultiWriter(buf, all)
	write := func(b []byte) error {
		n, e := w.Write(b)
		if e == nil && n != len(b) {
			e = io.ErrShortWrite
		}
		return e
	}
	put := func(n uint64) error { return write(binary.AppendUvarint(nil, n)) }
	must(write([]byte("ZDV1")))
	commit := root.Commitment()
	must(write(commit[:]))
	must(put(uint64(len(keys))))
	start := time.Now()
	var payload int64
	count := 0
	must(v.ReadMany(t.Context(), keys, func(k string, r io.Reader, n int64) error {
		if k != keys[count] {
			return fmt.Errorf("request order")
		}
		if e := put(uint64(len(k))); e != nil {
			return e
		}
		if e := write([]byte(k)); e != nil {
			return e
		}
		if e := put(uint64(n)); e != nil {
			return e
		}
		h := sha256.New()
		got, e := io.Copy(io.MultiWriter(w, h), r)
		if e != nil {
			return e
		}
		if got != n {
			return io.ErrUnexpectedEOF
		}
		if e := write(h.Sum(nil)); e != nil {
			return e
		}
		payload += n
		count++
		return nil
	}))
	must(buf.Flush())
	must(f.Close())
	info, e := os.Stat(path)
	must(e)
	t.Logf("native exact full virtual batch keys=%d payload=%d wire=%d overhead=%d wall=%s wireSHA=%x commitment=%x", count, payload, info.Size(), info.Size()-payload, time.Since(start), all.Sum(nil), commit)
	// Native callback order includes exact repeated keys; unknown before any output.
	var seen [][]byte
	must(v.ReadMany(t.Context(), []string{keys[2], keys[0], keys[2]}, func(_ string, r io.Reader, _ int64) error { b, e := io.ReadAll(r); seen = append(seen, b); return e }))
	if len(seen) != 3 || !bytes.Equal(seen[0], seen[2]) {
		t.Fatal("duplicates")
	}
}
