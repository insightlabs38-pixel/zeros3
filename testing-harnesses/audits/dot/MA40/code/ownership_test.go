package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"sync"
	"testing"
)

func TestMA40Inverse(t *testing.T) {
	counts := [][]int16{repZSpredLL, repZSpredOF, repZSpredML, {400, 32, 0, 64, 0, 8, -1, -1, 0, 6}, {32, 0, -1, -1, 30}}
	for i, c := range counts {
		tb, e := repZSbuildFSE(c, []int{6, 5, 6, 9, 6}[i])
		if e != nil {
			t.Fatal(e)
		}
		tb.initEnc()
		tb.calls = 128
		for _, hot := range []bool{false, true} {
			if hot {
				tb.initInv()
			}
			for sym := range c {
				for x := 0; x < len(tb.dec); x++ {
					want := -1
					for j, d := range tb.dec {
						if int(d.sym) == sym && int(d.base) <= x && (want == -1 || tb.dec[want].base < d.base) {
							want = j
						}
					}
					state, bits, nb, ok := tb.prev(sym, x)
					if want == -1 || x-int(tb.dec[want].base) >= 1<<tb.dec[want].nb {
						if ok {
							t.Fatalf("unexpected inverse: table=%d sym=%d x=%d", i, sym, x)
						}
					} else {
						d := tb.dec[want]
						if !ok || state != want || bits != uint32(x-int(d.base)) || nb != int(d.nb) {
							t.Fatalf("bad inverse: table=%d sym=%d x=%d", i, sym, x)
						}
					}
				}
			}
		}
		occupied, multi := 0, 0
		for j := range c {
			if n := tb.symOff[j+1] - tb.symOff[j]; n > 0 {
				occupied++
				if n > 1 {
					multi++
				}
			}
		}
		t.Logf("MA40ROWS symbols=%d occupied=%d multi=%d states=%d actual=%d", len(c), occupied, multi, len(tb.dec), len(tb.inv)*2)
	}
}

func TestMA40ConcurrentExact(t *testing.T) {
	raw, want := lr28Read(t, "lua.tar.zst"), lr28Read(t, "lua.tar")
	h := sha256.Sum256(raw)
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var units, rebuilt bytes.Buffer
			p, e := repZSParse(bytes.NewReader(raw), io.Discard, &units, repZSOptions{NoSeqModel: i%2 == 0})
			if e == nil {
				_, e = repZSReplay(&rebuilt, p.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(want), repZSDefaultLimits())
			}
			if e != nil || sha256.Sum256(rebuilt.Bytes()) != h {
				t.Errorf("worker %d: exact round trip: %v", i, e)
			}
		}(i)
	}
	wg.Wait()
}

func TestMA40AnchoredReplay(t *testing.T) {
	for _, family := range []string{"lua", "nginx", "zstd-src-fragment"} {
		raw, want := lr28Read(t, family+".tar.zst"), lr28Read(t, family+".tar")
		for _, explicit := range []bool{false, true} {
			var units bytes.Buffer
			p, e := repZSParse(bytes.NewReader(raw), io.Discard, &units, repZSOptions{NoSeqModel: explicit, CheckpointEvery: 4})
			if e != nil {
				t.Fatal(e)
			}
			cp := p.Checkpoints[len(p.Checkpoints)/2]
			var out bytes.Buffer
			rs, e := repZSReplayFrom(&out, p.Skeleton, &cp, bytes.NewReader(units.Bytes()[cp.UnitOff:]), bytes.NewReader(want), int64(len(raw)))
			if e != nil || !bytes.Equal(raw[cp.CompOff:], out.Bytes()) || rs.Out != int64(out.Len()) {
				t.Fatalf("%s explicit=%t checkpoint=%+v: %v", family, explicit, cp, e)
			}
			t.Logf("MA40RANGE family=%s explicit=%t in=%d bytes=%d blocks=%d hash=%x", family, explicit, cp.CompOff, rs.Out, rs.Blocks, sha256.Sum256(out.Bytes()))
		}
	}
}

