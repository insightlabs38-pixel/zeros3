package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"
)

type ingest202Paced struct {
	r     *bytes.Reader
	start time.Time
	rate  int64
	done  int64
}

func (p *ingest202Paced) Read(b []byte) (int, error) {
	n, e := p.r.Read(b)
	p.done += int64(n)
	if p.rate > 0 {
		target := p.start.Add(time.Duration(p.done) * time.Second / time.Duration(p.rate))
		if delay := time.Until(target); delay > 0 {
			time.Sleep(delay)
		}
	}
	return n, e
}
func ingest202CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func TestBacklogIngest202Load(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	saved := directPackCompress
	defer func() { directPackCompress = saved }()
	const size = 16 << 20
	for _, family := range []string{"text", "gzip"} {
		path := filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat")
		if family == "gzip" {
			path = filepath.Join(root, "ext94/exact-image-cache/a3.ext4.gz")
		}
		raw, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		for _, clients := range []int{1, 2} {
			if family == "gzip" && clients == 2 {
				continue
			}
			for _, rate := range []int64{0, 20 << 20, 100 << 20} {
				for rep := 0; rep < 2; rep++ {
					for _, comp := range []bool{rep%2 == 0, rep%2 != 0} {
						t.Run(fmt.Sprintf("%s/%d/%d/%d/%t", family, clients, rate, rep, comp), func(t *testing.T) {
							directPackCompress = comp
							s, e := OpenStore(t.TempDir())
							if e != nil {
								t.Fatal(e)
							}
							defer s.Close()
							if e = s.CreateBucket("b"); e != nil {
								t.Fatal(e)
							}
							var wg sync.WaitGroup
							errs := make([]error, clients)
							start := make(chan struct{})
							started := time.Now()
							cpu := ingest202CPU()
							for i := range clients {
								wg.Add(1)
								go func() {
									defer wg.Done()
									<-start
									defer s.beginOp()()
									body := raw[i*size : (i+1)*size]
									r := &ingest202Paced{r: bytes.NewReader(body), start: time.Now(), rate: rate}
									ing, e := s.ingestStream(r, true, ingestOptions{size: size})
									if e != nil {
										errs[i] = e
										return
									}
									_, errs[i] = s.commitIngested("b", fmt.Sprint(i), ing, "application/octet-stream", nil, putCondition{})
								}()
							}
							close(start)
							wg.Wait()
							wall := time.Since(started)
							cpu = ingest202CPU() - cpu
							for _, e := range errs {
								if e != nil {
									t.Fatal(e)
								}
							}
							for i := range clients {
								_, m, e := s.headServed("b", fmt.Sprint(i))
								if e != nil {
									t.Fatal(e)
								}
								rd := s.openServedReader(m, byteRange{0, size - 1})
								h := sha256.New()
								n, e := io.Copy(h, &objectReaderIO{rd: rd})
								rd.close()
								if e != nil || n != size || !bytes.Equal(h.Sum(nil), func() []byte { x := sha256.Sum256(raw[i*size : (i+1)*size]); return x[:] }()) {
									t.Fatal(n, e)
								}
							}
							s.sealSegments()
							var packBytes int64
							var packs int
							for _, p := range s.packSnap().packs {
								_ = p
								packs++
							}
							// Count immutable pack files via native inventory (including rooted packs).
							files, _, _, e := handoffList(s.root, false)
							if e != nil {
								t.Fatal(e)
							}
							for _, f := range files {
								if f.pack != "" {
									packBytes += f.size
								}
							}
							if packs == 0 || packBytes == 0 {
								t.Fatal("no direct packs")
							}
							p, e := s.Verify(true)
							if e != nil || !p.OK() {
								t.Fatal(e, p.Issues)
							}
							t.Logf("family=%s clients=%d rate=%d rep=%d compress=%t wall=%s cpu=%s pack_bytes=%d packs=%d", family, clients, rate, rep, comp, wall, cpu, packBytes, packs)
						})
					}
				}
			}
		}
	}
}
