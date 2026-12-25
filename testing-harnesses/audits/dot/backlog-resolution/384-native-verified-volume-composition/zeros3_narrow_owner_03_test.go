package main

// Exact owner test helper declarations extracted from zeros3_authority_test.go.
import (
	"bytes"
	"io"
	"math/rand/v2"
	"testing"
)

type authLab struct {
	t    testing.TB
	dir  string
	s    *Store
	want map[string][]byte
}

func newAuthLab(t testing.TB) *authLab {
	t.Helper()
	l := &authLab{t: t, dir: t.TempDir(), want: map[string][]byte{}}
	l.open()
	if err := l.s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.close() })
	return l
}

func (l *authLab) open() {
	l.t.Helper()
	s, err := OpenStore(l.dir)
	if err != nil {
		l.t.Fatal(err)
	}
	l.s = s
}

func (l *authLab) close() {
	if l.s != nil {
		l.s.Close()
		l.s = nil
	}
}

func (l *authLab) offline(fn func()) {
	l.t.Helper()
	l.close()
	fn()
	l.open()
}

func (l *authLab) put(key string, data []byte) {
	l.t.Helper()
	if _, err := l.s.PutObject("b", key, data, "application/octet-stream", nil); err != nil {
		l.t.Fatal(err)
	}
	l.want[key] = data
}

func (l *authLab) man(key string) manifestV1 {
	_, m := repManifestOf(l.t, l.s, "b", key)
	return m
}

func (l *authLab) read(key string, rng byteRange) []byte {
	return repReadAll(l.t, l.s, l.man(key), rng)
}

func (l *authLab) exact(stage string) {
	l.t.Helper()
	for key, want := range l.want {
		if got := l.read(key, byteRange{0, int64(len(want)) - 1}); !bytes.Equal(got, want) {
			l.t.Fatalf("%s: %s whole read differs", stage, key)
		}
		for _, r := range [][2]int64{{0, 4095}, {12345, 12345 + 65535}, {int64(len(want)) / 3, int64(len(want))/3 + 1<<20}, {int64(len(want)) - 1000, int64(len(want)) - 1}} {
			end := min(r[1], int64(len(want))-1)
			if r[0] > end {
				continue
			}
			if got := l.read(key, byteRange{r[0], end}); !bytes.Equal(got, want[r[0]:end+1]) {
				l.t.Fatalf("%s: %s range %v differs", stage, key, r)
			}
		}
	}
}

func (l *authLab) migrate(p AuthPolicy) AuthReport {
	l.t.Helper()
	p.Apply = true
	if p.Order == "" {
		p.Order = "oldest" // archive order unless a test asks for the production default
	}
	if !p.AllowRep && !p.AllowDelta {
		p.AllowRep, p.AllowDelta = true, true
	}
	rep, err := l.s.AuthorityMigrate(p)
	if err != nil {
		l.t.Fatal(err)
	}
	return rep
}

func (l *authLab) verifyOK(stage string) VerifyResult {
	l.t.Helper()
	res, err := l.s.Verify(true)
	if err != nil || !res.OK() {
		l.t.Fatalf("%s: deep verify err=%v issues=%v", stage, err, res.Issues)
	}
	return res
}

func (l *authLab) reclaim() (gc GCResult) {
	l.t.Helper()
	l.offline(func() {
		var err error
		if gc, err = gcCollect(l.dir, true); err != nil {
			l.t.Fatal(err)
		}
		if _, err = repackStore(l.dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true}); err != nil {
			l.t.Fatal(err)
		}
		if _, err = compactStore(l.dir, authCompactOpts()); err != nil {
			l.t.Fatal(err)
		}
		if gc, err = gcCollect(l.dir, true); err != nil {
			l.t.Fatal(err)
		}
	})
	return gc
}

func authCompactOpts() compactOptions {
	o := defaultCompactOptions()
	o.MinBytes = 1
	return o
}

func authVersion(prev []byte, seed uint64) []byte {
	r := rand.New(rand.NewPCG(seed, 99))
	out := append([]byte(nil), prev...)
	for i := 0; i < 40; i++ { // scattered overwrites
		off := r.IntN(len(out) - 64)
		for j := 0; j < 24+r.IntN(40); j++ {
			out[off+j] = byte(r.IntN(256))
		}
	}
	for i := 0; i < 3; i++ { // insertions shift everything after them
		off := r.IntN(len(out))
		ins := make([]byte, 500+r.IntN(2500))
		for j := range ins {
			ins[j] = byte(r.IntN(256))
		}
		out = append(out[:off], append(ins, out[off:]...)...)
	}
	off := r.IntN(len(out) - 6000)
	return append(out[:off], out[off+4000:]...)
}

func authHistory(seed uint64, n, size int) [][]byte {
	v := genRandomBytes(int64(seed), size)
	out := [][]byte{v}
	for i := 1; i < n; i++ {
		v = authVersion(v, seed*131+uint64(i))
		out = append(out, v)
	}
	return out
}

var _ = io.EOF

func authHistoryLab(t *testing.T, seed uint64, n, size int) *authLab {
	l := newAuthLab(t)
	for i, v := range authHistory(seed, n, size) {
		l.put("k"+string(rune('0'+i)), v)
	}
	return l
}

func OpenStoreT(t *testing.T, dir string) *Store {
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func authComponentSet(t *testing.T, s *Store) map[[32]byte]bool {
	t.Helper()
	files, err := s.authFiles()
	if err != nil {
		t.Fatal(err)
	}
	set := map[[32]byte]bool{}
	for _, f := range files {
		rec, err := s.authLoad(f)
		if err != nil || rec == nil {
			t.Fatalf("record %x: %v", f[:4], err)
		}
		cs, err := s.authRecordChunks(rec)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cs {
			sum, _ := decodeHexSHA256(c.SHA256)
			set[sum] = true
		}
	}
	return set
}
