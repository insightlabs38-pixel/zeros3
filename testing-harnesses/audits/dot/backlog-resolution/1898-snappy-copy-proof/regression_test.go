package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu1898() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestExactSnappyReplayCopyProof1898(t *testing.T) {
	root := "/tmp/zs-resume/studies/1894/data"
	b, e := os.ReadFile(root + "/manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Raw, Encoded, RawSHA, EncodedSHA string
		N, Mode                                int
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	fns := []func(io.Writer, []byte, []repSNCmd) error{repSNReplay, fastReplay1898}
	for _, r := range rows {
		raw, e := os.ReadFile(filepath.Join(root, r.Raw))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != r.RawSHA {
			t.Fatal("raw")
		}
		wire, e := os.ReadFile(filepath.Join(root, r.Encoded))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(wire)) != r.EncodedSHA {
			t.Fatal("wire")
		}
		got, cmds, e := repSNParse(wire, repSNLimits{})
		if e != nil || !bytes.Equal(got, raw) {
			t.Fatal("decode", e)
		}
		copyBytes := 0
		for _, c := range cmds {
			if c.Kind != repSNLiteral {
				copyBytes += int(c.Len)
			}
		}
		for _, fn := range fns {
			var o bytes.Buffer
			if e = fn(&o, raw, cmds); e != nil || !bytes.Equal(o.Bytes(), wire) {
				t.Fatal("replay identity", e)
			}
		}
		// Same validation failure and already written prefix on a local test-only altered child.
		if copyBytes > 0 {
			p := 0
			for _, c := range cmds {
				if c.Kind != repSNLiteral {
					changed := bytes.Clone(raw)
					changed[p] ^= 1
					var a, z bytes.Buffer
					e0 := fns[0](&a, changed, cmds)
					e1 := fns[1](&z, changed, cmds)
					if fmt.Sprint(e0) != fmt.Sprint(e1) || !bytes.Equal(a.Bytes(), z.Bytes()) {
						t.Fatal("validation failure mismatch")
					}
					break
				}
				p += int(c.Len)
			}
		}
		for _, mem := range []bool{false, true} {
			for pair := 0; pair < 6; pair++ {
				for j := 0; j < 2; j++ {
					mode := (pair + j) % 2
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					cp := cpu1898()
					for i := 0; i < 32; i++ {
						var out bytes.Buffer
						var w io.Writer = io.Discard
						if mem {
							w = &out
						}
						if e = fns[mode](w, raw, cmds); e != nil {
							t.Fatal(e)
						}
						if mem && !bytes.Equal(out.Bytes(), wire) {
							t.Fatal("timed exact wire")
						}
					}
					dt := cpu1898() - cp
					wall := time.Since(start)
					runtime.ReadMemStats(&z)
					t.Logf("case=%s:%d mem=%v mode=%d pair=%d copy=%d cpu_ns=%d wall_ns=%d alloc=%d", r.Name, r.Mode, mem, mode, pair, copyBytes, dt/32, wall.Nanoseconds()/32, (z.TotalAlloc-a.TotalAlloc)/32)
				}
			}
		}
	}
}
