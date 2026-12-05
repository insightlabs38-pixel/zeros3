package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"
)

func ma85Put(s *Store, key string, p []byte) (*objectEntry, error) {
	defer s.beginOp()()
	ing, err := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p)), overlapFlush: true})
	if err != nil {
		return nil, err
	}
	return s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
}

func TestMA85NativeSigned(t *testing.T) {
	t.Setenv("ZEROS3_EXPERIMENTAL_ONNX", "1")

	rootDir := t.TempDir()
	store, err := OpenStore(rootDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	store.setRepMode(repModePrefer)
	if err = store.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	wantData := map[string][]byte{}

	for _, name := range []string{"bert.onnx", "gpt2.safetensors", "story.gguf"} {
		p := ma85LayoutAsset(t, name)
		spans, e := repModelLayout(bytes.NewReader(p), int64(len(p)))
		if e != nil {
			t.Fatal(e)
		}
		big := -1
		for i, q := range spans {
			if q.name != "" && (big < 0 || q.end-q.begin > spans[big].end-spans[big].begin) {
				big = i
			}
		}
		if big < 0 {
			t.Fatal("no tensor")
		}
		for rev := 0; rev < 3; rev++ {
			got := bytes.Clone(p)
			for j := 0; j < rev; j++ {
				at := spans[big].begin + int64(13*j)
				if at < spans[big].end {
					got[at] ^= byte(j + 1)
				}
			}
			if _, err = ma85Put(store, name, got); err != nil {
				t.Fatal(err)
			}
			wantData[name] = got
			entry, man, err := store.HeadObject("b", name)
			if err != nil {
				t.Fatal(err)
			}
			r, err := store.loadRepRoot(entry.manifestUUID)
			if err != nil {
				t.Fatalf("native model root missing for %s: %v", name, err)
			}
			src := store.newRepSource(r.Descs, nil)
			env := &repEnv{Src: src, Limits: repProdLimits}
			call, e := env.open(r.Rep)
			if e != nil {
				t.Fatal(e)
			}
			if call.Rep.Kind != repKindModel {
				t.Fatalf("%s uses kind %d", name, call.Rep.Kind)
			}
			selected, e := repMDModelNames(call)
			if e != nil || len(selected) < 1 {
				t.Fatalf("names %d %v", len(selected), e)
			}
			t.Logf("native %s rev=%d recipe=%x rep=%x members=%d bytes=%d", name, rev, sha256.Sum256(call.Rep.Recipe), r.Rep, len(call.Rep.Members), man.TotalLength)
			src.close()
		}
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = OpenStore(rootDir)
	if err != nil {
		t.Fatal(err)
	}
	store.setRepMode(repModePrefer)
	if report, err := store.Verify(true); err != nil || !report.OK() {
		t.Fatalf("deep verify: %v %v", err, report.Issues)
	}
	c := Credentials{AccessKeyID: "ma85-experiment", SecretAccessKey: "ma85-disposable-fixture"}
	srv := NewServer(store, c, "us-east-1")
	for k, p := range wantData {
		for _, r := range [][2]int{{0, len(p)}, {1, 107}, {len(p) / 3, len(p)/3 + 4096}, {len(p) - 4096, len(p)}} {
			q := httptest.NewRequest("GET", "/b/"+k, nil)
			want := 200
			if r != [2]int{0, len(p)} {
				q.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", r[0], r[1]-1))
				want = 206
			}
			if e := signSigV4Request(q, c, "us-east-1", fmt.Sprintf("%x", sha256.Sum256(nil)), time.Now()); e != nil {
				t.Fatal(e)
			}
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, q)
			if w.Code != want || !bytes.Equal(w.Body.Bytes(), p[r[0]:r[1]]) {
				t.Fatalf("signed %s %v: %d", k, r, w.Code)
			}
			t.Logf("signed %s %d:%d %x", k, r[0], r[1], sha256.Sum256(w.Body.Bytes()))
		}
	}
}
