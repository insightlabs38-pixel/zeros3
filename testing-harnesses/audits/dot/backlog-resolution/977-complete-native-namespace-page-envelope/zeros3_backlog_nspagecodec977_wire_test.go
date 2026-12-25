package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// Only existing healthy canonical object rows are transformed. Layout of
// the original prefix and footer is retained byte-for-byte, not synthesized.
func identityOffset977(payload []byte, strs []string) (int, bool) {
	r := nsReader{b: payload, strs: strs}
	r.skipRef()
	fl := r.take(1)
	r.take(sha256.Size)
	r.uv()
	r.uv()
	if r.err != nil || len(fl) != 1 || fl[0]&(nsFlagUUID|nsFlagETag) != (nsFlagUUID|nsFlagETag) || len(r.b) != 32 {
		return 0, false
	}
	return len(payload) - 32, true
}
func prefix977(b []byte) int64 {
	var x [8]byte
	copy(x[2:], b[:6])
	return int64(binary.BigEndian.Uint64(x[:]))
}

type pageDict977 struct {
	m    map[[16]byte]uint64
	tags [][16]byte
}

func dict977(pages [][]byte, strs []string) pageDict977 {
	freq := map[[16]byte]int{}
	var order [][16]byte
	for _, b := range pages {
		p, e := nsParsePage(b)
		if e != nil {
			panic(e)
		}
		var k, payload []byte
		for at := 0; at < len(p.rows); {
			at, k, payload, e = p.row(at, k)
			if e != nil {
				panic(e)
			}
			if pos, ok := identityOffset977(payload, strs); ok {
				tag := [16]byte(payload[pos+16:])
				if freq[tag] == 0 {
					order = append(order, tag)
				}
				freq[tag]++
			}
		}
	}
	d := pageDict977{m: map[[16]byte]uint64{}}
	for _, tag := range order {
		if freq[tag] > 1 {
			d.m[tag] = uint64(len(d.tags) + 1)
			d.tags = append(d.tags, tag)
		}
	}
	return d
}
func encodePage977(b []byte, strs []string, d *pageDict977) ([]byte, error) {
	p, e := nsParsePage(b)
	if e != nil {
		return nil, e
	}
	n := int(binary.LittleEndian.Uint32(b[len(b)-8:]))
	groupN := (n + nsRestartEvery - 1) / nsRestartEvery
	base := make([]int64, groupN)
	has := make([]bool, groupN)
	mark := make([]byte, (n+7)/8)
	// Store one explicit restart base, then exact per-row wire and original footer.
	wire := binary.AppendUvarint(nil, uint64(n))
	wire = binary.AppendUvarint(wire, uint64(len(p.rows)))
	wire = binary.AppendUvarint(wire, uint64(len(p.restarts)+12))
	start := len(wire)
	wire = append(wire, make([]byte, groupN*6+len(mark))...)
	var key, payload []byte
	for at, row := 0, 0; at < len(p.rows); row++ {
		old := at
		at, key, payload, e = p.row(at, key)
		if e != nil {
			return nil, e
		}
		idx, ok := identityOffset977(payload, strs)
		if !ok {
			wire = append(wire, p.rows[old:at]...)
			continue
		}
		mark[row/8] |= 1 << uint(row%8)
		group := row / nsRestartEvery
		uuid := payload[idx : idx+16]
		v := prefix977(uuid)
		if !has[group] {
			base[group] = v
			has[group] = true
			var x [8]byte
			binary.BigEndian.PutUint64(x[:], uint64(v))
			copy(wire[start+group*6:], x[2:])
		}
		wire = append(wire, p.rows[old:at-32]...)
		wire = binary.AppendVarint(wire, v-base[group])
		wire = append(wire, uuid[6:]...)
		etag := [16]byte(payload[idx+16:])
		if d == nil {
			wire = append(wire, etag[:]...)
		} else {
			q := d.m[etag]
			wire = binary.AppendUvarint(wire, q)
			if q == 0 {
				wire = append(wire, etag[:]...)
			}
		}
	}
	copy(wire[start+groupN*6:], mark)
	wire = append(wire, b[len(p.rows):]...)
	return wire, nil
}
func decodePage977(wire []byte, d *pageDict977) ([]byte, error) {
	takeNum := func(p *[]byte) (int, error) {
		v, n := binary.Uvarint(*p)
		if n <= 0 || v > uint64(nsMaxPage) {
			return 0, fmt.Errorf("reference varint")
		}
		*p = (*p)[n:]
		return int(v), nil
	}
	p := wire
	n, e := takeNum(&p)
	if e != nil {
		return nil, e
	}
	rowBytes, e := takeNum(&p)
	if e != nil {
		return nil, e
	}
	footer, e := takeNum(&p)
	if e != nil {
		return nil, e
	}
	groups := (n + nsRestartEvery - 1) / nsRestartEvery
	nb := groups * 6
	nm := (n + 7) / 8
	if nb+nm+footer > len(p) {
		return nil, io.ErrUnexpectedEOF
	}
	bases, mark := p[:nb], p[nb:nb+nm]
	p = p[nb+nm:]
	out := make([]byte, 0, rowBytes+footer)
	for row := 0; row < n; row++ {
		hdr := p
		_, a := binary.Uvarint(p)
		if a <= 0 {
			return nil, fmt.Errorf("reference row shared")
		}
		suffix, b := binary.Uvarint(p[a:])
		if b <= 0 {
			return nil, fmt.Errorf("reference row suffix")
		}
		plen, c := binary.Uvarint(p[a+b:])
		if c <= 0 {
			return nil, fmt.Errorf("reference row length")
		}
		length := a + b + c + int(suffix) + int(plen)
		if mark[row/8]&(1<<uint(row%8)) == 0 {
			if length > len(p) {
				return nil, io.ErrUnexpectedEOF
			}
			out = append(out, p[:length]...)
			p = p[length:]
			continue
		}
		pre := length - 32
		if pre < 0 || pre > len(p) {
			return nil, io.ErrUnexpectedEOF
		}
		out = append(out, hdr[:pre]...)
		p = p[pre:]
		delta, k := binary.Varint(p)
		if k <= 0 || len(p) < k+10 {
			return nil, io.ErrUnexpectedEOF
		}
		p = p[k:]
		var b8 [8]byte
		copy(b8[2:], bases[(row/nsRestartEvery)*6:])
		v := int64(binary.BigEndian.Uint64(b8[:])) + delta
		binary.BigEndian.PutUint64(b8[:], uint64(v))
		out = append(out, b8[2:]...)
		out = append(out, p[:10]...)
		p = p[10:]
		if d == nil {
			if len(p) < 16 {
				return nil, io.ErrUnexpectedEOF
			}
			out = append(out, p[:16]...)
			p = p[16:]
		} else {
			q, k := binary.Uvarint(p)
			if k <= 0 || q > uint64(len(d.tags)) {
				return nil, fmt.Errorf("reference dictionary index")
			}
			p = p[k:]
			if q == 0 {
				if len(p) < 16 {
					return nil, io.ErrUnexpectedEOF
				}
				out = append(out, p[:16]...)
				p = p[16:]
			} else {
				out = append(out, d.tags[q-1][:]...)
			}
		}
	}
	if len(out) != rowBytes || len(p) != footer {
		return nil, fmt.Errorf("reference extent")
	}
	return append(out, p...), nil
}
func compressPage977(b []byte) ([]byte, error) {
	var v bytes.Buffer
	z, e := flate.NewWriter(&v, flate.BestSpeed)
	if e != nil {
		return nil, e
	}
	if _, e = z.Write(b); e != nil {
		return nil, e
	}
	if e = z.Close(); e != nil {
		return nil, e
	}
	return v.Bytes(), nil
}
func cpu977() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
func measureNSPageCodec977(t *testing.T, g *nsGen) {
	obj, hist := g.tables()
	st, e := g.f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	var histBytes int64
	for _, n := range hist.dir.Len {
		histBytes += int64(n)
	}
	pages := make([][]byte, obj.pages())
	var raw int
	for i := range pages {
		p, e := obj.readPage(i, nil)
		if e != nil {
			t.Fatal(e)
		}
		pages[i] = p
		raw += len(p)
	}
	t.Logf("page977 generation=%d current_page_bytes=%d history_page_bytes=%d other=%d", st.Size(), raw, histBytes, st.Size()-int64(raw)-histBytes)
	runtime.GC()
	var dm0, dm1 runtime.MemStats
	runtime.ReadMemStats(&dm0)
	dcpu, dat := cpu977(), time.Now()
	d := dict977(pages, g.strs)
	dictWire := binary.AppendUvarint(nil, uint64(len(d.tags)))
	for _, tag := range d.tags {
		dictWire = append(dictWire, tag[:]...)
	}
	dictBytes := len(dictWire)
	n, off := binary.Uvarint(dictWire)
	if off <= 0 || uint64(len(dictWire)-off) != n*16 {
		t.Fatal("reference dictionary extent")
	}
	replayed := pageDict977{tags: make([][16]byte, n)}
	for i := range replayed.tags {
		copy(replayed.tags[i][:], dictWire[off+i*16:off+i*16+16])
		if replayed.tags[i] != d.tags[i] {
			t.Fatal("reference dictionary replay")
		}
	}

	runtime.ReadMemStats(&dm1)
	t.Logf("page977 dictionary_build tags=%d bytes=%d cpu_ns=%d wall=%s alloc=%d", len(d.tags), dictBytes, cpu977()-dcpu, time.Since(dat), dm1.TotalAlloc-dm0.TotalAlloc)
	// Complete physical page representation incl per-page tag; dictionary
	// is charged once. No metadata authority is imported or substituted.
	for mode := 0; mode < 4; mode++ {
		for trial := 0; trial < 4; trial++ {
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			cpu, at := cpu977(), time.Now()
			type entry struct {
				wire []byte
				kind int
			}
			es := make([]entry, len(pages))
			stored := 0
			admitted := 0
			var dp *pageDict977
			if mode >= 2 {
				dp = &d
				stored += dictBytes
			}
			for i, p := range pages {
				var q []byte
				var e error
				switch mode {
				case 0:
					q, e = compressPage977(p)
				case 1, 2:
					q, e = encodePage977(p, g.strs, dp)
				case 3:
					q, e = encodePage977(p, g.strs, dp)
					if e == nil {
						q, e = compressPage977(q)
					}
				}
				if e != nil {
					t.Fatal(e)
				}
				if len(q) < len(p) {
					es[i] = entry{q, mode + 1}
					admitted++
				} else {
					es[i] = entry{p, 0}
				}
				stored += len(es[i].wire) + 1
			}
			encCPU, encWall := cpu977()-cpu, time.Since(at)
			runtime.ReadMemStats(&b)
			encAlloc := b.TotalAlloc - a.TotalAlloc
			runtime.GC()
			runtime.ReadMemStats(&a)
			cpu, at = cpu977(), time.Now()
			for i, x := range es {
				p := x.wire
				if x.kind == 1 || x.kind == 4 {
					z := flate.NewReader(bytes.NewReader(p))
					var e error
					p, e = io.ReadAll(z)
					z.Close()
					if e != nil {
						t.Fatal(e)
					}
				}
				if x.kind >= 2 {
					var e error
					var decodeDict *pageDict977
					if dp != nil {
						decodeDict = &replayed
					}
					p, e = decodePage977(p, decodeDict)
					if e != nil {
						t.Fatal(e)
					}
				}
				// Complete raw native page equality is independent of replay logic.
				if !bytes.Equal(p, pages[i]) {
					t.Fatal("exact original full native page", i, mode)
				}
				var next []byte
				if i+1 < len(pages) {
					next = obj.firstKey(i + 1)
				}
				if e := nsValidatePage(p, obj.firstKey(i), next); e != nil {
					t.Fatal(e)
				}
			}
			decCPU, decWall := cpu977()-cpu, time.Since(at)
			runtime.ReadMemStats(&b)
			decAlloc := b.TotalAlloc - a.TotalAlloc
			t.Logf("page977 mode=%d trial=%d pages=%d admitted=%d dictionary=%d raw=%d stored=%d enc_cpu_ns=%d enc_wall=%s enc_alloc=%d dec_cpu_ns=%d dec_wall=%s dec_alloc=%d", mode, trial, len(pages), admitted, dictBytes, raw, stored, encCPU, encWall, encAlloc, decCPU, decWall, decAlloc)
		}
	}
}
