package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type groupScope1073 struct{ bucket, prefix string }
type groupCapture1073 struct {
	base    *nsTable
	layers  [][][]nsKV[*objectEntry]
	dec     func([]byte) (*objectEntry, error)
	release func()
}

func groupCaptureOpen1073(s *Store, scopes []groupScope1073) (groupCapture1073, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sc := range scopes {
		if _, ok := s.buckets[sc.bucket]; !ok {
			return groupCapture1073{}, errNoSuchBucket
		}
	}
	v, release, err := s.nsObjectView("")
	if err != nil {
		return groupCapture1073{}, err
	}
	c := groupCapture1073{base: v.base.t, dec: v.dec, release: release}
	for _, l := range v.layers {
		c.layers = append(c.layers, l.blocks)
	}
	return c, nil
}
func (c groupCapture1073) scope(sc groupScope1073) (out []snapshotEntryV1, err error) {
	prefix := sc.prefix
	if prefix != "" {
		prefix += "/"
	}
	lo := nsKey(sc.bucket, prefix)
	v := newNSView(c.base, lo, nsObjDead, c.dec, c.layers...)
	for v.next() && bytes.HasPrefix(v.key, []byte(lo)) {
		e, err := v.value()
		if err != nil {
			return nil, err
		}
		out = append(out, snapshotEntryV1{Key: string(v.key[len(sc.bucket)+1:]), ManifestUUID: e.manifestUUID, ManifestSHA256: hex.EncodeToString(e.manifestSHA256[:]), Size: e.size, ETag: e.etag, ContentType: e.contentType})
	}
	return out, v.err
}
func TestBacklogGroupCapture1073(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_1073_ROOT")
	src, err := os.ReadFile(filepath.Join(w, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	scopes := []groupScope1073{{"a", "p"}, {"a", "q"}, {"b", ""}, {"a", "p/deep"}, {"b", "empty"}}
	old := map[string][]byte{}
	for _, bucket := range []string{"a", "b"} {
		if err = s.CreateBucket(bucket); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 96; i++ {
			prefix := []string{"p", "q", "p/deep", "outside"}[i%4]
			key := fmt.Sprintf("%s/%04d", prefix, i)
			off := i * 4096
			if bucket == "b" {
				off += 96 * 4096
			}
			body := src[off : off+4096]
			if _, err = s.PutObject(bucket, key, body, "application/octet-stream", nil); err != nil {
				t.Fatal(err)
			}
			old[bucket+"/"+key] = body
		}
	}
	// Reopen persisted namespace: add overlay edits after opening to cover base plus overlay.
	s.Close()
	s = nil
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8; i++ {
		k := fmt.Sprintf("p/overlay-%d", i)
		body := src[(200+i)*4096 : (201+i)*4096]
		if _, err = s.PutObject("a", k, body, "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
		old["a/"+k] = body
	}
	want := make([][]snapshotEntryV1, len(scopes))
	for i, sc := range scopes {
		want[i], err = s.captureSnapshotEntries(sc.bucket, sc.prefix)
		if err != nil {
			t.Fatal(err)
		}
	}
	end := s.beginOp()
	defer func() {
		if end != nil {
			end()
		}
	}()
	// Invalid group is rejected without any individual native snapshot publication.
	if c, e := groupCaptureOpen1073(s, append(append([]groupScope1073{}, scopes...), groupScope1073{"absent", ""})); e == nil {
		c.release()
		t.Fatal("absent bucket accepted")
	}
	at := time.Now()
	c, err := groupCaptureOpen1073(s, scopes)
	hold := time.Since(at)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if c.release != nil {
			c.release()
		}
	}()
	// Writer completes after capture and before scoped traversal/publication.
	at = time.Now()
	for i, sc := range scopes[:2] {
		key := fmt.Sprintf("%s/%04d", sc.prefix, i)
		if _, err = s.PutObject(sc.bucket, key, src[(220+i)*4096:(221+i)*4096], "application/octet-stream", nil); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.DeleteObject("b", "p/0000"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.PutObject("b", "new", src[230*4096:231*4096], "application/octet-stream", nil); err != nil {
		t.Fatal(err)
	}
	writeTime := time.Since(at)
	ids := make([]string, len(scopes))
	rows := 0
	at = time.Now()
	for i, sc := range scopes {
		got, e := c.scope(sc)
		if e != nil || !reflect.DeepEqual(got, want[i]) {
			t.Fatalf("scope %v captured rows=%d want=%d err=%v", sc, len(got), len(want[i]), e)
		}
		rows += len(got)
		ids[i] = newUUIDv7()
		if e = s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: ids[i], CreatedAt: time.Now().UTC(), SourceBucket: sc.bucket, SourcePrefix: sc.prefix, Entries: got}); e != nil {
			t.Fatal(e)
		}
	}
	pub := time.Since(at)
	c.release()
	c.release = nil
	end()
	end = nil
	// Separate existing snapshots, not a durable group transaction. Old source bodies exact after native reopen.
	s.Close()
	s = nil
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i, sc := range scopes {
		d, e := s.readSnapshot(ids[i])
		if e != nil || !reflect.DeepEqual(d.Entries, want[i]) {
			t.Fatalf("reopened %v rows=%d err=%v", sc, len(d.Entries), e)
		}
		for _, r := range d.Entries {
			body := old[sc.bucket+"/"+r.Key]
			rd, e := s.SnapshotOpenFile(ids[i], r.Key)
			if e != nil {
				t.Fatal(e)
			}
			b := make([]byte, len(body))
			n, e := rd.ReadAt(b, 0)
			if e != nil || n != len(b) || !bytes.Equal(body, b) {
				t.Fatalf("body %s %d %v", r.Key, n, e)
			}
		}
	}
	t.Logf("shared capture scopes=%d rows=%d capture_ns=%d mutations_ns=%d traverse_publish_ns=%d native_reopen=exact", len(scopes), rows, hold.Nanoseconds(), writeTime.Nanoseconds(), pub.Nanoseconds())
}
