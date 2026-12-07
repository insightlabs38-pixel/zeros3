package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

type lr174Span struct {
	start, end int
	digest     [32]byte
}

func lr174Split(body []byte, begin, end int) []lr174Span {
	var out []lr174Span
	for at := begin; at < end; {
		n := findCDCBoundary(body[at:min(end, at+cdcMaxChunkSize)], end-at <= cdcMaxChunkSize)
		out = append(out, lr174Span{at, at + n, sha256.Sum256(body[at : at+n])})
		at += n
	}
	return out
}

func lr174Real(t *testing.T, binary bool) []byte {
	t.Helper()
	p := runtime.GOROOT()
	const end = 14 << 20
	out := make([]byte, 0, end)
	if binary {
		for _, f := range []string{"go", "gofmt"} {
			b, e := os.ReadFile(filepath.Join(p, "bin", f))
			if e != nil {
				t.Fatal(e)
			}
			out = append(out, b...)
		}
	} else {
		if e := filepath.WalkDir(filepath.Join(p, "src"), func(n string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if len(out) >= end {
				return filepath.SkipAll
			}
			if d.IsDir() || !strings.HasSuffix(n, ".go") {
				return nil
			}
			b, e := os.ReadFile(n)
			if e != nil {
				return e
			}
			out = append(out, b...)
			return nil
		}); e != nil {
			t.Fatal(e)
		}
	}
	if len(out) < end {
		t.Fatal("short corpus", len(out))
	}
	return out[:end]
}

func TestLR174MultipartAlignment(t *testing.T) {
	const length = 14 << 20
	for id := 0; id < 7; id++ {
		var body []byte
		switch id {
		case 0:
			body = make([]byte, length)
		case 1:
			body = make([]byte, length)
			_, _ = rand.New(rand.NewSource(174)).Read(body)
		case 2:
			body = bytes.Repeat([]byte("namespace storage archive revision for one logical generation\n"), length/60+100)[:length]
		case 3:
			body = bytes.Repeat([]byte("namespace storage archive revision for one logical generation\n"), length/60+100)[:length]
			r := rand.New(rand.NewSource(175))
			for i := 0; i < len(body); i += ((1 << 20) + 107) {
				_, _ = r.Read(body[i:min(i+49149, len(body))])
			}
		case 4:
			body = make([]byte, length)
			run := make([]byte, 127)
			_, _ = rand.New(rand.NewSource(176)).Read(run)
			for i := 0; i < len(body); i += len(run) {
				copy(body[i:], run)
			}
		case 5:
			body = lr174Real(t, false)
		case 6:
			body = lr174Real(t, true)
		}
		canon := lr174Split(body, 0, len(body))
		// Independently exercise the native streaming reader over canonical rows.
		c := newCDCChunker(bytes.NewReader(body))
		for _, s := range canon {
			got, e := c.nextView()
			if e != nil || !bytes.Equal(got, body[s.start:s.end]) {
				t.Fatal("canonical reader mismatch", id, s.start, e)
			}
		}
		c.release()
		nominal := 5 << 20
		k := sort.Search(len(canon), func(i int) bool { return canon[i].end >= nominal })
		aligned := canon[k].end
		fmt.Printf("LR174_BASE %d %d %x %d %d\n", id, len(body), sha256.Sum256(body), len(canon), aligned)
		for _, offset := range []int{-131072, -32768, -8192, -1599, -127, -16, -1, 0, 1, 16, 127, 1599, 8192, 32768, 131072} {
			split := aligned + offset
			if offset < 0 && split < nominal {
				continue
			} // S3 first part must meet the minimum.
			for _, kind := range []int{0, 1} {
				at := split
				if kind == 1 {
					next := sort.Search(len(canon), func(i int) bool { return canon[i].end >= split })
					at = canon[next].end
				}
				source := append(lr174Split(body, 0, at), lr174Split(body, at, len(body))...)
				exact := make(map[int]lr174Span, len(source))
				available := make(map[[32]byte]bool, len(source))
				for _, v := range source {
					exact[v.start] = v
					available[v.digest] = true
				}
				same, post, firstRetry, tailMiss, forcedNew := 0, 0, -1, 0, 0
				var noSpan, missingBody int
				missing := map[[32]byte]int{}
				for _, s := range canon {
					ok := exact[s.start] == s
					if ok {
						same++
					} else {
						noSpan += s.end - s.start
					}
					if s.start >= at {
						post++
						if ok && firstRetry < 0 {
							firstRetry = s.start - at
						}
						if !ok {
							tailMiss = s.end - at
							if s.end-s.start == cdcMaxChunkSize {
								forcedNew++
							}
						}
					}
					if !available[s.digest] {
						missing[s.digest] = s.end - s.start
					}
				}
				for _, n := range missing {
					missingBody += n
				}
				fmt.Printf("LR174 %d %d %d %d %d %d %d %d %d %d %d %d %d\n", id, offset, kind, at-split, len(canon), len(source), same, post, firstRetry, tailMiss, forcedNew, noSpan, missingBody)
			}
		}
	}
}
