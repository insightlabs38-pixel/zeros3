//go:build linux

package main

import (
	"fmt"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

func ma12History(n int, reverse bool) []*historyVersionEntry {
	out := make([]*historyVersionEntry, n)
	for i := range out {
		seq := i + 1
		if reverse {
			seq = n - i
		}
		out[i] = &historyVersionEntry{seq: uint64(seq), archivedAt: time.Unix(int64(seq%17), 0).UTC()}
	}
	return out
}
func ma12PruneRef(a []*historyVersionEntry, last *int, cut *time.Time) []*historyVersionEntry {
	s := append([]*historyVersionEntry(nil), a...)
	sort.Slice(s, func(i, j int) bool { return s[i].seq < s[j].seq })
	n := len(s)
	if last != nil {
		n = max(0, n-*last)
	}
	var out []*historyVersionEntry
	for _, e := range s[:n] {
		if cut == nil || e.archivedAt.Before(*cut) {
			out = append(out, e)
		}
	}
	return out
}
func TestMA12HistoryOrdering(t *testing.T) {
	c := time.Unix(10, 0).UTC()
	for _, n := range []int{0, 1, 64, 10013} {
		for _, reverse := range []bool{false, true} {
			h := ma12History(n, reverse)
			for _, k := range []int{0, 10, n, n + 1} {
				for _, cut := range []*time.Time{nil, &c} {
					want, got := ma12PruneRef(h, &k, cut), selectPruneVersions(h, &k, cut)
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("n %d reversed %v keep %d", n, reverse, k)
					}
					if len(got) > 0 {
						got[0] = nil
						for _, e := range h {
							if e == nil {
								t.Fatal("returned history shares mutable array")
							}
						}
					}
				}
			}
		}
	}
}
func BenchmarkMA12Prune(b *testing.B) {
	for _, n := range []int{24, 8192} {
		for _, reverse := range []bool{false, true} {
			h := ma12History(n, reverse)
			k := n / 3
			c := time.Unix(10, 0).UTC()
			for _, withCut := range []bool{false, true} {
				b.Run(fmt.Sprintf("%d/reverse-%t/cut-%t", n, reverse, withCut), func(b *testing.B) {
					var cut *time.Time
					if withCut {
						cut = &c
					}
					b.ReportAllocs()
					b.ResetTimer()
					for range b.N {
						if n > 2 && len(selectPruneVersions(h, &k, cut)) == 0 {
							b.Fatal("empty")
						}
					}
				})
			}
		}
	}
}

func ma12ListStore(t testing.TB) *Store {
	t.Helper()
	s := &Store{buckets: map[string]*bucketEntry{"b": {name: "b"}}}
	s.ns.init()
	s.ns.startBulk()
	s.ns.auto = false
	for grp := 0; grp < 48; grp++ {
		for i := 0; i < 24; i++ {
			k := fmt.Sprintf("src/long-group-%02d/%02d.json", grp, i)
			s.objSet("b", k, &objectEntry{size: 1, seq: uint64(grp*24 + i + 1)}, false)
		}
	}
	for i := 0; i < 48; i++ {
		s.objSet("b", fmt.Sprintf("src/root-%02d.json", i), &objectEntry{size: 1, seq: uint64(1000 + i)}, false)
	}
	s.ns.endBulk()
	return s
}
func TestMA12ListOwnership(t *testing.T) {
	s := ma12ListStore(t)
	last := ""
	want := make([]string, 0, 96)
	for i := 0; i < 48; i++ {
		want = append(want, fmt.Sprintf("src/long-group-%02d/", i))
	}
	for i := 0; i < 48; i++ {
		want = append(want, fmt.Sprintf("src/root-%02d.json", i))
	}
	var got []string
	for i := 0; i < 20; i++ {
		p, e := s.ListObjectsV2("b", "src/", "/", last, 9)
		if e != nil {
			t.Fatal(e)
		}
		got = append(got, p.commonPrefixes...)
		for _, o := range p.contents {
			got = append(got, o.key)
		}
		if !p.truncated {
			break
		}
		if p.lastConsumedKey <= last {
			t.Fatal("nonadvancing cursor")
		}
		last = p.lastConsumedKey
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pagination %d/%d: %v", len(got), len(want), got)
	}
}
func BenchmarkMA12List(b *testing.B) {
	s := ma12ListStore(b)
	for _, delimiter := range []string{"", "/"} {
		for _, k := range []int{32, 256} {
			b.Run(fmt.Sprintf("fold-%t/limit-%d", delimiter != "", k), func(b *testing.B) {
				p, e := s.ListObjectsV2("b", "src/", delimiter, "", k)
				if e != nil || len(p.contents)+len(p.commonPrefixes) == 0 {
					b.Fatal(e)
				}
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					p, e := s.ListObjectsV2("b", "src/", delimiter, "", k)
					if e != nil || len(p.contents)+len(p.commonPrefixes) == 0 {
						b.Fatal(e)
					}
				}
			})
		}
	}
}

