package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func repeat92(b []byte) bool {
	if len(b) < 8192 {
		return false
	}
	// Bounded exact tokens in a lossy direct-mapped table: clashes replace
	// evidence rather than count as repeated words.
	var table [512]uint64
	positions, hits := 0, 0
	for i := 0; i+8 <= len(b); i += 17 {
		k := binary.LittleEndian.Uint64(b[i:])
		j := ((k ^ (k >> 29)) * 0x9e3779b97f4a7c15) >> 55
		if k != 0 && table[j] == k {
			hits++
		}
		table[j] = k
		positions++
	}
	return hits >= 8 && hits*32 >= positions
}
func half92(b []byte) bool {
	if len(b) < 8192 {
		return false
	}
	n := len(b) / 2
	return lzrcWorthTrying(b[:n]) || lzrcWorthTrying(b[n:])
}

type piece92 struct {
	split, family, name string
	off                 int
	data                []byte
}

func fixtures92(t *testing.T) []piece92 {
	root := os.Getenv("LR92_CORPUS")
	if root == "" {
		t.Skip("set LR92_CORPUS to the frozen corpus directory")
	}
	f, e := os.Open(filepath.Join(root, "../raw/corpus.tsv"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var out []piece92
	reader := bufio.NewScanner(f)
	for reader.Scan() {
		rec := strings.Split(reader.Text(), "\t")
		if len(rec) != 5 || rec[0] == "split" {
			continue
		}
		data, e := os.ReadFile(filepath.Join(root, rec[2]+".bin"))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(data)) != rec[4] {
			t.Fatal("unfrozen input", rec[2])
		}
		const width = 128 << 10
		n := (len(data) + width - 1) / width
		count := min(n, 8)
		for i := range count {
			off := i * n / count * width
			part := data[off:min(off+width, len(data))]
			if len(part) >= 8192 {
				out = append(out, piece92{rec[0], rec[1], rec[2], off, part})
			}
		}
	}
	if e = reader.Err(); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"periodic", "tail", "noise"} {
		p := make([]byte, 128<<10)
		for i := range p {
			p[i] = byte(i)
		}
		if name != "periodic" {
			rand.New(rand.NewSource(321773)).Shuffle(len(p), func(a, b int) { p[a], p[b] = p[b], p[a] })
		}
		if name == "tail" {
			copy(p[len(p)/2:], b5Text(92831, len(p)/2))
		}
		out = append(out, piece92{"control", "synthetic", name, 0, p})
	}
	if len(out) < 20 {
		t.Fatal("too few pieces")
	}
	return out
}

type meter92 struct {
	name                      string
	ifSkip                    func([]byte) bool
	c                         *packCompressor
	calls, attempted, rescued int
}

func newEnc92() *packCompressor {
	c := newBlockCompressor(true, nativeBlockLog)
	c.native = true
	return c
}
func (m *meter92) gate(b []byte) bool {
	m.calls++
	if lzrcWorthTrying(b) {
		m.attempted++
		return true
	}
	if m.ifSkip != nil && m.ifSkip(b) {
		m.attempted++
		m.rescued++
		return true
	}
	return false
}
func modes92() []meter92 {
	return []meter92{
		{name: "stock", c: newEnc92()}, {name: "match", ifSkip: repeat92, c: newEnc92()},
		{name: "half", ifSkip: half92, c: newEnc92()}, {name: "oracle", ifSkip: func([]byte) bool { return true }, c: newEnc92()},
	}
}
func TestLR92EncodedEvidence(t *testing.T) {
	rows := fixtures92(t)
	modes := modes92()
	base := newEnc92()
	for j, r := range rows {
		want := sha256.Sum256(r.data)
		for k := range modes {
			m := &modes[(j+k)%len(modes)]
			m.calls, m.attempted, m.rescued = 0, 0, 0
			t0 := time.Now()
			stored, codec := m.c.encodeGate92(r.data, m.gate)
			ns := time.Since(t0).Nanoseconds()
			if m.name == "stock" {
				check, id := base.encode(r.data)
				if id != codec || !bytes.Equal(check, stored) {
					t.Fatal("cloned gate changed stock codec", r.name, r.off)
				}
			}
			t1 := time.Now()
			out, e := decodePackPayloadD(codec, stored, uint32(len(r.data)), want, nil, nil, true)
			decode := time.Since(t1).Nanoseconds()
			if e != nil || !bytes.Equal(out, r.data) {
				t.Fatal("encoded bytes do not round-trip", r.name, r.off, m.name, e)
			}
			fmt.Printf("GATE92\t%s\t%s\t%s\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", r.split, r.family, r.name, r.off, m.name, len(r.data), len(stored), codec, ns, decode, m.calls, m.attempted, m.rescued)
		}
	}
}

var sinkGate92 bool

func BenchmarkLR92Decision(b *testing.B) {
	modes := modes92()
	var samples [][]byte
	root := os.Getenv("LR92_CORPUS")
	for _, name := range []string{"git-elf", "openssl-elf", "benchRGB.png-original", "held-sqlite", "HDFS-gzip"} {
		bytes, e := os.ReadFile(filepath.Join(root, name+".bin"))
		if e != nil {
			b.Fatal(e)
		}
		for i := 0; i+16384 <= len(bytes) && i < 262144; i += 16384 {
			samples = append(samples, bytes[i:min(len(bytes), i+65536)])
		}
	}
	for _, m := range modes {
		b.Run(m.name, func(b *testing.B) {
			b.ReportAllocs()
			var j int
			for b.Loop() {
				sinkGate92 = m.gate(samples[j%len(samples)])
				j++
			}
		})
	}
}
