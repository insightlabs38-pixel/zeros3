package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"sort"
	"testing"
	"unsafe"
)

type ma1490Entry struct {
	off   uint64
	start int
}
type ma1490Index struct {
	source []byte
	rows   []ma1490Entry
	starts []int
}

func ma1490Parse(buffer []byte, keyed bool) (*ma1490Index, error) {
	// Variant mirrors the incumbent validation; layout and data are untouched.
	if len(buffer) < remoteReadIndexHeader || string(buffer[:4]) != remoteReadIndexMagic || buffer[4] != remoteReadIndexVersion {
		return nil, fmt.Errorf("bad header")
	}
	log := buffer[5]
	align := int64(binary.LittleEndian.Uint32(buffer[12:16]))
	if log < packBlockMinLog || log > packBlockMaxLog || buffer[6] != 0 || buffer[7] != 0 || align >= 1<<log {
		return nil, fmt.Errorf("bad grid")
	}
	n := uint64(binary.LittleEndian.Uint32(buffer[8:12]))
	if n == 0 || n > uint64(len(buffer)-remoteReadIndexHeader)/remoteReadIndexEntry {
		return nil, fmt.Errorf("bad count")
	}
	idx := &ma1490Index{source: buffer}
	if keyed {
		idx.rows = make([]ma1490Entry, n)
	} else {
		idx.starts = make([]int, n)
	}
	at := remoteReadIndexHeader + int(n)*remoteReadIndexEntry
	var prev uint64
	for i := range int(n) {
		e := idx.head(i)
		off, kind, width := binary.LittleEndian.Uint64(e), e[8], int(binary.LittleEndian.Uint32(e[12:16]))
		if kind > remoteReadRecord || e[9]|e[10]|e[11] != 0 || i > 0 && off <= prev || width > len(buffer)-at {
			return nil, fmt.Errorf("bad entry %d", i)
		}
		if keyed {
			idx.rows[i] = ma1490Entry{off, at}
		} else {
			idx.starts[i] = at
		}
		prev = off
		at += width
	}
	if at != len(buffer) {
		return nil, fmt.Errorf("bad tiling")
	}
	return idx, nil
}
func (ri *ma1490Index) head(i int) []byte {
	at := remoteReadIndexHeader + i*remoteReadIndexEntry
	return ri.source[at : at+remoteReadIndexEntry]
}
func (ri *ma1490Index) find(off uint64) (remoteReadEntry, bool) {
	i, n := 0, len(ri.rows)+len(ri.starts)
	if ri.rows != nil {
		i = sort.Search(n, func(i int) bool { return ri.rows[i].off >= off })
	} else {
		i = sort.Search(n, func(i int) bool { return binary.LittleEndian.Uint64(ri.head(i)) >= off })
	}
	if i == n {
		return remoteReadEntry{}, false
	}
	e := ri.head(i)
	if binary.LittleEndian.Uint64(e) != off {
		return remoteReadEntry{}, false
	}
	at := 0
	if ri.rows != nil {
		at = ri.rows[i].start
	} else {
		at = ri.starts[i]
	}
	end := at + int(binary.LittleEndian.Uint32(e[12:16]))
	return remoteReadEntry{off: off, kind: e[8], data: ri.source[at:end:end]}, true
}
func ma1490Wire(n int, kind string) []byte {
	// Synthetic layouts of valid native-style record metadata; data payloads are
	// deterministic stand-ins priced by bytes, not consumed as decoder input.
	head := []byte(remoteReadIndexMagic)
	head = append(head, remoteReadIndexVersion, remoteRawBlockLog, 0, 0)
	head = binary.LittleEndian.AppendUint32(head, uint32(n))
	head = binary.LittleEndian.AppendUint32(head, 0)
	var body []byte
	for i := range n {
		k, w := byte(remoteReadRaw), 64+(i%3)*32
		if kind == "mixed" && i%4 == 0 {
			k, w = remoteReadTable, packBlockHeader+(1+i%8)*packBlockEntry
		}
		if kind == "mixed" && i%257 == 0 {
			k, w = remoteReadRecord, 4<<10
		}
		head = binary.LittleEndian.AppendUint64(head, uint64(i)*100003+100)
		head = append(head, k, 0, 0, 0)
		head = binary.LittleEndian.AppendUint32(head, uint32(w))
		body = append(body, bytes.Repeat([]byte{byte(i), byte(i >> 8)}, w/2)...)
	}
	return append(head, body...)
}
func TestMA1490RemoteIndexProjection(t *testing.T) {
	for _, kind := range []string{"raw", "mixed"} {
		for _, n := range []int{512, 8192, 65536} {
			b := ma1490Wire(n, kind)
			old, e := parseRemoteReadIndex(b)
			mustOK(t, e)
			key, e := ma1490Parse(b, true)
			mustOK(t, e)
			pos, e := ma1490Parse(b, false)
			mustOK(t, e)
			for i := range n {
				off := uint64(i)*100003 + 100
				x, ok := old.find(off)
				if !ok {
					t.Fatal("baseline fixture miss", i)
				}
				for _, variant := range []*ma1490Index{key, pos} {
					w, found := variant.find(off)
					if !found || w.off != x.off || w.kind != x.kind || !bytes.Equal(w.data, x.data) {
						t.Fatal("entry projection differs", kind, i)
					}
					if _, found := variant.find(off + 1); found {
						t.Fatal("nonentry found at neighboring offset")
					}
				}
			}
			t.Logf("MA1490 exact kind=%s entries=%d current_charge=%d byte_buffer_capacity=%d stock_rows=%d keyed_rows=%d offset_rows=%d",
				kind, n, old.bytes, cap(b), uintptr(cap(old.entries))*unsafe.Sizeof(remoteReadEntry{}), uintptr(cap(key.rows))*unsafe.Sizeof(ma1490Entry{}), uintptr(cap(pos.starts))*unsafe.Sizeof(0))
		}
	}
}

var ma1490Sink int

func BenchmarkMA1490RemoteIndex(b *testing.B) {
	for _, kind := range []string{"raw", "mixed"} {
		for _, n := range []int{512, 8192, 65536} {
			wire := ma1490Wire(n, kind)
			stock, e := parseRemoteReadIndex(wire)
			if e != nil {
				b.Fatal(e)
			}
			key, e := ma1490Parse(wire, true)
			if e != nil {
				b.Fatal(e)
			}
			pos, e := ma1490Parse(wire, false)
			if e != nil {
				b.Fatal(e)
			}
			for _, c := range []struct {
				name string
				fn   func(uint64) (remoteReadEntry, bool)
			}{{"stock", stock.find}, {"keyed", key.find}, {"offset", pos.find}} {
				b.Run(fmt.Sprintf("%s/n%d/%s", kind, n, c.name), func(b *testing.B) {
					const queries = 16384
					rng := rand.New(rand.NewPCG(851, 1180))
					tape := make([]uint64, queries)
					for i := range tape {
						tape[i] = 100 + 100003*uint64(rng.IntN(n))
						if i%5 == 0 {
							tape[i]++
						}
					}
					b.ReportAllocs()
					i, sum := 0, 0
					for b.Loop() {
						if row, hit := c.fn(tape[i%queries]); hit {
							sum += len(row.data)
						}
						i++
					}
					ma1490Sink = sum
				})
			}
		}
	}
}
