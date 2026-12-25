package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
	"time"
)

// Codebook is immutable and exact. No inferred shared model identity.
func fpeTab774(d ncNumcoreDType, words []byte) *ncNumcore_ransTab {
	sh, eb, _ := ncNumcore_fpeSplit(d)
	w := d.Width()
	cnt := make([]uint32, 1<<eb)
	for i := 0; i < len(words)/w; i++ {
		cnt[(ncNumcoreLE(words, w, i)>>sh)&(1<<eb-1)]++
	}
	tab, e := ncNumcore_newTab(ncNumcore_normFreqs(cnt))
	if e != nil {
		panic(e)
	}
	return tab
}

// Body deliberately matches native FPE streams except for externalized frequency prefix.
func fpeBody774(d ncNumcoreDType, words []byte, tab *ncNumcore_ransTab) ([]byte, bool) {
	sh, eb, _ := ncNumcore_fpeSplit(d)
	w := d.Width()
	n := len(words) / w
	rawN := uint(8*w) - eb
	lowMask := uint32(1)<<sh - 1
	raw := make([]byte, 0, n*int(rawN)/8+8)
	syms := make([]uint8, n)
	var acc uint64
	var have uint
	for i := 0; i < n; i++ {
		v := ncNumcoreLE(words, w, i)
		e := (v >> sh) & (1<<eb - 1)
		if tab.freq[e] == 0 {
			return nil, false
		}
		syms[i] = uint8(e)
		r := v&lowMask | (v>>(sh+eb))<<sh
		acc |= uint64(r) << have
		have += rawN
		for have >= 8 {
			raw = append(raw, byte(acc))
			acc >>= 8
			have -= 8
		}
	}
	if have > 0 {
		raw = append(raw, byte(acc))
	}
	out := binary.AppendUvarint(nil, uint64(len(raw)))
	enc := ncNumcore_newRansEnc()
	for i := n - 1; i >= 0; i-- {
		s := syms[i]
		enc.put(i&1, uint32(tab.freq[s]), uint32(tab.start[s]))
	}
	out = append(out, enc.finish()...)
	return append(out, raw...), true
}
func fpeDecode774(d ncNumcoreDType, b []byte, n int, tab *ncNumcore_ransTab) ([]byte, error) {
	sh, eb, _ := ncNumcore_fpeSplit(d)
	w := d.Width()
	rawN := uint(8*w) - eb
	rl, k := binary.Uvarint(b)
	if k <= 0 || rl != (uint64(n)*uint64(rawN)+7)/8 {
		return nil, fmt.Errorf("raw")
	}
	dec, k2, e := ncNumcore_newRansDec(b[k:])
	if e != nil {
		return nil, e
	}
	if uint64(len(b)-k-k2) != rl {
		return nil, fmt.Errorf("extent")
	}
	raw := b[k+k2:]
	out := make([]byte, n*w)
	lowMask := uint32(1)<<sh - 1
	var bp uint64
	for i := 0; i < n; i++ {
		x, e := dec.get(i&1, tab)
		if e != nil {
			return nil, e
		}
		at := int(bp >> 3)
		var v uint64
		if at+8 <= len(raw) {
			v = binary.LittleEndian.Uint64(raw[at:])
		} else {
			for j := 0; j < 8 && at+j < len(raw); j++ {
				v |= uint64(raw[at+j]) << uint(8*j)
			}
		}
		r := uint32(v>>uint(bp&7)) & (1<<rawN - 1)
		bp += uint64(rawN)
		ncNumcorePutLE(out, w, i, r&lowMask|uint32(x)<<sh|(r>>sh)<<(sh+eb))
	}
	for j := 0; j < 2; j++ {
		if dec.pos[j] != len(dec.buf[j]) || dec.x[j] != ncNumcore_ransL {
			return nil, fmt.Errorf("terminal")
		}
	}
	return out, nil
}

type stats774 struct {
	windows, missing, selected, strictWins     int
	native, shared, guarded, tableBytes        int64
	nativeEnc, nativeDec, sharedEnc, sharedDec time.Duration
}

