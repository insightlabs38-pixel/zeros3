package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type lr37Case struct {
	name, profile, split string
	groups               int
	seed                 uint64
}

var lr37Cases = []lr37Case{
	{"df24", "archive", "train", 0, 37},
	{"text", "mixed", "train", 20, 3701},
	{"json", "mixed", "train", 20, 3702},
	{"binary", "mixed", "holdout", 24, 3711},
	{"entropy", "archive", "holdout", 24, 3712},
	{"ladder", "mixed", "holdout", 24, 3713},
	{"text-wide", "mixed", "train", 96, 3721},
	{"json-wide", "mixed", "train", 96, 3722},
	{"binary-wide", "mixed", "holdout", 112, 3731},
	{"entropy-wide", "archive", "holdout", 120, 3732},
	{"ladder-wide", "mixed", "holdout", 128, 3733},
}

func lr37Version(c lr37Case, f, v int, prior []byte) []byte {
	kind := strings.TrimSuffix(c.name, "-wide")
	seed := c.seed + uint64(f*131+v)
	n := (40 + (f%9)*7) << 10
	if v == 0 {
		if kind == "ladder" {
			n = (12 + (f%8)*(f%8)*3) << 10
		}
		if kind == "text" || kind == "ladder" {
			return b5Text(seed, n)
		}
	}
	if kind == "text" || kind == "ladder" {
		out := b5Mutate(prior, seed, 4+f%9)
		if kind == "ladder" && v%3 == 0 {
			out = append(out, b5Text(seed+9, 2048+f*113)...)
		}
		return out
	}
	if kind == "json" {
		var out bytes.Buffer
		key := fmt.Sprintf("metric-%02d", f)
		for i := 0; i < n/43; i++ {
			val := (i*123 + f*7) % 199999
			if (i+f*13)%(62+v*3) < 5 && v != 0 {
				val += v * 13
			}
			fmt.Fprintf(&out, "{\"id\":%d,\"group\":%q,\"value\":%d}\n", i, key, val)
		}
		return out.Bytes()
	}
	rng := rand.New(rand.NewPCG(seed, seed^16337))
	if v == 0 {
		out := make([]byte, n)
		if kind == "entropy" {
			for j := range out {
				out[j] = byte(rng.Uint32())
			}
		} else {
			for j := 0; j+16 <= len(out); j += 16 {
				binary.LittleEndian.PutUint64(out[j:], uint64(f)<<40|uint64(j/16))
				binary.LittleEndian.PutUint64(out[j+8:], uint64((j/16)%223)*911)
			}
		}
		return out
	}
	out := bytes.Clone(prior)
	for i := 0; i < 12+f%19; i++ {
		pos := rng.IntN(len(out) - 16)
		if kind == "binary" {
			pos &^= 7
		}
		binary.LittleEndian.PutUint64(out[pos:], rng.Uint64())
	}
	return out
}
func lr37Make(t *testing.T, c lr37Case) *authLab {
	t.Helper()
	if c.name == "df24" {
		return df24Lab(t)
	}
	l := newAuthLab(t)
	for f := 0; f < c.groups; f++ {
		var prior []byte
		for v := 0; v < 5; v++ {
			b := lr37Version(c, f, v, prior)
			l.put(fmt.Sprintf("%s-%03d", c.name, f), b)
			prior = b
		}
	}
	l.reclaim()
	return l
}
func lr37Policy(c lr37Case) OptimizePolicy {
	p := df24Policy(OptimizePolicy{Profile: c.profile, MaxEvals: 26000, Discovery: "sketch"})
	p.MaxBases, p.MaxDepth = 2, 2
	return p
}
func lr37R(t *testing.T, l *authLab, c lr37Case) (string, []byte, []byte, int) {
	t.Helper()
	dir := filepath.Join(l.dir, rgPlanCacheDir)
	es, err := os.ReadDir(dir)
	mustOK(t, err)
	pc := &rgPlanCache{dir: dir, used: map[string]bool{}}
	var name string
	var frame, raw []byte
	for _, e := range es {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		mustOK(t, err)
		if len(b) < 45 || b[4] != 'R' || string(b[:4]) != rgPlanCacheMagic {
			continue
		}
		k := [32]byte(b[5:37])
		if name != "" || e.Name() != hex.EncodeToString(k[:]) {
			t.Fatalf("extra/incorrect R entry in %s", c.name)
		}
		if _, ok := rgPlanCacheOpen(b, 'R', k); !ok {
			t.Fatal("native frame integrity did not validate")
		}
		name = e.Name()
		frame = b
		raw = pc.get('R', k)
		if raw == nil {
			t.Fatal("native R payload not readable")
		}
	}
	if name == "" || len(raw) == 0 {
		t.Fatalf("missing native R rows for %s", c.name)
	}
	r := rgPR{b: raw}
	n := r.n(18)
	if n == 0 || n > rgReadTabMax {
		t.Fatalf("unexpected R count %d", n)
	}
	for range n {
		if len(r.b) < 16 {
			t.Fatal("short key")
		}
		r.b = r.b[16:]
		r.u()
		r.u()
		r.bool()
	}
	if !r.done() {
		t.Fatal("native R payload did not parse exactly")
	}
	return name, frame, raw, n
}
func TestLR37Capture(t *testing.T) {
	dest := os.Getenv("LR37_CAPTURE")
	if dest == "" {
		t.Skip("explicit capture output folder required")
	}
	for _, c := range lr37Cases {
		t.Run(c.name, func(t *testing.T) {
			l := lr37Make(t, c)
			p := lr37Policy(c)
			plan, err := l.s.AuthorityOptimize(t.Context(), p)
			mustOK(t, err)
			name, frame, raw, n := lr37R(t, l, c)
			l.close()
			l.open()
			again, err := l.s.AuthorityOptimize(t.Context(), p)
			mustOK(t, err)
			norm := func(x OptimizeReport) []byte {
				b, err := json.Marshal([]any{x.Planned, x.Changes})
				mustOK(t, err)
				return b
			}
			if !bytes.Equal(norm(plan), norm(again)) || again.Reuse == nil {
				t.Fatal("native close/reopen plan changed")
			}
			d := filepath.Join(dest, c.split)
			mustOK(t, os.MkdirAll(d, 0700))
			mustOK(t, os.WriteFile(filepath.Join(d, c.name+".raw"), raw, 0600))
			mustOK(t, os.WriteFile(filepath.Join(d, c.name+".rgpc"), frame, 0600))
			t.Logf("LR37CAP split=%s family=%s profile=%s key=%s records=%d frame=%d raw=%d sha=%x packed=%x changes=%d warmhits=%d plan=%x", c.split, c.name, c.profile, name, n, len(frame), len(raw), sha256.Sum256(raw), sha256.Sum256(frame), len(plan.Changes), again.Reuse.ReadHits, sha256.Sum256(norm(plan)))
		})
	}
}
