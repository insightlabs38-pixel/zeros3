package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func BenchmarkMA99Encode(b *testing.B) {
	s, e := OpenStore(b.TempDir())
	if e != nil {
		b.Fatal(e)
	}
	defer s.Close()
	s.rep.hardCodecs.Store(true)
	type spec struct {
		path string
		k    repKind
	}
	var files []spec
	for _, p := range ma99Paths(b) {
		if strings.Contains(p, "wide-none") || strings.Contains(p, "go-snappy-1") {
			files = append(files, spec{p, repKindSST})
		}
	}
	files = append(files, spec{os.Getenv("MA99_PARQUET"), repKindParquet})
	for _, v := range files {
		d := ma99GoRead(b, v.path)
		b.Run(filepath.Base(v.path), func(b *testing.B) {
			b.SetBytes(int64(len(d)))
			b.ReportAllocs()
			for b.Loop() {
				bb := s.newRepBuilder(int64(len(d)), nil, nil)
				bb.sink.Abort()
				bb.src.mem = make(map[[32]byte][]byte)
				bb.sink = bb.newSink()
				o, e := bb.encodeStructured(bytes.NewReader(d), int64(len(d)), v.k)
				if e != nil || len(o.Recipe) == 0 {
					b.Fatal(v.path, e)
				}
				bb.close()
			}
		})
	}
}
func TestMA99SignedReopen(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.rep.hardCodecs.Store(true)
	s.setRepMode(repModePrefer)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	bodies := map[string][]byte{}
	var keys []string
	for _, p := range ma99Paths(t) {
		if !strings.Contains(p, "go-snappy-1") && !strings.Contains(p, "tiny-snappy") {
			continue
		}
		key := filepath.Base(p)
		d := ma99GoRead(t, p)
		ing, e := s.ingestStream(bytes.NewReader(d), true, ingestOptions{size: int64(len(d)), overlapFlush: true})
		if e != nil {
			t.Fatal(p, e)
		}
		entry, e := s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
		if e != nil {
			t.Fatal(e)
		}
		r, e := s.loadRepRoot(entry.manifestUUID)
		if e != nil {
			t.Fatal("SST root", key, e)
		}
		src := s.newRepSource(r.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		call, e := env.open(r.Rep)
		if e != nil || call.Rep.Kind != repKindSST {
			t.Fatal(key, "native kind", e)
		}
		t.Logf("signed root %s digest=%x recipe=%x", key, r.Rep, sha256.Sum256(call.Rep.Recipe))
		src.close()
		bodies[key] = d
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		t.Fatal("no SST targets")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	s.rep.hardCodecs.Store(true)
	s.setRepMode(repModePrefer)
	proof, e := s.Verify(true)
	if e != nil || !proof.OK() {
		t.Fatal("reopen verify", e)
	}
	c := Credentials{AccessKeyID: "ma99-test", SecretAccessKey: "local-test-fixture-secret"}
	srv := NewServer(s, c, "us-east-1")
	for _, k := range keys {
		p := bodies[k]
		for _, q := range [][2]int{{0, len(p)}, {0, 4096}, {len(p) / 2, len(p)/2 + 4096}, {len(p) - 32, len(p)}} {
			r := httptest.NewRequest("GET", "/b/"+k, nil)
			want := 200
			if q != [2]int{0, len(p)} {
				r.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", q[0], q[1]-1))
				want = 206
			}
			if e = signSigV4Request(r, c, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(nil)), time.Now()); e != nil {
				t.Fatal(e)
			}
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, r)
			if w.Code != want || !bytes.Equal(w.Body.Bytes(), p[q[0]:q[1]]) {
				t.Fatal(k, q, w.Code)
			}
			t.Logf("signed %s %d-%d hash=%x", k, q[0], q[1], sha256.Sum256(w.Body.Bytes()))
		}
	}
}

func FuzzMA99SSTSplit(f *testing.F) {
	f.Add([]byte{1, 1, 0, 0, 0, 0, 0})
	f.Add([]byte{1, 1, 7, 3, 4, 0, 32, 3, 1})
	f.Fuzz(func(t *testing.T, p []byte) {
		if len(p) == 0 || len(p) > 4096 {
			return
		}
		n := int(p[0] % 32)
		h := p[1:]
		var o repObject
		o.Kind = repKindSST
		o.Recipe = h
		o.Size = int64(len(p) % 77)
		var joined []byte
		joined = append(joined, h...)
		for i := 0; i < n; i++ {
			a := sha256.Sum256([]byte{byte(i)})
			o.Members = append(o.Members, repMember{Role: repStored, SHA: a})
			joined = append(joined, a[:]...)
		}
		rec, ref := repSSParseRecipe(joined, repStructuredSSTLimits())
		if ref == nil && rec.Size != o.Size {
			ref = errRepCorrupt
		}
		c := &repCall{Rep: &o}
		err := (repSCsstDecoder{}).Expand(c, func([32]byte) { t.Fatal("unexpected CAS reference") })
		if (err != nil) != (ref != nil) {
			t.Fatal("split acceptance changed", err, ref)
		}
		if ref == errRepCorrupt && !errors.Is(err, ref) {
			t.Fatal("declared size authority")
		}
	})
}
