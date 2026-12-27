package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type mirrorDelta2252 struct {
	Base string                        `json:"base"`
	Meta ChangesMirror                 `json:"meta"`
	Put  map[string]ChangesMirrorEntry `json:"put,omitempty"`
	Del  []string                      `json:"del,omitempty"`
}

func mirrorHash2252(st ChangesMirror) string {
	b, e := json.Marshal(st)
	if e != nil {
		panic(e)
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
func makeDelta2252(a, b ChangesMirror) mirrorDelta2252 {
	d := mirrorDelta2252{Base: mirrorHash2252(a), Meta: b, Put: map[string]ChangesMirrorEntry{}}
	d.Meta.Objects = nil
	for k, v := range b.Objects {
		if old, ok := a.Objects[k]; !ok || old != v {
			d.Put[k] = v
		}
	}
	for k := range a.Objects {
		if _, ok := b.Objects[k]; !ok {
			d.Del = append(d.Del, k)
		}
	}
	return d
}
func frame2252(d mirrorDelta2252) []byte {
	payload, e := json.Marshal(d)
	if e != nil {
		panic(e)
	}
	var b bytes.Buffer
	var n [8]byte
	binary.LittleEndian.PutUint64(n[:], uint64(len(payload)))
	b.Write(n[:])
	b.Write(payload)
	h := sha256.Sum256(payload)
	b.Write(h[:])
	return b.Bytes()
}
func replayMirror2252(base ChangesMirror, data []byte) (ChangesMirror, int, error) {
	for len(data) > 0 {
		if len(data) < 8 {
			return base, len(data), nil
		}
		n := binary.LittleEndian.Uint64(data[:8])
		if n > 1<<28 {
			return base, 0, fmt.Errorf("frame bound")
		}
		if n > uint64(len(data)-8) || uint64(len(data)-8)-n < 32 {
			return base, len(data), nil
		}
		b := data[8 : 8+int(n)]
		h := sha256.Sum256(b)
		if !bytes.Equal(h[:], data[8+int(n):8+int(n)+32]) {
			return base, 0, fmt.Errorf("frame digest")
		}
		var d mirrorDelta2252
		if e := json.Unmarshal(b, &d); e != nil {
			return base, 0, e
		}
		if d.Base != mirrorHash2252(base) {
			return base, 0, fmt.Errorf("base mismatch")
		}
		for k := range d.Put {
			if d.Meta.Objects != nil {
				return base, 0, fmt.Errorf("unexpected full map")
			}
			_ = k
		}
		m := make(map[string]ChangesMirrorEntry, len(base.Objects)+len(d.Put))
		for k, v := range base.Objects {
			m[k] = v
		}
		for _, k := range d.Del {
			delete(m, k)
		}
		for k, v := range d.Put {
			m[k] = v
		}
		base = d.Meta
		base.Objects = m
		data = data[8+int(n)+32:]
	}
	return base, 0, nil
}
func TestBacklogMirrorPageCheckpoint2252(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	const bucket = "mirror2252"
	must(s.CreateBucket(bucket))
	cred := Credentials{AccessKeyID: "LOCAL2252", SecretAccessKey: "MirrorIncremental2252"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
	src, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	lines := bytes.Split(src, []byte{10})
	key := func(i int) string { return fmt.Sprintf("actual-%07d", i) }
	put := func(i, j int) {
		b := append([]byte(nil), lines[(i*97+j*127)%len(lines)]...)
		b = append(b, []byte(fmt.Sprintf("\nsource-coordinate=%d/%d", i, j))...)
		r, _, e := cfg.signAndDo(ctx, http.MethodPut, "/"+bucket+"/"+key(i), b, nil)
		must(e)
		if r.StatusCode != 200 {
			t.Fatal("put", r.StatusCode)
		}
	}
	del := func(i int) {
		r, _, e := cfg.signAndDo(ctx, http.MethodDelete, "/"+bucket+"/"+key(i), nil, nil)
		must(e)
		if r.StatusCode != 204 {
			t.Fatal("delete", r.StatusCode)
		}
	}
	d := t.TempDir()
	m := &changesMirror{dir: d, src: changesFrom(cfg), get: changesS3Get(cfg)}
	must(m.load(bucket, ""))
	for i := 0; i < 1024; i++ {
		put(i, 0)
	}
	must(m.run(ctx, 0, 0))
	if len(m.st.Objects) != 1024 || m.st.Cursor == "" || len(m.st.Pending) > 0 {
		t.Fatal("initial", len(m.st.Objects), m.st.Pending)
	}
	initial, e := os.ReadFile(m.statePath())
	must(e)
	decode := func(b []byte) ChangesMirror { var x ChangesMirror; must(json.Unmarshal(b, &x)); return x }
	base := decode(initial)
	prev := base
	var full, delta int64
	var wal bytes.Buffer
	logpath := filepath.Join(t.TempDir(), "page-deltas")
	f, e := os.OpenFile(logpath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0600)
	must(e)
	defer f.Close()
	var ds, rs time.Duration
	for page := 1; page <= 12; page++ {
		for n := 0; n < 12; n++ {
			put((page*63+n*7)%1024, page)
		}
		for n := 0; n < 3; n++ {
			del((page*57 + n*19 + 13) % 1024)
		}
		put(1024+page, page)
		must(m.run(ctx, 0, 0))
		b, e := os.ReadFile(m.statePath())
		must(e)
		now := decode(b)
		full += int64(len(b))
		start := time.Now()
		r := frame2252(makeDelta2252(prev, now))
		_, e = f.Write(r)
		must(e)
		must(f.Sync())
		ds += time.Since(start)
		delta += int64(len(r))
		wal.Write(r)
		start = time.Now()
		got, tail, e := replayMirror2252(base, wal.Bytes())
		must(e)
		rs += time.Since(start)
		if tail != 0 || !reflect.DeepEqual(got, now) {
			t.Fatal("replay not exact", page, tail)
		}
		// Every incomplete final frame must recover exactly the prior durable page.
		if page == 12 {
			for _, cut := range []int{1, 7, 8, len(r) / 2, len(r) - 1} {
				prefix := wal.Bytes()[:wal.Len()-len(r)+cut]
				old, tail, e := replayMirror2252(base, prefix)
				must(e)
				if tail != cut || !reflect.DeepEqual(old, prev) {
					t.Fatal("incomplete checkpoint", cut, tail)
				}
			}
		}
		prev = now
	}
	must(f.Close())
	actual, e := os.ReadFile(logpath)
	must(e)
	if !bytes.Equal(actual, wal.Bytes()) {
		t.Fatal("on-disk delta mismatch")
	}
	final, tail, e := replayMirror2252(base, actual)
	must(e)
	if tail != 0 || !reflect.DeepEqual(final, prev) {
		t.Fatal("final state")
	}
	if delta >= full/4 {
		t.Fatal("insufficient delta reduction", delta, full)
	}
	t.Logf("actual native signed mirror: %d initial, %d final objects; twelve full checkpoint bytes %d vs framed delta %d; initial %d; delta serialization+sync %v, cumulative replay %v; all intermediate and interrupted final records exact", len(base.Objects), len(final.Objects), full, delta, len(initial), ds, rs)
}
