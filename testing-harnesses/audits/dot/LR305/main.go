package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"time"
)

var schema = []byte(`{"manifest_format_version":,"cdc_format_version":,"hash_algorithm":"sha256","manifest_uuid":"","total_length":,"chunks":[{"sha256":"","length":}],"object_sha256":"","etag":"","content_type":"application/octet-stream","metadata":[{"key":"","value":""}],"created_at":"","version_id":"","verified_ingest":true}`)

type row struct {
	sha  [32]byte
	data []byte
}
type cfg struct {
	name  string
	level int
	dict  []byte
}
type coded struct {
	packed bool
	data   []byte
}

func chk(e error) {
	if e != nil {
		panic(e)
	}
}
func cpu() time.Duration {
	var u syscall.Rusage
	chk(syscall.Getrusage(syscall.RUSAGE_SELF, &u))
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}
func load(path string) []row {
	f, e := os.Open(path)
	chk(e)
	defer f.Close()
	var out []row
	for {
		var h [36]byte
		_, e := io.ReadFull(f, h[:])
		if e == io.EOF {
			break
		}
		chk(e)
		n := binary.LittleEndian.Uint32(h[:4])
		if n == 0 || n > 65536 {
			panic("unexpected native inline length")
		}
		var x row
		copy(x.sha[:], h[4:])
		x.data = make([]byte, n)
		_, e = io.ReadFull(f, x.data)
		chk(e)
		if sha256.Sum256(x.data) != x.sha {
			panic("input export digest changed")
		}
		out = append(out, x)
	}
	if len(out) == 0 {
		panic("no native manifest rows")
	}
	return out
}
func enc(v cfg, rows []row) ([]coded, int, time.Duration, uint64) {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	start := cpu()
	var b bytes.Buffer
	var w *flate.Writer
	if v.name != "raw" {
		var e error
		w, e = flate.NewWriterDict(&b, v.level, v.dict)
		chk(e)
	}
	out := make([]coded, len(rows))
	total := 0
	for i, r := range rows {
		out[i] = coded{false, r.data}
		if w != nil {
			b.Reset()
			w.Reset(&b)
			_, e := w.Write(r.data)
			chk(e)
			chk(w.Close())
			if b.Len()+8 <= len(r.data) {
				out[i] = coded{true, bytes.Clone(b.Bytes())}
			}
		}
		total += len(out[i].data)
	}
	elapsed := cpu() - start
	runtime.ReadMemStats(&after)
	return out, total, elapsed, after.TotalAlloc - before.TotalAlloc
}
func dec(v cfg, rows []row, encoded []coded, order []int) (time.Duration, uint64, int) {
	var before, after runtime.MemStats
	var b bytes.Reader
	var scratch [65536]byte
	var extra [1]byte
	runtime.GC()
	runtime.ReadMemStats(&before)
	at := cpu()
	var r io.ReadCloser
	var checksum byte
	nPacked := 0
	for _, i := range order {
		raw, code := rows[i], encoded[i]
		out := code.data
		if code.packed {
			nPacked++
			b.Reset(code.data)
			if r == nil {
				r = flate.NewReaderDict(&b, v.dict)
			} else {
				chk(r.(flate.Resetter).Reset(&b, v.dict))
			}
			out = scratch[:len(raw.data)]
			_, e := io.ReadFull(r, out)
			chk(e)
			n, e := r.Read(extra[:])
			if n != 0 || e != io.EOF || b.Len() != 0 {
				panic("invalid exact compressed record boundary")
			}
		}
		d := sha256.Sum256(out)
		if d != raw.sha || !bytes.Equal(out, raw.data) {
			panic("manifest identity changed")
		}
		checksum ^= d[0]
	}
	if r != nil {
		chk(r.Close())
	}
	cost := cpu() - at
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(checksum)
	return cost, after.TotalAlloc - before.TotalAlloc, nPacked
}
func main() {
	if len(os.Args) != 2 {
		panic("pinned native export directory is required")
	}
	orderCfg := []cfg{
		{"raw", 0, nil}, {"plain1", 1, nil}, {"plain6", 6, nil}, {"schema1", 1, schema}, {"schema6", 6, schema},
	}
	if os.Getenv("LR305_REVERSE") == "1" {
		slices.Reverse(orderCfg)
	}
	for _, family := range []string{"curl", "nginx", "jq"} {
		rows := load(filepath.Join(os.Args[1], family+".rows"))
		rawBytes := 0
		order := make([]int, len(rows))
		for i, r := range rows {
			rawBytes += len(r.data)
			order[i] = i
		}
		rand.New(rand.NewSource(305)).Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
		for _, v := range orderCfg {
			for sample := range 4 {
				out, n, encT, encB := enc(v, rows)
				decT, decB, packed := dec(v, rows, out, order)
				fmt.Printf("LR305 family=%s arm=%s sample=%d rows=%d packed=%d raw=%d stored=%d dictionaryB=%d encNS=%d encAlloc=%d decHashNS=%d decAlloc=%d exact=true\n", family, v.name, sample, len(rows), packed, rawBytes, n, len(v.dict), encT.Nanoseconds(), encB, decT.Nanoseconds(), decB)
			}
		}
	}
}