func study774(t *testing.T, d ncNumcoreDType, prev, cur []byte, label, policy string, win int) stats774 {
	t.Helper()
	w := d.Width()
	var st stats774
	// Only previous checkpoint or first current window may supply a codebook.
	var tab *ncNumcore_ransTab
	if policy == "prior" {
		tab = fpeTab774(d, prev)
	} else {
		tab = fpeTab774(d, cur[:min(len(cur), win*w)])
	}
	prefix := ncNumcore_appendFreqs(nil, tab.freq)
	st.tableBytes = int64(len(prefix))
	st.shared = st.tableBytes
	st.guarded = st.tableBytes
	f, k, e := ncNumcore_readFreqs(prefix, len(tab.freq))
	if e != nil || k != len(prefix) {
		t.Fatal("codebook", e)
	}
	decodedTab, e := ncNumcore_newTab(f)
	if e != nil {
		t.Fatal(e)
	}
	for at := 0; at < len(cur); at += win * w {
		body := cur[at:min(at+win*w, len(cur))]
		n := len(body) / w
		st.windows++
		now := time.Now()
		stock, ok := ncNumcoreFPEEncode(d, body)
		st.nativeEnc += time.Since(now)
		if !ok {
			t.Fatal("native encode")
		}
		st.native += int64(len(stock))
		now = time.Now()
		v, e := ncNumcoreFPEDecode(d, stock, n)
		st.nativeDec += time.Since(now)
		if e != nil || !bytes.Equal(v, body) {
			t.Fatal("native exact", e)
		}
		// Verify reference split under native per-window table byte-identically.
		local := fpeTab774(d, body)
		nativePrefix := ncNumcore_appendFreqs(nil, local.freq)
		same, ok := fpeBody774(d, body, local)
		if !ok || !bytes.Equal(append(nativePrefix, same...), stock) {
			t.Fatal("native stream mismatch", label, at)
		}
		now = time.Now()
		p, ok := fpeBody774(d, body, tab)
		st.sharedEnc += time.Since(now)
		if !ok {
			st.missing++
			st.shared += int64(len(stock) + 1)
			st.guarded += int64(len(stock) + 1)
			continue
		}
		now = time.Now()
		v, e = fpeDecode774(d, p, n, decodedTab)
		st.sharedDec += time.Since(now)
		if e != nil || !bytes.Equal(v, body) {
			t.Fatal("ref exact", label, at, e)
		}
		// Also prove stock decoder accepts exactly the recombined bytes.
		v, e = ncNumcoreFPEDecode(d, append(append([]byte(nil), prefix...), p...), n)
		if e != nil || !bytes.Equal(v, body) {
			t.Fatal("native shared exact", e)
		}
		st.shared += int64(len(p) + 1)
		if len(p) < len(stock) {
			st.strictWins++
			st.selected++
			st.guarded += int64(len(p) + 1)
		} else {
			st.guarded += int64(len(stock) + 1)
		}
	}
	return st
}
func TestBacklogFPE774(t *testing.T) {
	pairs := [][3]string{{"qwen-general", "/tmp/zs-qwen572/base-subset.safetensors", "/tmp/zs-qwen572/instruct-subset.safetensors"}, {"qwen-coder", "/tmp/zs-coder584/coder-base-subset.safetensors", "/tmp/zs-coder584/coder-instruct-subset.safetensors"}, {"smol", "/tmp/zs289-corpus/base-subset.safetensors", "/tmp/zs289-corpus/instruct-subset.safetensors"}, {"pythia-early", "/tmp/zs-pythia772/early-a-subset.safetensors", "/tmp/zs-pythia772/early-b-subset.safetensors"}, {"pythia-late", "/tmp/zs-pythia772/late-a-subset.safetensors", "/tmp/zs-pythia772/late-b-subset.safetensors"}}
	for _, p := range pairs {
		t.Run(p[0], func(t *testing.T) {
			a, e := os.ReadFile(p[1])
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(p[2])
			if e != nil {
				t.Fatal(e)
			}
			fa, e := repSTParse(bytes.NewReader(a), int64(len(a)), repSTOptions{})
			if e != nil {
				t.Fatal(e)
			}
			fb, e := repSTParse(bytes.NewReader(b), int64(len(b)), repSTOptions{})
			if e != nil {
				t.Fatal(e)
			}
			am := map[string]repSTTensor{}
			for _, x := range fa.Tensors {
				am[x.Name] = x
			}
			for _, x := range fb.Tensors {
				y, ok := am[x.Name]
				if !ok || y.DType != x.DType || y.Size() != x.Size() || fmt.Sprint(y.Shape) != fmt.Sprint(x.Shape) {
					t.Fatal("unaligned", x.Name)
				}
				var d ncNumcoreDType
				switch x.DType {
				case "BF16":
					d = ncNumcoreDBF16
				case "F16":
					d = ncNumcoreDF16
				case "F32":
					d = ncNumcoreDF32
				default:
					continue
				}
				aa, bb := a[fa.DataStart+y.Begin:fa.DataStart+y.End], b[fb.DataStart+x.Begin:fb.DataStart+x.End]
				for _, win := range []int{4096, 65536} {
					for _, policy := range []string{"prior", "first"} {
						s := study774(t, d, aa, bb, p[0]+"/"+x.Name, policy, win)
						t.Logf("fpe774 family=%s tensor=%s dtype=%s win=%d policy=%s windows=%d original=%d native=%d shared=%d guarded=%d table=%d missing=%d selected=%d native_enc=%s native_dec=%s shared_enc=%s shared_dec=%s", p[0], x.Name, x.DType, win, policy, s.windows, len(bb), s.native, s.shared, s.guarded, s.tableBytes, s.missing, s.selected, s.nativeEnc, s.nativeDec, s.sharedEnc, s.sharedDec)
					}
				}
			}
		})
	}
}