func ma12EncodeRef(raw []byte) string {
	var b strings.Builder
	for _, c := range raw {
		if isUnreservedByte(c) {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}
func ma12QueryRef(query, exclude string) (string, error) {
	var p []queryPair
	for _, v := range strings.Split(query, "&") {
		if v == "" {
			continue
		}
		k, val, _ := strings.Cut(v, "=")
		decK, e := url.PathUnescape(k)
		if e != nil {
			return "", e
		}
		if exclude != "" && exclude == decK {
			continue
		}
		decV, e := url.PathUnescape(val)
		if e != nil {
			return "", e
		}
		p = append(p, queryPair{ma12EncodeRef([]byte(decK)), ma12EncodeRef([]byte(decV))})
	}
	sort.Slice(p, func(i, j int) bool {
		if p[i].k != p[j].k {
			return p[i].k < p[j].k
		}
		return p[i].v < p[j].v
	})
	var parts []string
	for _, r := range p {
		parts = append(parts, r.k+"="+r.v)
	}
	return strings.Join(parts, "&"), nil
}
func ma12WhiteRef(s string) string {
	var b strings.Builder
	space := false
	for _, r := range s {
		if r == ' ' || r == '\t' {
			if !space {
				b.WriteByte(' ')
			}
			space = true
		} else {
			space = false
			b.WriteRune(r)
		}
	}
	return b.String()
}
func TestMA12SerializationParity(t *testing.T) {
	raw := make([]byte, 256)
	for i := range raw {
		raw[i] = byte(i)
	}
	for q := 0; q < len(raw); q++ {
		x := raw[:q+1]
		if got, want := sigv4EncodeBytes(x), ma12EncodeRef(x); got != want {
			t.Fatalf("encoded prefix length %d differs", q+1)
		}
	}
	for _, q := range []string{"", "a=1&b=2", "a=1&&a&b=%2F&a=%20", "tag=%E6%97%A5&label=build+release", "empty=&ignore=value&ignore=more", "skip=1"} {
		for _, exclude := range []string{"", "ignore", "skip"} {
			got, e := sigv4CanonicalQueryExcluding(q, exclude)
			want, _ := ma12QueryRef(q, exclude)
			if e != nil || got != want {
				t.Fatalf("%q serialization: %q %q %v", q, want, got, e)
			}
		}
	}
	for _, s := range []string{"", "host.name", "text/plain", "repository metadata label", "no\tmore\t\tnow", "multiple  spaces", "école 日本語", "  padded "} {
		if got, want := collapseWhitespace(s), ma12WhiteRef(s); got != want {
			t.Fatalf("whitespace %q: %q %q", s, want, got)
		}
	}
}

var ma12Sink string

func BenchmarkMA12Encode(b *testing.B) {
	for _, c := range []struct{ name, in string }{{"plain", "objects/data.v1/immutable_a"}, {"reserved", "répertoire de test/日本語/hello + metadata.json"}, {"long", strings.Repeat("résumé + metadata/", 32)}} {
		b.Run(c.name, func(b *testing.B) {
			d := []byte(c.in)
			b.ReportAllocs()
			for range b.N {
				ma12Sink = sigv4EncodeBytes(d)
			}
		})
	}
}
func BenchmarkMA12Query(b *testing.B) {
	for _, c := range []struct{ name, in string }{{"small", "max-keys=100&prefix=data%2F"}, {"repeat", strings.Repeat("meta=release%20notes&ref=paired%2Fphase-two&", 16) + "list-type=2"}, {"empty", ""}} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				got, e := sigv4CanonicalQuery(c.in)
				if e != nil {
					b.Fatal(e)
				}
				ma12Sink = got
			}
		})
	}
}
func BenchmarkMA12White(b *testing.B) {
	for _, c := range []struct{ name, in string }{{"mime", "application/octet-stream"}, {"spaces", "caller  meta\t\t label"}, {"utf8", "été 日本語"}} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				ma12Sink = collapseWhitespace(c.in)
			}
		})
	}
}
