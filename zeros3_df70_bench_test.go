package main

// DF70: object reconstruction from a resolved manifest/authority record to requested bytes.
// go test -run '^$' -bench DF70 -benchtime 20x . (ZEROS3_DF70_FIX=cdc4m,auth4m selects fixtures)

import (
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type df70Fix struct {
	s    *Store
	keys []string
	mans []manifestV1
	want [][]byte
}

var df70Fixes sync.Map

// df70Fixture: four edited versions (authVersion) of one random or text object per family, fam families.
// "auth*" migrates them to authority deltas and reclaims their CDC chunks; "cdc*" keeps the chunk lists.
func df70Fixture(b testing.TB, name string) *df70Fix {
	if v, ok := df70Fixes.Load(name); ok {
		return v.(*df70Fix)
	}
	auth := strings.HasPrefix(name, "auth")
	text := strings.Contains(name, "txt")
	size := 4 << 20
	if strings.Contains(name, "16m") {
		size = 16 << 20
	}
	dir, err := os.MkdirTemp("", "df70-"+name+"-")
	mustOKTB(b, err)
	l := &authLab{t: b, dir: dir, want: map[string][]byte{}}
	l.open()
	mustOKTB(b, l.s.CreateBucket("b"))
	f := &df70Fix{}
	const fams, vers = 2, 4
	for fam := range fams {
		var v []byte
		if text {
			v = df64Text(uint64(fam+1), size)
		} else {
			v = genRandomBytes(int64(fam+1), size)
		}
		for i := range vers {
			if i > 0 {
				v = authVersion(v, uint64(fam*131+i))
			}
			key := fmt.Sprintf("f%d/v%d", fam, i)
			l.put(key, append([]byte(nil), v...))
			f.keys = append(f.keys, key)
		}
	}
	if auth {
		rep := l.migrate(AuthPolicy{AllowDelta: true, AllowRep: false, NoReadCost: true})
		b.Logf("migrate: objects %d admitted %d kept %d added %d", rep.Objects, rep.Admitted, rep.KeptCDC, rep.AddedBytes)
		l.reclaim()
	} else {
		l.offline(func() {
			_, err := repackStore(dir, repackOptions{TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true})
			mustOKTB(b, err)
		})
	}
	f.s = l.s
	for _, k := range f.keys {
		f.mans = append(f.mans, l.man(k))
		f.want = append(f.want, l.want[k])
	}
	b.Logf("fixture %s: %d objects, dir %s, bytes %d", name, len(f.keys), dir, dirBytes(b, dir))
	df70Fixes.Store(name, f)
	return f
}

func df70Drain(b testing.TB, rd objectReader) (n int64) {
	defer rd.close()
	for {
		p, err := rd.next()
		if err == io.EOF {
			return n
		}
		if err != nil {
			b.Fatal(err)
		}
		n += int64(len(p))
	}
}

func BenchmarkDF70Read(b *testing.B) {
	fixes := strings.Split(cmpOrEnv("ZEROS3_DF70_FIX", "cdc4m,auth4m,authtxt4m"), ",")
	for _, name := range fixes {
		f := df70Fixture(b, name)
		for _, mode := range []struct {
			name string
			n    int64 // 0: whole
		}{{"whole", 0}, {"r4k", 4 << 10}, {"r64k", 64 << 10}, {"r1m", 1 << 20}} {
			b.Run(name+"/"+mode.name, func(b *testing.B) {
				r := rand.New(rand.NewPCG(70, 1))
				var bytes int64
				b.ReportAllocs()
				for i := 0; b.Loop(); i++ {
					k := i % len(f.mans)
					man := f.mans[k]
					rng := byteRange{0, man.TotalLength - 1}
					if mode.n > 0 {
						st := r.Int64N(man.TotalLength - mode.n)
						rng = byteRange{st, st + mode.n - 1}
					}
					bytes += df70Drain(b, f.s.openObjectReader(man, rng))
				}
				b.SetBytes(bytes / int64(b.N))
			})
		}
	}
}

func cmpOrEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

// BenchmarkDF70Par: whole reads from ZEROS3_DF70_PAR (default 4) clients; reports process CPU per read.
func BenchmarkDF70Par(b *testing.B) {
	par, _ := strconv.Atoi(cmpOrEnv("ZEROS3_DF70_PAR", "4"))
	for _, name := range strings.Split(cmpOrEnv("ZEROS3_DF70_FIX", "auth4m"), ",") {
		f := df70Fixture(b, name)
		b.Run(name, func(b *testing.B) {
			var next atomic.Int64
			var ru0, ru1 syscall.Rusage
			syscall.Getrusage(syscall.RUSAGE_SELF, &ru0)
			b.ReportAllocs()
			b.ResetTimer()
			var wg sync.WaitGroup
			for range par {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for {
						i := next.Add(1) - 1
						if i >= int64(b.N) {
							return
						}
						man := f.mans[i%int64(len(f.mans))]
						df70Drain(b, f.s.openObjectReader(man, byteRange{0, man.TotalLength - 1}))
					}
				}()
			}
			wg.Wait()
			b.StopTimer()
			syscall.Getrusage(syscall.RUSAGE_SELF, &ru1)
			cpu := time.Duration(syscall.TimevalToNsec(ru1.Utime) + syscall.TimevalToNsec(ru1.Stime) - syscall.TimevalToNsec(ru0.Utime) - syscall.TimevalToNsec(ru0.Stime))
			b.ReportMetric(float64(cpu.Nanoseconds())/float64(b.N), "cpu-ns/op")
		})
	}
}
