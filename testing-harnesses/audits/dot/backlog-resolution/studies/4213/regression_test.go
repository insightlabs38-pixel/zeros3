package main

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestBacklogExactKeyCodecAdmission4213(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type item struct {
		File, ContentSHA string
		Offset, Size     int64
		Keys, Postings   int
	}
	var mf []item
	b, e := os.ReadFile("/tmp/zs-resume/studies/4204/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(b, &mf))
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS4204_FIXTURES"), "pages.bin"))
	must(e)
	var other struct {
		Go                               string
		Rows                             []item
		IdentifierOccurrences, PathCount int
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4213/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(b, &other))
	if other.Go != "go1.27.0" || other.IdentifierOccurrences != 930974 || other.PathCount != 12017 {
		t.Fatal("producer identity")
	}
	ext, e := os.ReadFile(os.Getenv("ZS4213_HOLDOUT"))
	must(e)
	l := ExactKeyPageLimits{Keys: 32768, Postings: 1 << 20, KeyBytes: 1 << 20, PayloadBytes: 4 << 20, WireBytes: 4 << 20, TotalKeyBytes: 16 << 20}
	type stats struct {
		pages, keys, frontRaw, templateRaw, front, template, best, worst int
		rawNS                                                            [2]int64
		compressedNS                                                     [2]int64
		pol                                                              [3]struct {
			bytes, calls, skips, regret, worst int
			ns                                 int64
		}
	}
	groups := map[string]*stats{}
	var order []string
	policy := [3][2]int{{60, 130}, {80, 110}, {95, 100}}
	for _, dataset := range []struct {
		m []item
		b []byte
	}{{mf, raw}, {other.Rows, ext}} {
		for _, m := range dataset.m {
			name := m.File
			if dataset.m[0].File != other.Rows[0].File {
				name = "actual-fastq-all"
			}
			s := groups[name]
			if s == nil {
				s = &stats{}
				groups[name] = s
				order = append(order, name)
			}
			p := dataset.b[m.Offset : m.Offset+m.Size]
			h := sha256.Sum256(p)
			if fmt.Sprintf("%x", h) != m.ContentSHA {
				t.Fatal("fixture")
			}
			c := exactKeyCursor{p: p}
			var a []ExactKeyPageEntry
			for i := 0; i < m.Keys; i++ {
				n, e := c.count(l.KeyBytes)
				must(e)
				k, e := c.take(n)
				must(e)
				n, e = c.count(l.Postings)
				must(e)
				o := make([]uint64, n)
				for j := range o {
					o[j], e = c.u()
					must(e)
				}
				a = append(a, ExactKeyPageEntry{bytes.Clone(k), o})
			}
			if c.at != len(p) {
				t.Fatal("input extent")
			}
			sem, n, e := exactKeyDigest(ctx, a, l)
			must(e)
			if sem != h || n != m.Postings {
				t.Fatal("canonical")
			}
			var payload [2][]byte
			var rawNS, compNS [2]int64
			var chosen [2][]byte
			for j := 0; j < 2; j++ {
				i := (j + s.pages) % 2
				stamp := time.Now()
				if i == 0 {
					payload[i], e = exactKeyFront(ctx, a, l)
				} else {
					payload[i], e = exactKeyTemplate(ctx, a, l)
				}
				must(e)
				rawNS[i] = time.Since(stamp).Nanoseconds()
				stamp = time.Now()
				var z bytes.Buffer
				w, e := flate.NewWriter(&z, 3)
				must(e)
				_, e = w.Write(payload[i])
				must(e)
				must(w.Close())
				compNS[i] = time.Since(stamp).Nanoseconds()
				tag := byte(2 * i)
				body := payload[i]
				if z.Len() < len(body) {
					tag++
					body = z.Bytes()
				}
				b := append([]byte("NIP1"), tag)
				b = binary.AppendUvarint(b, uint64(m.Keys))
				b = binary.AppendUvarint(b, uint64(m.Postings))
				b = binary.AppendUvarint(b, uint64(len(payload[i])))
				b = append(b, h[:]...)
				b = append(b, body...)
				chosen[i] = b
				got, e := DecodeExactKeyPage(ctx, b, h, l)
				must(e)
				if len(a) != len(got) {
					t.Fatal("exact count")
				}
				for j := range a {
					if !bytes.Equal(a[j].Key, got[j].Key) || !reflect.DeepEqual(a[j].Ordinals, got[j].Ordinals) {
						t.Fatalf("exact candidate %s mode %d key %d", m.File, i, j)
					}
				}
			}
			best := min(len(chosen[0]), len(chosen[1]))
			if s.pages%17 == 0 {
				b, h2, e := EncodeExactKeyPage(ctx, a, l)
				must(e)
				if h2 != h || len(b) != best {
					t.Fatal("native exhaustive price")
				}
			}
			s.pages++
			s.keys += m.Keys
			s.frontRaw += len(payload[0])
			s.templateRaw += len(payload[1])
			s.front += len(chosen[0])
			s.template += len(chosen[1])
			s.best += best
			for i := range rawNS {
				s.rawNS[i] += rawNS[i]
				s.compressedNS[i] += compNS[i]
			}
			for i, band := range policy {
				q := &s.pol[i]
				v := best
				calls := 2
				cost := compNS[0] + compNS[1]
				if 100*len(payload[1]) <= band[0]*len(payload[0]) {
					v = len(chosen[1])
					calls = 1
					cost = compNS[1]
				} else if 100*len(payload[1]) >= band[1]*len(payload[0]) {
					v = len(chosen[0])
					calls = 1
					cost = compNS[0]
				}
				q.bytes += v
				q.calls += calls
				q.skips += 2 - calls
				q.ns += cost
				q.regret += v - best
				q.worst = max(q.worst, v-best)
			}
		}
	}
	for _, name := range order {
		s := groups[name]
		t.Logf("actual %s pages=%d keys=%d raw=%d/%d wire=%d/%d best=%d rawNS=%v compressionNS=%v policy=%+v", name, s.pages, s.keys, s.frontRaw, s.templateRaw, s.front, s.template, s.best, s.rawNS, s.compressedNS, s.pol)
	}
}
