package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type lr61Tape struct {
	file                             string
	k, auto                          int
	sp                               repDXSpace
	p                                *repIXPrefixIndex
	tape                             []byte
	count, immed, revis64, revis1024 int
	digest                           [32]byte
}

func lr61Params(t testing.TB) [][2]int {
	t.Helper()
	settings := os.Getenv("LR61_PARAMS")
	if settings == "" {
		return [][2]int{{0, 12}}
	}
	var out [][2]int
	for _, setting := range strings.Split(settings, ",") {
		if len(setting) < 2 {
			t.Fatal(setting)
		}
		v, err := strconv.Atoi(setting[1:])
		if err != nil {
			t.Fatal(err)
		}
		switch setting[0] {
		case 'k':
			out = append(out, [2]int{v, 0})
		case 'a':
			out = append(out, [2]int{0, v})
		default:
			t.Fatal(setting)
		}
	}
	return out
}

func lr61Native(t testing.TB, path string, k, auto int) []lr61Tape {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m, components, err := ma100Managed(filepath.Base(path), raw, t.TempDir(), k, auto)
	if err != nil {
		t.Fatal(err)
	}
	var lanes []lr61Tape
	lr61Observe = func(sp repDXSpace, p *repIXPrefixIndex, b []byte) {
		if len(p.ids) == 0 {
			return
		}
		lanes = append(lanes, lr61Tape{file: filepath.Base(path), k: k, auto: auto, sp: sp, p: p, tape: b})
	}
	defer func() { lr61Observe = nil }()
	replay, err := repDXDecode(m, components)
	if err != nil || !bytes.Equal(raw, replay) {
		t.Fatalf("native source %s: %v", path, err)
	}
	return lanes
}

func lr61MeasureCorpus(t testing.TB, c lr61Tape) lr61Tape {
	t.Helper()
	b := c.tape
	last := make([]int, len(c.p.ids))
	h := sha256.New()
	for len(b) > 0 {
		id, r, e := c.p.Get(b)
		if e != nil || len(r) >= len(b) {
			t.Fatalf("native token %v", e)
		}
		if d := c.count + 1 - last[id]; last[id] > 0 {
			if d == 1 {
				c.immed++
			}
			if d <= 64 {
				c.revis64++
			}
			if d <= 1024 {
				c.revis1024++
			}
		}
		c.count++
		last[id] = c.count
		b = r
		_, _ = h.Write([]byte{byte(id), byte(id >> 8), byte(id >> 16), byte(id >> 24)})
	}
	copy(c.digest[:], h.Sum(nil))
	return c
}

func TestLR61NativeTape(t *testing.T) {
	for _, f := range ma100Files(t) {
		if !strings.HasSuffix(f, ".dex") {
			continue
		}
		for _, mode := range lr61Params(t) {
			for _, tape := range lr61Native(t, f, mode[0], mode[1]) {
				c := lr61MeasureCorpus(t, tape)
				t.Logf("tape61\t%s\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x", c.file, c.k, c.auto, c.sp, c.p.k0, len(c.p.ids), c.p.collisions, len(c.tape), c.count, c.immed, c.revis64, c.revis1024, c.digest)
			}
		}
	}
}

func (c lr61Tape) String() string {
	return fmt.Sprintf("%s/k%d-a%d/%s-k%d", c.file, c.k, c.auto, c.sp, c.p.k0)
}
