package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu1899() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3
}
func ordinary1899(recipe, body []byte, presize bool) ([]byte, error) {
	cmds, e := repSNUnmarshal(recipe, int64(len(body)), repSNLimits{})
	if e != nil {
		return nil, e
	}
	var out bytes.Buffer
	if presize {
		size := repSNuvLen(uint64(len(body)))
		for _, c := range cmds {
			switch c.Kind {
			case repSNLiteral:
				size += int(c.Len) + 1 + int(c.Form)
			case repSNCopy1:
				size += 2
			case repSNCopy2:
				size += 3
			case repSNCopy4:
				size += 5
			}
		}
		out.Grow(size)
	}
	if e = repSNReplay(&out, body, cmds); e != nil {
		return nil, e
	}
	return out.Bytes(), nil
}
func TestExactSnappyCookedReplay1899(t *testing.T) {
	root := "/tmp/zs-resume/studies/1894/data"
	raw, e := os.ReadFile(root + "/manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, Raw, Encoded, RawSHA, EncodedSHA string
		Mode                                   int
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	for _, r := range rows {
		b, e := os.ReadFile(filepath.Join(root, r.Raw))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != r.RawSHA {
			t.Fatal("input identity")
		}
		wire, e := os.ReadFile(filepath.Join(root, r.Encoded))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(wire)) != r.EncodedSHA {
			t.Fatal("external output identity")
		}
		body, cmds, e := repSNParse(wire, repSNLimits{})
		if e != nil || !bytes.Equal(body, b) {
			t.Fatal("original decode", e)
		}
		recipe := repSNMarshal(cmds)
		for _, p := range [][]byte{recipe, recipe[:max(0, len(recipe)-1)], append(bytes.Clone(recipe), 0)} {
			a, e0 := ordinary1899(p, body, false)
			c, e1 := replayCooked1899(p, body, repSNLimits{})
			if fmt.Sprint(e0) != fmt.Sprint(e1) || !bytes.Equal(a, c) {
				t.Fatalf("complete grammar/result mismatch %v %v", e0, e1)
			}
		}
		pos := 0
		for _, c := range cmds {
			if c.Kind != repSNLiteral {
				alter := bytes.Clone(body)
				alter[pos] ^= 1
				_, e0 := ordinary1899(recipe, alter, false)
				_, e1 := replayCooked1899(recipe, alter, repSNLimits{})
				if fmt.Sprint(e0) != fmt.Sprint(e1) {
					t.Fatal("copy proof mismatch")
				}
				break
			}
			pos += int(c.Len)
		}
		for pair := 0; pair < 6; pair++ {
			for j := 0; j < 3; j++ {
				mode := (j + pair) % 3
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				cp := cpu1899()
				for i := 0; i < 24; i++ {
					var got []byte
					var err error
					if mode < 2 {
						got, err = ordinary1899(recipe, body, mode == 1)
					} else {
						got, err = replayCooked1899(recipe, body, repSNLimits{})
					}
					if err != nil || !bytes.Equal(got, wire) {
						t.Fatal("actual complete wire", err)
					}
				}
				dt := cpu1899() - cp
				wall := time.Since(start)
				runtime.ReadMemStats(&z)
				t.Logf("case=%s:%d mode=%d pair=%d commands=%d cpu_ns=%d wall_ns=%d alloc=%d", r.Name, r.Mode, mode, pair, len(cmds), dt/24, wall.Nanoseconds()/24, (z.TotalAlloc-a.TotalAlloc)/24)
			}
		}
	}
}
