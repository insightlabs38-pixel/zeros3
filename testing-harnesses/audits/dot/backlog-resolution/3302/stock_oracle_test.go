package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type recallFixture3293 struct {
	root         archiveRoot
	media        []string
	job, archive string
	data         []byte
	sha          [32]byte
}

func makeRecallFixture3293(t *testing.T) recallFixture3293 {
	t.Helper()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	data, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-file-reference3138/inline.parquet")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(data)) != "c6d8bca560735efcd4fdca1b7cf3d86ff0a6b0c5861290dba27707251d5b9292" {
		t.Fatal("actual source SHA")
	}
	s, e := OpenStore(filepath.Join(dir, "store"))
	must(e)
	must(s.CreateBucket("recall"))
	_, e = s.PutObject("recall", "actual.parquet", data, "application/octet-stream", nil)
	must(e)
	id := newUUIDv7()
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "recall"}, s.publishSnapshotData)
	must(e)
	root := archiveRoot{Kind: "snapshot", ID: id}
	archive := filepath.Join(dir, "archive.tar")
	f, e := os.Create(archive)
	must(e)
	_, e = writeArchive(s, nil, []archiveRoot{root}, f, archiveOptions{codec: archRaw, workers: 2})
	must(e)
	must(f.Close())
	must(s.Close())
	var dirs []string
	for i := 0; i < 6; i++ {
		p := filepath.Join(dir, fmt.Sprintf("medium-%d", i))
		must(os.Mkdir(p, 0700))
		dirs = append(dirs, p)
	}
	st, e := writeMedia(archive, 4, 2, dirs, "owned native actual")
	must(e)
	if len(st.Media) != 6 {
		t.Fatal("actual media geometry")
	}
	return recallFixture3293{root, st.Media, filepath.Join(dir, "job"), archive, data, sha256.Sum256(data)}
}
func checkRecallRoot3293(t *testing.T, x recallFixture3293, job string) error {
	t.Helper()
	s, e := openBundles([]string{job}, false)
	if e != nil {
		return e
	}
	defer closeBundles(s)
	f, e := s.SnapshotOpenFile(x.root.ID, "actual.parquet")
	if e != nil {
		return e
	}
	h := sha256.New()
	_, e = io.Copy(h, io.NewSectionReader(f, 0, f.Size))
	if e != nil {
		return e
	}
	if string(h.Sum(nil)) != string(x.sha[:]) {
		return fmt.Errorf("actual recalled root different")
	}
	return nil
}
