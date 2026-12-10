package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"testing"
)

func TestMA1067CaptureBounds(t *testing.T) {
	for _, n := range []int{0, 17, 256 << 10, 256<<10 + 701} {
		s := authZNCapture{limit: int64(n)}
		if n > 0 {
			want := make([]byte, n)
			for i := range want {
				want[i] = byte(i)
			}
			for at := 0; at < n; {
				k := min(n-at, 17117)
				s.Write(want[at : at+k])
				at += k
			}
			if s.overflow || !bytes.Equal(bytes.Join(s.chunks, nil), want) {
				t.Fatal("capture differs")
			}
			var capSum int
			for _, p := range s.chunks {
				capSum += cap(p)
			}
			if capSum > n {
				t.Fatal("capture exceeded cap")
			}
		}
		s.Write([]byte{1})
		if !s.overflow || s.chunks != nil {
			t.Fatal("record must stay dropped when over cap")
		}
	}
}

type ma1064ST struct {
	DType string `json:"dtype"`
	Shape []int  `json:"shape"`
	Off   [2]int `json:"data_offsets"`
}

func ma1067Subset(t *testing.T, step, rows int) []byte {
	t.Helper()
	f, e := os.ReadFile(fmt.Sprintf("../../lr403/fixtures/step%d.safetensors", step))
	if e != nil {
		t.Fatal(e)
	}
	n := int(binary.LittleEndian.Uint64(f[:8]))
	var old map[string]ma1064ST
	if e = json.Unmarshal(f[8:8+n], &old); e != nil {
		t.Fatal(e)
	}
	var keys []string
	for k, v := range old {
		if v.DType == "F16" && len(v.Shape) == 2 {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	dir := make(map[string]ma1064ST)
	var body []byte
	for _, k := range keys {
		v := old[k]
		nbytes := v.Off[1] - v.Off[0]
		if v.Shape[0] > rows {
			v.Shape[0] = rows
			nbytes = 2 * rows * v.Shape[1]
		}
		if nbytes+len(body) > 6<<20 {
			continue
		}
		at := 8 + n + v.Off[0]
		if at < 8+n || at+nbytes > len(f) {
			t.Fatal("unsafe fixture bounds")
		}
		v.Off = [2]int{len(body), len(body) + nbytes}
		dir[k] = v
		body = append(body, f[at:at+nbytes]...)
	}
	h, e := json.Marshal(dir)
	if e != nil {
		t.Fatal(e)
	}
	for len(h)%8 != 0 {
		h = append(h, ' ')
	}
	blob := binary.LittleEndian.AppendUint64(nil, uint64(len(h)))
	blob = append(blob, h...)
	return append(blob, body...)
}

func TestMA1067Match(t *testing.T) {
	c := authZNCapture{limit: 135}
	c.Write([]byte{1, 2, 3})
	cfg := ncNumcoreEncOpts{Workers: 2}
	b := []ncNumcoreBaseIn{{ID: ncNumcoreID{1}, Len: 5}, {ID: ncNumcoreID{2}, Len: 6}}
	a := []ncNumcoreAuxIn{{ID: ncNumcoreID{3}}}
	p := authZNNewPrepared(&c, cfg, b, a)
	if !p.matches(cfg, b, a) || p.capacity != 135 {
		t.Fatal("entry or capacity mismatch")
	}
	if p.matches(cfg, []ncNumcoreBaseIn{b[1], b[0]}, a) {
		t.Fatal("base order mismatch reused")
	}
	if p.matches(cfg, b, []ncNumcoreAuxIn{{ID: ncNumcoreID{4}}}) {
		t.Fatal("aux mismatch reused")
	}
	b[0].Len++
	if p.matches(cfg, b, a) {
		t.Fatal("base size mismatch reused")
	}
	b[0].Len--
	cfg.Workers++
	if p.matches(cfg, b, a) {
		t.Fatal("options mismatch reused")
	}
}
func TestMA1067Native(t *testing.T) {
	for _, s := range []int{1024, 6144} {
		a, b := ma1067Subset(t, 100000, s), ma1067Subset(t, 101000, s)
		l := newAuthLab(t)
		l.s.writeBinaryManifests = true
		l.put("base", a)
		l.put("target", b)
		rep := l.migrate(AuthPolicy{Order: "oldest", MinSaving: .01, MaxDepth: 2, Workers: 2, MaxReadAmp: -1})
		zn := 0
		for _, p := range rep.Plans {
			if p.Reason == "zn7" {
				zn++
			}
		}
		if zn != 1 {
			t.Fatalf("fixture did not publish exact ZN7: %+v", rep.Plans)
		}
		r, e := l.s.authLoad(sha256.Sum256(b))
		if e != nil || r == nil {
			t.Fatal(e)
		}
		q, e := l.s.authRecordBlob(r)
		if e != nil {
			t.Fatal(e)
		}
		got := fmt.Sprintf("%x", sha256.Sum256(q))
		want := map[int]string{1024: "eb412c6bf5079f3491c40f1190c18cadb31836a0dc87b23d9bfad0548bd8e125", 6144: "3bb1a39ef1dbd49a2b3a2338adec57c939301301369899d16c7ed4c7abc28bf3"}
		if got != want[s] {
			t.Fatal("materialized container differs", got)
		}
		if _, e := l.s.finishAuthorityArchive(context.Background(), 0); e != nil {
			t.Fatal(e)
		}
		l.close()
		l.open()
		read := gf2SignedReader(t, l)
		if !bytes.Equal(read("target", 0, 0), b) || !bytes.Equal(read("target", 10987, 4096), b[10987:10987+4096]) {
			t.Fatal("signed archive differs")
		}
		l.verifyOK("numeric cache exact result")
		l.close()
	}
}
