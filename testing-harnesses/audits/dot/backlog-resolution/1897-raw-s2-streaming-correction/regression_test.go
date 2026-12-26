package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu1897() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3
}
func deflate1897(b []byte) int {
	var z bytes.Buffer
	w, e := flate.NewWriter(&z, 9)
	if e != nil {
		panic(e)
	}
	w.Write(b)
	w.Close()
	return min(len(b), z.Len())
}
func TestExactRawS2StreamingCorrection1897(t *testing.T) {
	root := "/tmp/zs-resume/studies/1894/data"
	raw, e := os.ReadFile(root + "/manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Raw, Encoded, RawSHA, EncodedSHA string
		N, Mode                                int
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	exact, explicit := 0, 0
	for _, r := range rows {
		b, e := os.ReadFile(filepath.Join(root, r.Raw))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != r.RawSHA {
			t.Fatal("raw identity")
		}
		wire, e := os.ReadFile(filepath.Join(root, r.Encoded))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(wire)) != r.EncodedSHA {
			t.Fatal("S2 identity")
		}
		body, real, e := repSNParse(wire, repSNLimits{})
		if e != nil || !bytes.Equal(body, b) {
			t.Fatal("exact S2 decode", e)
		}
		known := false
		for _, fn := range []func([]byte) []byte{repSNEncodeRef, repSNEncodeCPP, repSNEncodeCPP15, repSNEncodeCPPCRC(15)} {
			_, m := repSNMatchFragments(body, wire, fn)
			known = known || m
		}
		if known {
			exact++
			continue
		}
		explicit++
		guess, e := lr57CommandsOnly(repSNEncodeFragments(body, repSNEncodeCPP15), repSNLimits{})
		if e != nil {
			t.Fatal(e)
		}
		fix, hits := lr57CorrectEncode(real, guess, 4)
		row := repSNMarshal(real)
		exp, e := streamCorrection1895(fix, body)
		if e != nil || !reflect.DeepEqual(exp, real) {
			t.Fatal("exact stream", e)
		}
		t.Logf("source=%s mode=%d bytes=%d trueCmds=%d matched=%d row=%d corrected=%d deflateRow=%d deflateCorrection=%d", r.Name, r.Mode, len(body), len(real), hits, len(row), len(fix), deflate1897(row), deflate1897(fix))
		for pair := 0; pair < 6; pair++ {
			for j := 0; j < 3; j++ {
				mode := (pair + j) % 3
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				cp := cpu1897()
				for i := 0; i < 12; i++ {
					var cmds []repSNCmd
					if mode == 0 {
						cmds, e = repSNUnmarshal(row, int64(len(body)), repSNLimits{})
					} else if mode == 1 {
						var gg []repSNCmd
						gg, e = lr57CommandsOnly(repSNEncodeFragments(body, repSNEncodeCPP15), repSNLimits{})
						if e == nil {
							cmds, e = lr57CorrectDecodeMode(fix, gg, len(body), true)
						}
					} else {
						cmds, e = streamCorrection1895(fix, body)
					}
					if e != nil {
						t.Fatal(e)
					}
					var o bytes.Buffer
					if e = repSNReplay(&o, body, cmds); e != nil || !bytes.Equal(o.Bytes(), wire) {
						t.Fatal("exact correction replay", e)
					}
				}
				dt := cpu1897() - cp
				wall := time.Since(start)
				runtime.ReadMemStats(&z)
				t.Logf("case=%s:%d arm=%d pair=%d cpu_ns=%d wall_ns=%d alloc=%d", r.Name, r.Mode, mode, pair, dt/12, wall.Nanoseconds()/12, (z.TotalAlloc-a.TotalAlloc)/12)
			}
		}
	}
	t.Logf("actual producer blocks=%d incumbent_known=%d explicit=%d", len(rows), exact, explicit)
}
