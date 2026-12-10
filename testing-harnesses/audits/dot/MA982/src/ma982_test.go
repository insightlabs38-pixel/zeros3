package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma982Window atomic.Int64

type ma982Count struct {
	r            io.ReaderAt
	calls, bytes int64
}

func (c *ma982Count) ReadAt(b []byte, p int64) (int, error) {
	n, e := c.r.ReadAt(b, p)
	c.calls++
	c.bytes += int64(n)
	return n, e
}
func ma982CPU() int64 {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return (u.Utime.Sec+u.Stime.Sec)*1e6 + u.Utime.Usec + u.Stime.Usec
}
func TestMA982SQLiteConstructor(t *testing.T) {
	for _, f := range []struct {
		name  string
		small bool
	}{
		{"current-512", false}, {"current-1024", false}, {"current-4096", false},
	} {
		t.Run(fmt.Sprintf("%s/%v", f.name, f.small), func(t *testing.T) {
			path := "../data/" + f.name + ".db"
			data, e := os.ReadFile(path)
			mustOK(t, e)
			n := len(data)
			if f.small {
				n = 64<<10 + 17
			}
			exact := data[:n]
			// Small prefix is a structural range control, not a complete standalone SQLite DB.
			l := newAuthLab(t)
			l.put("data.db", exact)
			man := l.man("data.db")
			var rootID [32]byte
			for _, arm := range []int64{0, 64 << 10} {
				ma982Window.Store(arm)
				root, e := l.s.repConstruct(man)
				mustOK(t, e)
				if rootID == ([32]byte{}) {
					rootID = root.Rep
				} else if root.Rep != rootID {
					t.Fatal("native representation identity changed")
				}
				source := l.s.newRepSource(root.Descs, nil)
				env := &repEnv{Src: source, Limits: repProdLimits}
				var restored bytes.Buffer
				nn, hh, e := env.reconstruct(root.Rep, &restored)
				mustOK(t, e)
				source.close()
				if nn != int64(n) || hh != sha256.Sum256(exact) || !bytes.Equal(exact, restored.Bytes()) {
					t.Fatal("native whole SQLite proof differs")
				}
				t.Logf("MA982 native fixture=%s arm=%d id=%x bytes=%d", f.name, arm, root.Rep, n)
			}

			file, e := os.Open(path)
			mustOK(t, e)
			defer file.Close()
			for _, route := range []string{"file", "manifest"} {
				var want [32]byte
				work := func(arm int64) (proof [32]byte, calls, read, alloc, wall, cpu int64) {
					ma982Window.Store(arm)
					var reader io.ReaderAt = file
					if route == "manifest" {
						a := l.s.newAuthObjAt(man)
						defer a.close()
						reader = a
					}
					r := &ma982Count{r: reader}
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					now, beg := time.Now(), ma982CPU()
					h := sha256.New()
					head, nodes, e := sqliteEncode(r, int64(n), func(id [32]byte, data []byte, node bool) error {
						h.Write(id[:])
						var q [9]byte
						binary.LittleEndian.PutUint64(q[:], uint64(len(data)))
						if node {
							q[8] = 1
						}
						h.Write(q[:])
						return nil
					})
					mustOK(t, e)
					h.Write(head)
					for _, node := range nodes {
						h.Write(node[:])
					}
					copy(proof[:], h.Sum(nil))
					wall, cpu = time.Since(now).Microseconds(), ma982CPU()-beg
					runtime.ReadMemStats(&after)
					return proof, r.calls, r.bytes, int64(after.TotalAlloc - before.TotalAlloc), wall, cpu
				}
				want, _, _, _, _, _ = work(0)
				arms := []int64{0, 64 << 10}
				for round := range 4 {
					for j := range arms {
						arm := arms[(round+j)%len(arms)]
						h, k, read, b, w, c := work(arm)
						if h != want || h == ([32]byte{}) {
							t.Fatal("SQLite emitted repeated component or recipe order differs", route, arm)
						}
						t.Logf("MA982 fixture=%s small=%v route=%s round=%d arm=%d input=%d proof=%x calls=%d read=%d B=%d wall=%d cpu=%d", f.name, f.small, route, round, arm, n, h, k, read, b, w, c)
					}
				}
			}
		})
	}
	ma982Window.Store(0)
}
