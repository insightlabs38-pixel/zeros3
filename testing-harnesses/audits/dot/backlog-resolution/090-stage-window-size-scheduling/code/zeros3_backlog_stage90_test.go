package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

func (s *Store) stage90RecordsParallel(b *packBuilder, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, tmpl *packCompressor, workers int, pause func(int64) error, schedule string) error {
	windowEnd := func(lo int) int {
		hi, bytes := lo, int64(0)
		for hi < len(batch) && hi-lo < stageWindowRecords && (hi == lo || bytes+batch[hi].size <= stageWindowBytes) {
			bytes += batch[hi].size
			hi++
		}
		return hi
	}
	prepare := func(lo, hi, workers int) []stagedRecord {
		out := make([]stagedRecord, hi-lo)
		var order []int
		if schedule != "fifo" && workers > 1 && hi-lo > workers {
			minSize, maxSize := batch[lo].size, batch[lo].size
			for _, c := range batch[lo:hi] {
				minSize = min(minSize, c.size)
				maxSize = max(maxSize, c.size)
			}
			if schedule == "lpt" || maxSize >= 4*max(1, minSize) {
				order = make([]int, hi-lo)
				for i := range order {
					order[i] = i
				}
				slices.SortStableFunc(order, func(i, j int) int {
					return cmp.Compare(batch[lo+j].size, batch[lo+i].size)
				})
			}
		}
		parallelForState(hi-lo, workers, 1, func() *packCompressor {
			if tmpl == nil {
				return nil
			}
			c, ok := stageCompressors.Get().(*packCompressor)
			if !ok {
				c = newPackCompressor()
			}
			c.blockLog, c.blk, c.preset, c.native, c.carry, c.static, c.ref = tmpl.blockLog, tmpl.blk, tmpl.preset, tmpl.native, tmpl.carry, tmpl.static, tmpl.ref
			return c
		}, func(c *packCompressor) {
			if c != nil {
				c.blk, c.dfor, c.preset, c.native, c.carry, c.static, c.ref = nil, nil, false, false, nil, false, nil
				stageCompressors.Put(c)
			}
		}, func(comp *packCompressor, k int) {
			if order != nil {
				k = order[k]
			}
			r := &out[k]
			if payload, logical, codec, ok := comp.carried(batch[lo+k].sum); ok {
				r.payload, r.codec, r.logical = payload, codec, logical
				return
			}
			r.data, r.err = read(batch[lo+k].sum)
			if r.err != nil {
				return
			}

			r.logical = len(r.data)
			payload, codec := comp.encode(r.data)
			if codec != packCodecRaw {
				payload = bytes.Clone(payload) // the encoder reuses its buffer
			}
			r.payload, r.codec = payload, codec
		})
		return out
	}
	type window struct {
		lo   int
		recs []stagedRecord
	}
	start := func(lo int) <-chan window {
		ch := make(chan window, 1)
		hi := windowEnd(lo)
		if tmpl != nil && tmpl.fanout != nil && tmpl.fanout(workers) == 1 {
			// Narrowed: encode in the stage goroutine, not ahead of it,
			// so the pass occupies one core.
			ch <- window{lo, prepare(lo, hi, 1)}
			return ch
		}
		go func() { ch <- window{lo, prepare(lo, hi, workers)} }()
		return ch
	}
	var pending <-chan window
	// Every exit waits for the window being prepared, a panic unwinding
	// through addEncoded included (DF55): its workers read tmpl, batch and
	// the store, which the callers' deferred restores and cleanup change.
	// Before, a panic left the window running: the race detector reports
	// the deferred restore of tmpl against a worker's read, and the P3
	// crash-point test failed with a runtime heap fault in 7-8 of 80 runs.
	defer func() {
		if pending != nil {
			<-pending
		}
	}()
	if len(batch) > 0 {
		pending = start(0)
	}
	for pending != nil {
		w := <-pending
		pending = nil
		if pause != nil {
			var workBytes int64
			for _, record := range w.recs {
				workBytes += int64(record.logical)
			}
			if err := pause(workBytes); err != nil {
				return err
			}
		}
		if next := w.lo + len(w.recs); next < len(batch) {
			pending = start(next)
		}
		for k, r := range w.recs {
			c := batch[w.lo+k]
			if r.err != nil {
				if serr := skip(c, r.err); serr != nil {
					return serr // the deferred wait lets the prepared window finish before the caller removes the staging file
				}
				continue
			}
			b.addEncoded(c.sum, r.logical, r.payload, r.codec)
			if b.limitHit {
				return errMaintStageBudget
			}
		}
	}
	return nil
}

func stage90CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}

type stage90Corpus struct {
	batch []compactCandidate
	data  map[[32]byte][]byte
}

