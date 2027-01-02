package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

var marker5526 = errors.New("explicit short read error")

type fault5526 struct {
	b           []byte
	stop, chunk int
	fail        bool
}

func (f fault5526) ReadAt(p []byte, off int64) (int, error) {
	if off >= int64(f.stop) {
		if f.fail {
			return 0, marker5526
		}
		return 0, io.EOF
	}
	n := min(len(p), f.stop-int(off))
	if f.chunk > 0 && n > f.chunk {
		n = f.chunk
	}
	got := copy(p[:n], f.b[off:])
	if int(off)+got >= f.stop {
		if f.fail {
			return got, marker5526
		}
		if got < len(p) {
			return got, io.EOF
		}
	}
	return got, nil
}
func TestNativeGroupKnownRead5526(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5526"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	oldTarget, oldLive := agTargetBytes, agCompactLive
	agTargetBytes, agCompactLive = 197000, .99
	defer func() { agTargetBytes, agCompactLive = oldTarget, oldLive }()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	if e = s.CreateBucket("actual"); e != nil {
		t.Fatal(e)
	}
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 8192), 4<<20)
	var bodies [][]byte
	seen := map[[32]byte]bool{}
	put := func(n int) {
		for len(bodies) < n && sc.Scan() {
			p := bytes.Clone(sc.Bytes())
			h := sha256.Sum256(p)
			if seen[h] {
				continue
			}
			seen[h] = true
			key := fmt.Sprintf("p%05d", len(bodies))
			if _, e := s.PutObject("actual", key, p, "application/json", nil); e != nil {
				t.Fatal(e)
			}
			_, m, e := s.HeadObject("actual", key)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.authEnsurePin(&authObj{sha: h, man: m, bucket: "actual", key: key}); e != nil {
				t.Fatal(e)
			}
			bodies = append(bodies, p)
		}
		if e := sc.Err(); e != nil || len(bodies) != n {
			t.Fatal(len(bodies), e)
		}
	}
	put(2048)
	if e = s.agRefresh(); e != nil {
		t.Fatal(e)
	}
	g := s.auth.ag.groups[s.auth.ag.last]
	if g == nil || g.sealed || len(g.ents) != 2048 {
		t.Fatal("real active", g)
	}
	seq := g.seq
	b, e := os.ReadFile(s.agPath(seq))
	if e != nil {
		t.Fatal(e)
	}
	stock, e := io.ReadAll(io.NewSectionReader(g.f, 0, g.size))
	if e != nil || !bytes.Equal(stock, b) {
		t.Fatal(e)
	}
	actual, e := agReadGroupBytes(g.f, g.size)
	if e != nil || !bytes.Equal(stock, actual) {
		t.Fatal(e)
	}
	for _, n := range []int64{0, 1, 63, 4096, int64(len(b)), int64(len(b)) + 17, 2 << 20, (2 << 20) + 1} {
		for _, fail := range []bool{false, true} {
			for _, delta := range []int{0, 1, 37, 4096} {
				for _, chunk := range []int{0, 17, 4096} {
					r := fault5526{b, min(len(b), max(0, int(n)-delta)), chunk, fail}
					a, ae := io.ReadAll(io.NewSectionReader(r, 0, n))
					c, ce := agReadGroupBytes(r, n)
					if !bytes.Equal(a, c) || !errors.Is(ae, ce) || !errors.Is(ce, ae) {
						t.Fatal("error semantics", n, fail, delta, chunk, len(a), len(c), ae, ce)
					}
				}
			}
		}
	}
	actualGroup, e := agOpenGroup(s.agPath(seq), seq)
	if e != nil || !slices.Equal(g.ents, actualGroup.ents) || actualGroup.end != g.end {
		t.Fatal("active read", e)
	}
	actualGroup.f.Close()
	shared, e := OpenStoreShared(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if shared != nil {
			shared.Close()
		}
	}()
	if e = shared.agRefresh(); e != nil {
		t.Fatal(e)
	}
	put(2080)
	if s.auth.ag.last <= seq || !s.auth.ag.groups[seq].sealed {
		t.Fatal("rollover absent")
	}
	if e = shared.agRefresh(); e != nil {
		t.Fatal(e)
	}
	if shared.auth.ag.last != s.auth.ag.last || !shared.auth.ag.groups[seq].sealed {
		t.Fatal("shared tail state")
	}
	if r, e := shared.authLoad(sha256.Sum256(bodies[2079])); e != nil || r == nil {
		t.Fatal("shared added pin", e)
	}
	if e = shared.Close(); e != nil {
		t.Fatal(e)
	}
	shared = nil
	for i := 0; i < 32; i++ {
		if e = s.AuthorityRevert(sha256.Sum256(bodies[i])); e != nil {
			t.Fatal("retire", i, e)
		}
	}
	rep, e := s.agCompact(false)
	if e != nil || rep.Compacted == 0 || rep.FramesCopied == 0 {
		t.Fatal("native mixed compaction", rep, e)
	}
	t.Logf("real group bytes%d rewritten groups%d copied frames%d", len(b), rep.Compacted, rep.FramesCopied)
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("deep", e, vr)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	for i, q := range bodies {
		if i >= 32 && i%23 != 0 {
			continue
		}
		h := sha256.Sum256(q)
		r, e := s.authLoad(h)
		if e != nil || ((r == nil) != (i < 32)) {
			t.Fatal("retirement state", i, e)
		}
		_, got, e := s.GetObject("actual", fmt.Sprintf("p%05d", i))
		if e != nil || !bytes.Equal(got, q) {
			t.Fatal("readback", i, e)
		}
	}
	vr, e = s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("deep reopen", e, vr)
	}
}
