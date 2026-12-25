package main

// Exact owner test helper declarations extracted from zeros3_authority_test.go.
import (
	"sync/atomic"
	"bytes"
	"io"
	"crypto/sha256"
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

var _ = io.EOF

var g1Exempt atomic.Bool

func g1CDCSpecific(t *testing.T, class string) {
	if authCommitHook == nil {
		return
	}
	g1Exempt.Store(true)
	t.Cleanup(func() { g1Exempt.Store(false) })
}

func g1Pin(s *Store, data []byte) ([32]byte, error) {
	sha := sha256.Sum256(data)
	if rec, err := s.authLoad(sha); err != nil || rec != nil {
		return sha, err
	}
	pieces, err := chunkData(bytes.NewReader(data))
	if err != nil {
		return sha, err
	}
	b := s.newCASBatch()
	defer b.Abort()
	ps := make([]authPiece, len(pieces))
	for i, p := range pieces {
		if _, err := b.Add(p.data); err != nil {
			return sha, err
		}
		ps[i] = authPiece{p.sha, int64(len(p.data))}
	}
	if err := b.Flush(); err != nil {
		return sha, err
	}
	return sha, s.authPublish(&authRecord{SHA: sha, Size: int64(len(data)), Gen: 1, Form: authFormPin, Pieces: ps})
}