func makeStage90Corpus(t *testing.T, root, kind string) stage90Corpus {
	source, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	opaque, _ := filepath.Glob(filepath.Join(root, "dex77-corpus", "*.apk"))
	slices.Sort(source)
	slices.Sort(opaque)
	if len(source) < 3 || len(opaque) < 3 {
		t.Fatal("missing real data")
	}
	src := make([][]byte, 3)
	apk := make([][]byte, 3)
	for i := range src {
		var e error
		src[i], e = os.ReadFile(source[i])
		if e != nil {
			t.Fatal(e)
		}
		apk[i], e = os.ReadFile(opaque[i])
		if e != nil {
			t.Fatal(e)
		}
	}
	var corpus stage90Corpus
	corpus.data = map[[32]byte][]byte{}
	// Keep a fixed number of records and exact sizes while varying the work position.
	// Actual record bytes are contiguous spans of authentic source and archive files.
	for i := 0; i < 192; i++ {
		n := 16 << 10
		switch kind {
		case "tail-skew":
			if i%32 == 30 {
				n = 128 << 10
			} else if i%32 == 31 {
				n = maxPackedChunkBytes
			}
		case "interleaved":
			if i%7 == 0 {
				n = 128 << 10
			} else if i%17 == 4 {
				n = maxPackedChunkBytes
			}
		case "uniform":
			n = 64 << 10
		}
		b := src[i%3]
		if i%4 == 1 || i%4 == 2 {
			b = apk[i%3]
		}
		off := (i*7919 + i*i*37) % (len(b) - n)
		p := bytes.Clone(b[off : off+n])
		sum := sha256.Sum256(p)
		if _, ok := corpus.data[sum]; ok {
			t.Fatal("duplicate corpus record")
		}
		corpus.data[sum] = p
		corpus.batch = append(corpus.batch, compactCandidate{sum: sum, size: int64(n)})
	}
	return corpus
}
func stage90Load(t *testing.T, s *Store, c stage90Corpus) {
	for i := 0; i < len(c.batch); i += 32 {
		batch := c.batch[i:min(i+32, len(c.batch))]
		b, e := s.newPackBuilder(tierHot, nil, len(batch))
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range batch {
			b.Add(r.sum, c.data[r.sum])
		}
		p, entries, e := b.Finish()
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.publishPack(tierHot, p, entries); e != nil {
			t.Fatal(e)
		}
	}
}
func TestBacklogStage90(t *testing.T) {
	root := os.Getenv("ZEROS3_STAGE90_ROOT")
	for _, kind := range []string{"uniform", "tail-skew", "interleaved"} {
		t.Run(kind, func(t *testing.T) {
			c := makeStage90Corpus(t, root, kind)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			stage90Load(t, s, c)
			var total int64
			for _, r := range c.batch {
				total += r.size
			}
			for _, codec := range []string{"raw", "static", "dense"} {
				t.Run(codec, func(t *testing.T) {
					var reference string
					// Each arm uses the same actual source pack and exact ordered stage output.
					for _, schedule := range []string{"stock", "lpt", "adaptive", "adaptive", "lpt", "stock"} {
						var comp *packCompressor
						if codec != "raw" {
							comp = newBlockCompressor(true, 0)
							comp.static = codec == "static"
							comp.native = codec == "dense"
							if comp.native {
								comp.blockLog = nativeBlockLog
							}
						}
						b, e := s.newPackBuilder(tierWarm, comp, len(c.batch))
						if e != nil {
							t.Fatal(e)
						}
						read := func(sum [32]byte) ([]byte, error) { return s.casReadExcluding(sum, nil) }
						skip := func(r compactCandidate, e error) error { return fmt.Errorf("%x: %w", r.sum, e) }
						var pauses []time.Duration
						last := time.Now()
						pause := func(n int64) error { pauses = append(pauses, time.Since(last)); last = time.Now(); return nil }
						at, cpu := time.Now(), stage90CPU()
						if schedule == "stock" {
							e = s.stageRecordsParallel(b, c.batch, read, skip, comp, 4, pause)
						} else {
							e = s.stage90RecordsParallel(b, c.batch, read, skip, comp, 4, pause, schedule)
						}
						if e != nil {
							b.Abort()
							t.Fatal(e)
						}
						path, entries, e := b.Finish()
						if e != nil {
							t.Fatal(e)
						}
						elapsed, used := time.Since(at), stage90CPU()-cpu
						info, got, e := verifyPackFile(path)
						if e != nil || !slices.Equal(entries, got) {
							t.Fatal("exact native pack", e)
						}
						if reference == "" {
							reference = info.id
						} else if reference != info.id {
							t.Fatal("physical pack identity changed", schedule)
						}
						for i, row := range entries {
							if row.sha != c.batch[i].sum || int64(row.logical) != c.batch[i].size {
								t.Fatal("record order changed", i)
							}
						}
						slices.Sort(pauses)
						t.Logf("family=%s coder=%s schedule=%s records=%d logical=%d physical=%d wall=%s cpu=%s windows=%d max_window=%s", kind, codec, schedule, len(c.batch), total, info.size, elapsed, used, len(pauses), pauses[len(pauses)-1])
						os.Remove(path)
					}
				})
			}
		})
	}
}

// Verify that the scheduler never returns before a worker that owns input and
// scratch has finished, also on ordinary cancellation. No stage is published.
func TestBacklogStage90Cancel(t *testing.T) {
	root := os.Getenv("ZEROS3_STAGE90_ROOT")
	c := makeStage90Corpus(t, root, "tail-skew")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	b, e := s.newPackBuilder(tierWarm, nil, len(c.batch))
	if e != nil {
		t.Fatal(e)
	}
	defer b.Abort()
	var mu sync.Mutex
	active := 0
	read := func(sum [32]byte) ([]byte, error) {
		mu.Lock()
		active++
		mu.Unlock()
		defer func() { mu.Lock(); active--; mu.Unlock() }()
		return c.data[sum], nil
	}
	e = s.stage90RecordsParallel(b, c.batch, read, func(c compactCandidate, e error) error { return e }, nil, 4, func(int64) error { return fmt.Errorf("cancelled fixture") }, "adaptive")
	mu.Lock()
	defer mu.Unlock()
	if e == nil || active != 0 {
		t.Fatal("worker escaped cancellation", e, active)
	}
}
