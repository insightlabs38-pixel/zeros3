package main

import (
	"bytes"
	"compress/zlib"
	"slices"
	"testing"
)

// DF108: the Git zlib inflater and copy buffer are kept with the pooled reader and reset per entry. A reader
// whose previous stream failed (corrupt, truncated, wrong size or Adler-32) must decode the next stream exactly
// as a fresh one, and pack parsing must give the same entries (extents, CRCs, object ids) whatever ran before.
func TestDF108GitInflaterReuse(t *testing.T) {
	zl := func(p []byte, level int) []byte {
		var b bytes.Buffer
		w, _ := zlib.NewWriterLevel(&b, level)
		w.Write(p)
		w.Close()
		return b.Bytes()
	}
	big := bytes.Repeat([]byte("structural container component "), 4096)
	good := [][]byte{zl(big, 9), zl([]byte("x"), 1), zl(nil, 6), zl(big[:70000], 0)}
	plain := [][]byte{big, []byte("x"), nil, big[:70000]}
	bad := []struct {
		name string
		z    []byte
		want int64
	}{
		{"flipped body", func() []byte { b := slices.Clone(good[0]); b[len(b)/2] ^= 0x55; return b }(), int64(len(big))},
		{"truncated", good[0][:len(good[0])/3], int64(len(big))},
		{"short size", good[0], int64(len(big)) - 1},
		{"long size", good[1], 2},
		{"adler", func() []byte { b := slices.Clone(good[3]); b[len(b)-1] ^= 1; return b }(), 70000},
	}
	z := repGTgetZReader()
	defer repGTputZReader(z)
	for round := range 3 {
		for _, b := range bad {
			z.reset(bytes.NewReader(b.z), 0, int64(len(b.z)), 0)
			if _, err := repGTinflateZlibFrom(z, b.want, &bytes.Buffer{}); err == nil {
				t.Fatalf("round %d %s: accepted", round, b.name)
			}
			for i, g := range good {
				var out bytes.Buffer
				z.reset(bytes.NewReader(g), 0, int64(len(g)), 0)
				n, err := repGTinflateZlibFrom(z, int64(len(plain[i])), &out)
				if err != nil || n != int64(len(g)) || !bytes.Equal(out.Bytes(), plain[i]) {
					t.Fatalf("round %d after %s: stream %d: n=%d err=%v", round, b.name, i, n, err)
				}
			}
		}
	}

	// Whole packs: the entries are identical before and after failed parses of damaged copies.
	type ent struct {
		zoff, zend, end int64
		crc             uint32
		id              string
	}
	parse := func(data []byte, algo repGTAlgo) ([]ent, error) {
		p, err := repGTParsePackAt(bytes.NewReader(data), int64(len(data)), algo, repGTLimits{})
		if err != nil {
			return nil, err
		}
		if _, err := p.Resolve(); err != nil {
			return nil, err
		}
		var out []ent
		for _, e := range p.Entries {
			out = append(out, ent{e.ZOff, e.ZEnd, e.End, e.CRC, string(e.ID)})
		}
		return out, nil
	}
	for _, f := range repGitFixtures(t) {
		algo := repGTSHA1
		if bytes.HasPrefix([]byte(f.Name), []byte("sha256")) {
			algo = repGTSHA256
		}
		want, err := parse(f.Input, algo)
		if err != nil {
			t.Fatalf("%s: %v", f.Name, err)
		}
		for cut := 13; cut < len(f.Input)-20; cut += max(1, len(f.Input)/17) {
			d := slices.Clone(f.Input)
			d[cut] ^= 0xa5
			parse(d, algo) // may fail anywhere, or not at all
			parse(f.Input[:cut], algo)
			got, err := parse(f.Input, algo)
			if err != nil || !slices.Equal(got, want) {
				t.Fatalf("%s: entries differ after a damaged parse at %d: %v", f.Name, cut, err)
			}
		}
	}
}