func BenchmarkMA40Replay(b *testing.B) {
	raw, want := lr28Read(b, "nginx.tar.zst"), lr28Read(b, "nginx.tar")
	for _, explicit := range []bool{false, true} {
		var units bytes.Buffer
		p, e := repZSParse(bytes.NewReader(raw), io.Discard, &units, repZSOptions{NoSeqModel: explicit})
		if e != nil {
			b.Fatal(e)
		}
		b.Run(fmt.Sprintf("nginx/explicit-%t", explicit), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(raw)))
			for b.Loop() {
				n, e := repZSReplay(io.Discard, p.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(want), repZSDefaultLimits())
				if e != nil || n != int64(len(raw)) {
					b.Fatalf("replay: %d %v", n, e)
				}
			}
		})
	}
}

func TestMA40Holdout(t *testing.T) {
	if os.Getenv("MA40_HOLDOUT") != "" {
		for _, f := range []string{"http-fast", "http-dense"} {
			raw, want := lr28Read(t, f+".tar.zst"), lr28Read(t, f+".tar")
			for _, explicit := range []bool{false, true} {
				var units, plain, out bytes.Buffer
				p, e := repZSParse(bytes.NewReader(raw), &plain, &units, repZSOptions{NoSeqModel: explicit, CheckpointEvery: 4})
				if e != nil || !bytes.Equal(want, plain.Bytes()) {
					t.Fatalf("%s decode %v", f, e)
				}
				_, e = repZSReplay(&out, p.Raw, bytes.NewReader(units.Bytes()), bytes.NewReader(want), repZSDefaultLimits())
				if e != nil || !bytes.Equal(raw, out.Bytes()) {
					t.Fatalf("%s replay %v", f, e)
				}
				t.Logf("MA40HOLDOUT family=%s explicit=%t wire=%x skeleton=%x units=%x", f, explicit, sha256.Sum256(raw), sha256.Sum256(p.Raw), sha256.Sum256(units.Bytes()))
			}
		}
	}
}

// Physical inverse-row demand by table definition on regular valid archives.
func TestMA40RuntimeTableOccupancy(t *testing.T) {
	names := []string{"lua", "nginx", "lua-next", "zstd-src-fragment", "synthetic-repeat", "synthetic-unique"}
	if os.Getenv("MA40_HOLDOUT") != "" {
		names = append(names, "http-fast", "http-dense")
	}
	for _, f := range names {
		raw := lr28Read(t, f+".tar.zst")
		if binary.LittleEndian.Uint32(raw) != repZSmagicStd {
			t.Fatal(f)
		}
		n := repZSfhdLen(raw[4])
		hdr, err := repZSparseFrameHeader(raw[4:4+n], repZSDefaultLimits())
		if err != nil {
			t.Fatal(err)
		}
		var st repZScodingState
		unique := make(map[*repZSfseTable]bool)
		var dense, compact, allRows, singleRows, emptyRows, hot, occurrences int
		pos := 4 + n
		for {
			b := uint32(raw[pos]) | uint32(raw[pos+1])<<8 | uint32(raw[pos+2])<<16
			typ, size := repZSBlockType(b>>1&3), int(b>>3)
			if typ == repZSBlockRLE {
				size = 1
			}
			pos += 3
			if typ == repZSBlockCompressed {
				h, e := repZSscanBlock(&st, raw[pos:pos+size], hdr.blockMax())
				if e != nil {
					t.Fatal(e)
				}
				for _, tab := range h.seq.tabs {
					if tab == nil || tab.kind != 2 {
						continue
					}
					occurrences++
					if unique[tab] {
						continue
					}
					unique[tab] = true
					if h.seq.n >= 129 {
						hot++
					}
					for _, c := range tab.counts {
						allRows++
						dense += 2 * len(tab.dec)
						switch c {
						case -1, 1:
							singleRows++
						case 0:
							emptyRows++
						default:
							compact += 2 * len(tab.dec)
						}
					}
					compact += len(tab.counts)
				}
			}
			pos += size
			if b&1 != 0 {
				break
			}
		}
		t.Logf("MA40OCCUPANCY %s unique=%d occurrences=%d firstBlockHot=%d rows=%d singleton=%d empty=%d denseB=%d compactB=%d", f, len(unique), occurrences, hot, allRows, singleRows, emptyRows, dense, compact)
	}
}
