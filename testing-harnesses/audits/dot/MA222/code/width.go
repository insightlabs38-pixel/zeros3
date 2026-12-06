// Lab-only metadata shape. Never authorizes a parse or skips verification.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"time"
)

type shape struct {
	ManifestUUID string    `json:"manifest_uuid"`
	CreatedAt    time.Time `json:"created_at"`
	Chunks       []string  `json:"chunks"`
}

func rawJSON(data []byte) ([]byte, error) {
	var m struct {
		At json.RawMessage `json:"created_at"`
	}
	if e := json.Unmarshal(data, &m); e != nil {
		return nil, e
	}
	if len(m.At) < 2 || m.At[0] != '"' || m.At[len(m.At)-1] != '"' {
		return nil, errors.New("expected quoted timestamp")
	}
	return m.At[1 : len(m.At)-1], nil
}
func rawBinary(data []byte) ([]byte, error) {
	if len(data) < 16 || !bytes.HasPrefix(data, []byte("ZMF2")) {
		return nil, errors.New("not a ZMF2-shaped fixture")
	}
	data = data[16:]
	for i := range 5 {
		w, n := binary.Uvarint(data)
		if n <= 0 || w > uint64(len(data)-n) {
			return nil, errors.New("truncated field")
		}
		if i == 4 {
			return data[n : n+int(w)], nil
		}
		data = data[n+int(w):]
	}
	return nil, errors.New("unreachable")
}
func padToMax(token []byte) int {
	// Invoke only for a separately verified RFC3339 spelling.
	n := 30
	if token[len(token)-1] != 'Z' {
		n = 35
	}
	return n - len(token)
}
func makeBinary(tok string, n int) []byte {
	data := make([]byte, 16)
	copy(data, "ZMF2")
	for _, s := range []string{"fixture-uuid", "fixture-version", "application/octet-stream", "etag", tok} {
		data = binary.AppendUvarint(data, uint64(len(s)))
		data = append(data, s...)
	}
	return append(data, make([]byte, n*36)...)
}
func main() {
	var sink int
	for _, text := range []string{"2026-12-06T05:10:22Z", "2026-12-06T05:10:22.000Z", "2026-12-06T05:10:22.123456789Z", "2026-12-06T05:10:22+00:00", "2026-12-06T05:10:22.001+05:30"} {
		at, e := time.Parse(time.RFC3339Nano, text)
		if e != nil {
			panic(e)
		}
		js := []byte(fmt.Sprintf("{\"created_at\":%q}", text))
		b := makeBinary(text, 0)
		for _, candidate := range []struct {
			data []byte
			read func([]byte) ([]byte, error)
		}{{js, rawJSON}, {b, rawBinary}} {
			tok, e := candidate.read(candidate.data)
			if e != nil || string(tok) != text || padToMax(tok) < 0 {
				panic(fmt.Sprintf("width %s %v", tok, e))
			}
		}
		round, e := at.MarshalText()
		if e != nil {
			panic(e)
		}
		fmt.Printf("MA222SPELL wire=%s wireWidth=%d semanticWidth=%d chargeSlack=%d\n", text, len(text), len(round), padToMax([]byte(text)))
	}
	for _, n := range []int{0, 8, 128, 1024} {
		m := shape{ManifestUUID: "fixture", CreatedAt: time.Date(2026, 12, 6, 12, 15, 20, 230_000_000, time.UTC)}
		for range n {
			m.Chunks = append(m.Chunks, "a141b93752a959c28a6822bf08ed85f6d918511d90d2ed2f4cf4976126dd7dc9")
		}
		tok, e := m.CreatedAt.MarshalText()
		if e != nil {
			panic(e)
		}
		js, e := json.Marshal(m)
		if e != nil {
			panic(e)
		}
		bin := makeBinary(string(tok), n)
		for rep := range 6 {
			for i := range 3 {
				arm := (rep + i) % 3
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				begin := time.Now()
				const calls = 300
				for range calls {
					if arm == 0 {
						var decoded shape
						if e := json.Unmarshal(js, &decoded); e != nil {
							panic(e)
						}
						if !decoded.CreatedAt.Equal(m.CreatedAt) {
							panic("decoded timestamp changed")
						}
						sink += len(decoded.Chunks)
					} else {
						var got []byte
						var e error
						if arm == 1 {
							got, e = rawJSON(js)
						} else {
							got, e = rawBinary(bin)
						}
						if e != nil || !bytes.Equal(got, tok) {
							panic("observed width changed")
						}
						sink += padToMax(got)
					}
				}
				wall := time.Since(begin)
				runtime.ReadMemStats(&after)
				fmt.Printf("MA222 n=%d arm=%d rep=%d calls=%d json=%d binary=%d ns=%d heap=%d alloc=%d\n", n, arm, rep, calls, len(js), len(bin), wall.Nanoseconds(), after.TotalAlloc-before.TotalAlloc, after.Mallocs-before.Mallocs)
			}
		}
	}
	fmt.Printf("sink=%d\n", sink)
}
