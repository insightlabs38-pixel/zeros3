package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"sort"
	"testing"
	"time"
)

func pointShape74(k byte, b []byte, n, pos int) (int, int, error) {
	end := min(n, pos+4096)
	if k == packCodecRaw {
		return end - pos + packRecordHeaderSize, 2, nil
	}
	if !isBlockedCodec(k) {
		return len(b) + packRecordHeaderSize, 1, nil
	}
	z, e := parsePackBlocksCodec(k, b, len(b), uint32(n))
	if e != nil {
		return 0, 0, e
	}
	total, reads := packBlockHeader+len(z.lens)*packBlockEntry+packRecordHeaderSize, 1
	for i := pos >> z.log; i < len(z.lens); i++ {
		lo, _ := z.blockSpan(i, uint32(n))
		if lo >= end {
			break
		}
		total += int(z.lens[i] &^ packBlockRaw)
		reads++
	}
	return total, reads, nil
}
func guard74(before []byte, k0 byte, after []byte, k1 byte, n int, strict bool) (bool, string) {
	if len(after) >= len(before) {
		return false, "not-smaller"
	}
	for j := 0; j < 6; j++ {
		at := j * max(0, n-4096) / 5
		a, r, e := pointShape74(k0, before, n, at)
		b, s, q := pointShape74(k1, after, n, at)
		if e != nil || q != nil {
			return false, "geometry"
		}
		if b*100 > a*105 {
			return false, "read-bytes"
		}
		if strict && s > r {
			return false, "read-ops"
		}
	}
	return true, "selected"
}
func TestLR74Guard(t *testing.T) {
	corpus := assets74(t)
	fmt.Println("GUARD74\tfamily\tpolicy\tchosen\tbytes_rejected\tops_rejected\tencoded_v1_B\tpoint95_bytes\tpoint95_ops\tdouble_trial_ns")
	for _, opt := range []struct {
		name   string
		keep   func([]byte) bool
		use    bool
		strict bool
	}{
		{"stock", lzrcWorthTrying, false, false},
		{"cover8", coverGate74(8, 15), false, false},
		{"cover8-guard-bytes", coverGate74(8, 15), true, false},
		{"cover8-guard-ops", coverGate74(8, 15), true, true},
		{"predict-guard-bytes", sampledPredict74, true, false},
		{"predict-guard-ops", sampledPredict74, true, true},
	} {
		a, b := newPackCompressor(), newPackCompressor()
		a.native, b.native = true, true
		a.blockLog, b.blockLog = nativeBlockLog, nativeBlockLog
		a.lr74Rule, b.lr74Rule = lzrcWorthTrying, opt.keep
		var by = map[string][]example74{}
		var decision = map[string][4]int{}
		var timeBy = map[string]int64{}
		for _, x := range corpus {
			start := time.Now()
			x0, k0 := a.encode(x.b)
			x1, k1 := b.encode(x.b)
			q := decision[x.family]
			if opt.use {
				ok, why := guard74(x0, k0, x1, k1, len(x.b), opt.strict)
				switch why {
				case "selected":
					q[0]++
				case "read-bytes":
					q[1]++
				case "read-ops":
					q[2]++
				case "geometry":
					t.Fatal("guard geometry")
				}
				if !ok {
					x1, k1 = x0, k0
				}
			} else if len(x1) < len(x0) {
				q[0]++
			}
			decision[x.family] = q
			timeBy[x.family] += time.Since(start).Nanoseconds()
			by[x.family] = append(by[x.family], example74{raw: x, key: sha256.Sum256(x.b), enc: bytes.Clone(x1), k: k1})
		}
		var names []string
		for f := range by {
			names = append(names, f)
		}
		sort.Strings(names)
		for _, f := range names {
			w, _, _, p, s := pack74(t, by[f])
			q := decision[f]
			fmt.Printf("GUARD74\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", f, opt.name, q[0], q[1], q[2], w, p, s, timeBy[f])
		}
	}
}
