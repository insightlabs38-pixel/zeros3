package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func lr57Put(t *testing.T, typ, name string, p []byte) {
	t.Helper()
	d, c, e := repSNParse(p, repSNLimits{})
	if e != nil {
		t.Fatal(typ, name, e)
	}
	wire := repSNMarshal(c)
	var check bytes.Buffer
	if e = repSNReplay(&check, d, c); e != nil || !bytes.Equal(check.Bytes(), p) {
		t.Fatal("native check", typ, name, e)
	}
	dir := filepath.Join(os.Getenv("LR57_CORPUS"), typ, name)
	if e = os.MkdirAll(dir, 0755); e != nil {
		t.Fatal(e)
	}
	for k, b := range map[string][]byte{"recipe.bin": wire, "block.snappy": p, "body.bin": d} {
		if e = os.WriteFile(filepath.Join(dir, k), b, 0644); e != nil {
			t.Fatal(e)
		}
	}
	cc := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
	_, r, e := cc.Analyze(p, int64(len(d)))
	if e != nil {
		t.Fatal(e)
	}
	n := [4]int{}
	overlap := 0
	var far uint32
	for _, v := range c {
		n[v.Kind]++
		if v.Kind != 0 && v.Off < v.Len {
			overlap++
		}
		far = max(far, v.Off)
	}
	fmt.Printf("input\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%x\t%x\t%x\n", typ, name, len(d), len(p), len(wire), r.ID, n[0], n[1], n[2], n[3], overlap, far, sha256.Sum256(d), sha256.Sum256(p), sha256.Sum256(wire))
}
func TestLR57Extract(t *testing.T) {
	rawPath := os.Getenv("LR57_S2")
	ff, e := filepath.Glob(filepath.Join(rawPath, "*.snappy"))
	if e != nil || len(ff) < 9 {
		t.Fatal(ff, e)
	}
	for _, k := range ff {
		v, e := os.ReadFile(k)
		if e != nil {
			t.Fatal(e)
		}
		typ := "s2"
		name := filepath.Base(k)
		if len(name) > 5 && name[:5] == "held-" {
			typ = "s2_holdout"
		}
		lr57Put(t, typ, name, v)
	}
	for _, k := range []string{"fare", "mixed", "pressure"} {
		lr57Put(t, "libsnappy", k, ma96Read(t, k+".snappy"))
	}
	for j, k := range ma96Native {
		for i, pg := range ma96Pages(t, k) {
			lr57Put(t, "arrow", fmt.Sprintf("%d-%03d", j, i), pg.packed)
		}
	}
	file, e := os.ReadFile(filepath.Join(os.Getenv("MA86_ASSETS"), "go-snappy-1.sst"))
	if e != nil {
		t.Fatal(e)
	}
	in := bytes.NewReader(file)
	tab, e := repSSOpen(in, int64(len(file)), repSSLimits{})
	if e != nil {
		t.Fatal(e)
	}
	for i, h := range tab.Blocks {
		b, e := repSSReadBlock(in, int64(len(file)), h, tab.Footer.Checksum, true, repSSLimits{})
		if e != nil {
			t.Fatal(e)
		}
		if b.Comp() == repSSCompSnappy {
			lr57Put(t, "sst", fmt.Sprintf("%03d", i), b.Payload)
		}
	}
	for _, n := range []int{1, 60, 128, 257, 1024, 65537} {
		for _, k := range []int{2, 3} {
			p := binary.AppendUvarint(nil, uint64(n+64))
			p = append(p, byte(63<<2))
			p = binary.LittleEndian.AppendUint32(p, uint32(n-1))
			p = append(p, ma96Pattern(n, 1)...)
			if k == 2 {
				p = binary.LittleEndian.AppendUint16(append(p, 254), 1)
			} else {
				p = binary.LittleEndian.AppendUint32(append(p, 255), uint32(n))
			}
			lr57Put(t, "control", fmt.Sprintf("wide-%d-%d", n, k), p)
		}
	}
}
