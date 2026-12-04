package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"testing"
	"time"
)

type lr15Inflater struct {
	r      *gzip.Reader
	source bytes.Reader
}

func (z *lr15Inflater) open(p []byte) ([]byte, error) {
	if len(p) == 0 {
		return nil, errors.New("empty local compressed page")
	}
	if p[0] == 0 {
		return p[1:], nil
	}
	if p[0] != 1 || len(p) < 18 {
		return nil, errors.New("bad local compressed envelope")
	}
	n := binary.LittleEndian.Uint32(p[len(p)-4:])
	if n > metaPageLimit {
		return nil, errors.New("declared local decoded page too large")
	}
	z.source.Reset(p[1:])
	var e error
	if z.r == nil {
		z.r, e = gzip.NewReader(&z.source)
	} else {
		e = z.r.Reset(&z.source)
	}
	if e != nil {
		return nil, e
	}
	b := make([]byte, n)
	if _, e = io.ReadFull(z.r, b); e != nil {
		return nil, e
	}
	var extra [1]byte
	if size, e := z.r.Read(extra[:]); size != 0 || e != io.EOF {
		return nil, errors.New("local gzip page end does not match")
	}
	if e := z.r.Close(); e != nil {
		return nil, e
	}
	return b, nil
}

type lr15Cache struct {
	pages                   [4][]byte
	keys                    [4]lr15Digest
	next, cursz, peak, hits int
}

func (c *lr15Cache) reader(read lr15Read) lr15Read {
	return func(h lr15Digest) ([]byte, error) {
		for i, p := range c.pages {
			if p != nil && c.keys[i] == h {
				c.hits++
				return p, nil
			}
		}
		p, e := read(h)
		if e != nil {
			return nil, e
		}
		if sha256.Sum256(p) != h {
			return nil, errors.New("immutable cached native page mismatch")
		}
		c.cursz += len(p) - len(c.pages[c.next])
		c.peak = max(c.peak, c.cursz)
		c.pages[c.next], c.keys[c.next] = p, h
		c.next = (c.next + 1) % 4
		return p, nil
	}
}
func TestLR15DecodeReuse(t *testing.T) {
	families := []string{"dev"}
	if os.Getenv("LR15_PHASE") == "holdout" {
		families = []string{"go", "kube", "python"}
	}
	for _, fam := range families {
		t.Run(fam, func(t *testing.T) {
			rows := lr15Corpus(t, fam)
			a, e := lr15Build(lr15Desc(rows))
			if e != nil {
				t.Fatal(e)
			}
			gz := lr15WrapPages(a.pages, gzip.BestCompression)
			for _, local := range []bool{false, true} {
				q := rows
				if local {
					q = rows[:max(16, len(rows)/32)]
				}
				keys := lr15Points(q, 257)
				for rep := 0; rep < 5; rep++ {
					arms := []string{"raw", "gzip", "reset", "raw-cache", "reset-cache"}
					if rep%2 != 0 {
						arms = []string{"reset-cache", "raw-cache", "reset", "gzip", "raw"}
					}
					for _, tag := range arms {
						meters := &lr15Tally{}
						reader := lr15PageReader(a.pages, false, meters)
						inflater := &lr15Inflater{}
						cache := &lr15Cache{}
						switch tag {
						case "gzip":
							reader = lr15PageReader(gz, true, meters)
						case "reset", "reset-cache":
							pages := lr15PageReader(gz, false, meters)
							reader = func(d lr15Digest) ([]byte, error) {
								b, e := pages(d)
								if e != nil {
									return nil, e
								}
								return inflater.open(b)
							}
						}
						if tag == "raw-cache" || tag == "reset-cache" {
							reader = cache.reader(reader)
						}
						at := time.Now()
						for _, k := range keys {
							got, ok, e := lr15Point(a.root, []byte(k), reader)
							if e != nil || ok && got.Key != k {
								t.Fatal("reuse compare", tag, e)
							}
						}
						ns := time.Since(at).Nanoseconds()
						looked, peak, hits := *meters, cache.peak, cache.hits
						for _, k := range keys {
							got, ok, e := lr15Point(a.root, []byte(k), reader)
							want, yes, _ := lr15BSearch(rows, k)
							if e != nil || ok != yes || got != want {
								t.Fatal("reused native point differs", e)
							}
						}
						t.Logf("REUSE,%s,%t,%s,%d,%d,%d,%d,%d,%d", fam, local, tag, rep, ns, looked.bytes, looked.reads, peak, hits)
					}
				}
			}
		})
	}
}
