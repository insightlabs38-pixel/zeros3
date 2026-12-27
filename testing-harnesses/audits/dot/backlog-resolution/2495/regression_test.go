package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"testing"
	"time"
)

type b2Physical2495 struct {
	ends, starts    []int
	dataEnd, header int
	calls, read     int
}

func b2PhysicalScan2495(r io.ReaderAt, size int64) (p b2Physical2495, err error) {
	read := func(off int64, n int) ([]byte, error) {
		if off < 0 || n < 0 || off > size || int64(n) > size-off {
			return nil, io.ErrUnexpectedEOF
		}
		b := make([]byte, n)
		m, e := r.ReadAt(b, off)
		p.calls++
		p.read += m
		if e != nil {
			return nil, e
		}
		if m != n {
			return nil, io.ErrUnexpectedEOF
		}
		return b, nil
	}
	bad := func() (b2Physical2495, error) { return p, fmt.Errorf("unsupported contiguous frame geometry") }
	h, e := read(0, 47)
	if e != nil {
		return p, e
	}
	if h[0] != 0x9e || h[1] != 0xa8 || string(h[2:10]) != "b2frame\x00" || h[10] != 0xd2 || h[15] != 0xcf || h[24] != 0xa4 || h[25] != 0x12 || h[26] != 0 || h[29] != 0xd3 || h[38] != 0xd3 || binary.BigEndian.Uint64(h[16:24]) != uint64(size) {
		return bad()
	}
	header, data := int64(binary.BigEndian.Uint32(h[11:15])), binary.BigEndian.Uint64(h[39:47])
	if header < 87 || header > size || data > uint64(size-header) {
		return bad()
	}
	end := header + int64(data)
	if size-end < 55 {
		return bad()
	}
	tr, e := read(size-23, 23)
	if e != nil {
		return p, e
	}
	if tr[0] != 0xce || tr[5] != 0xd8 {
		return bad()
	}
	trlen := int64(binary.BigEndian.Uint32(tr[1:5]))
	if trlen < 23 || trlen > size-end-16 {
		return bad()
	}
	ih, e := read(end, 16)
	if e != nil {
		return p, e
	}
	if ih[0] != 5 || ih[3] != 8 || int64(binary.LittleEndian.Uint32(ih[12:16])) != size-end-trlen {
		return bad()
	}
	p.header, p.dataEnd = int(header), int(end)
	p.ends = append(p.ends, int(header))
	for at := header; at < end; {
		c, e := read(at, 32)
		if e != nil {
			return p, e
		}
		n := int64(binary.LittleEndian.Uint32(c[12:16]))
		if c[0] != 5 || c[2]&5 != 5 || c[31]&8 != 0 || n < 32 || n > end-at || binary.LittleEndian.Uint32(c[4:8]) == 0 {
			return bad()
		}
		p.starts = append(p.starts, int(at))
		at += n
		p.ends = append(p.ends, int(at))
	}
	p.ends = append(p.ends, int(size))
	return p, nil
}
func b2Floor2495(ends []int, floor int) []int {
	var out []int
	last := 0
	for i, e := range ends {
		if i == len(ends)-1 || e-last >= floor {
			out = append(out, e)
			last = e
		}
	}
	return out
}
func TestBacklogNativeB2Physical2495(t *testing.T) {
	type row struct {
		Path, SHA, Name string
		Physical        []int
		DataEnd         int `json:"dataEnd"`
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2495/fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []row
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	type fixture struct {
		b []byte
		p b2Physical2495
	}
	f := map[string]fixture{}
	for _, r := range rows {
		b, e := os.ReadFile(r.Path)
		if e != nil {
			t.Fatal(e)
		}
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != r.SHA {
			t.Fatal("producer pin")
		}
		p, e := b2PhysicalScan2495(bytes.NewReader(b), int64(len(b)))
		if e != nil {
			t.Fatalf("%s %v", r.Name, e)
		}
		if p.dataEnd != r.DataEnd || !reflect.DeepEqual(append([]int{}, p.starts...), append([]int{}, r.Physical...)) {
			t.Fatalf("%s physical %v vs %v end %d/%d", r.Name, p.starts, r.Physical, p.dataEnd, r.DataEnd)
		}
		f[r.Name] = fixture{b, p}
		t.Logf("actual producer %s bytes=%d physical=%d header=%d end=%d scanCalls=%d scanBytes=%d", r.Name, len(b), len(p.starts), p.header, p.dataEnd, p.calls, p.read)
	}
	for _, name := range []string{"map", "point"} {
		for _, floor := range []int{-1, 0, 1024, 4096, 16384} {
			t.Run(fmt.Sprintf("%s-%d", name, floor), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				if e = s.CreateBucket("weather"); e != nil {
					t.Fatal(e)
				}
				start := time.Now()
				for i, which := range []string{"old", "new"} {
					v := f[name+"-"+which]
					key := fmt.Sprint(i)
					if floor < 0 {
						_, e = s.PutObject("weather", key, v.b, "application/octet-stream", nil)
					} else {
						sum := sha256.Sum256(v.b)
						n := int64(len(v.b))
						req := ComposeRequest{Version: 2, Bucket: "weather", Key: key, CutAtRanges: true, SHA256: hex.EncodeToString(sum[:]), Size: &n}
						last := 0
						for _, end := range b2Floor2495(v.p.ends, floor) {
							req.Ranges = append(req.Ranges, ComposeRange{Data: v.b[last:end]})
							last = end
						}
						if last != len(v.b) {
							t.Fatal("cut coverage")
						}
						_, e = s.Compose(context.Background(), req)
					}
					if e != nil {
						t.Fatal(e)
					}
					_, b, e := s.GetObject("weather", key)
					if e != nil || !bytes.Equal(b, v.b) {
						t.Fatal("whole identity", e)
					}
				}
				elapsed := time.Since(start)
				_, m0, e := s.headServed("weather", "0")
				if e != nil {
					t.Fatal(e)
				}
				_, m1, e := s.headServed("weather", "1")
				if e != nil {
					t.Fatal(e)
				}
				if m0.base != 0 || m1.base != 0 {
					t.Fatal("unexpected manifest shape")
				}
				known := map[[32]byte]bool{}
				for i := range m0.chunkCount() {
					known[m0.sum(i)] = true
				}
				var missing int64
				for i := range m1.chunkCount() {
					if !known[m1.sum(i)] {
						missing += m1.length(i)
					}
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("deep", e, v.Issues)
				}
				t.Logf("floor=%d old=%d new=%d unmatched=%d elapsed=%v", floor, m0.chunkCount(), m1.chunkCount(), missing, elapsed)
			})
		}
	}
}
