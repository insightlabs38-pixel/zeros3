package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestIndependentEncoder2532(t *testing.T) {
	var f struct {
		SHA  string
		Rows []struct {
			Family, SHA                            string
			Off, Size, Want, TS, Level, BS, Marker int
		}
	}
	b, e := os.ReadFile("fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &f); e != nil {
		t.Fatal(e)
	}
	p, e := os.ReadFile("payload.bin")
	if e != nil {
		t.Fatal(e)
	}
	if fmt.Sprintf("%x", sha256.Sum256(p)) != f.SHA {
		t.Fatal("packet identity")
	}
	type row struct {
		Family, SHA                 string
		Off, Bytes, Plain, Producer int
	}
	var rows []row
	// Preserve a reproducible external cross-check subset stratified by family.
	packet := []byte{}
	counts := map[string]int{}
	stats := map[string][3]int{}
	for _, r := range f.Rows {
		raw := make([]byte, r.Want)
		if e := decodeBloscLZ2532(raw, p[r.Off:r.Off+r.Size]); e != nil {
			t.Fatal(e)
		}
		q := encodeBloscLZ2532(raw)
		if q == nil {
			q = raw
		} else {
			d := make([]byte, len(raw))
			if e := decodeBloscLZ2532(d, q); e != nil || fmt.Sprintf("%x", sha256.Sum256(d)) != r.SHA {
				t.Fatalf("encoder %v %v", r, e)
			}
		}
		s := stats[r.Family]
		s[0] += len(raw)
		s[1] += r.Size
		s[2] += len(q)
		stats[r.Family] = s
		if counts[r.Family] >= 20 {
			continue
		}
		counts[r.Family]++
		frame := make([]byte, 24)
		frame[0] = 2
		frame[1] = 1
		frame[2] = 16
		frame[3] = 1
		binary.LittleEndian.PutUint32(frame[4:], uint32(len(raw)))
		binary.LittleEndian.PutUint32(frame[8:], uint32(len(raw)))
		binary.LittleEndian.PutUint32(frame[12:], uint32(24+len(q)))
		binary.LittleEndian.PutUint32(frame[16:], 20)
		binary.LittleEndian.PutUint32(frame[20:], uint32(len(q)))
		frame = append(frame, q...)
		rows = append(rows, row{r.Family, r.SHA, len(packet), len(frame), len(raw), r.Size})
		packet = append(packet, frame...)
	}
	t.Logf("plain/producer/new by family=%v", stats)
	b, e = json.Marshal(rows)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile("encoded.json", b, 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile("encoded.bin", packet, 0600); e != nil {
		t.Fatal(e)
	}
}
