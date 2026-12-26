package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func TestSTNameMap1913(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type fixture struct {
		name string
		b    []byte
		size int64
		full bool
	}
	var fs []fixture
	dir := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4168/data"
	for _, name := range []string{"bert.safetensors", "llama.safetensors", "t5.safetensors", "deepseek-v3-797.safetensors", "deepseek-v3.1-tiny.safetensors"} {
		path := filepath.Join(dir, name)
		if name[0] == 'd' {
			path = filepath.Join("/tmp/zs-resume/studies/1872/data", name)
		}
		b, e := os.ReadFile(path)
		ok(e)
		fs = append(fs, fixture{name, b, int64(len(b)), true})
	}
	pre, e := os.ReadFile("/tmp/zs-resume/studies/1857/qwen-shard-prefix.bin")
	ok(e)
	h, e := os.ReadFile("/tmp/zs-resume/studies/1857/qwen-shard-header.json")
	ok(e)
	fs = append(fs, fixture{"qwen-real-header-only", append(pre, h...), 3999975056, false})
	check := func(f fixture) {
		a, e := repSTParse(bytes.NewReader(f.b), f.size, repSTOptions{AllowUnknownDType: true})
		b, e2 := altSTParse(bytes.NewReader(f.b), f.size, altSTOptions{AllowUnknownDType: true})
		if fmt.Sprint(e) != fmt.Sprint(e2) {
			t.Fatal(f.name, e, e2)
		}
		if e != nil {
			return
		}
		x, e := json.Marshal(a)
		ok(e)
		y, e := json.Marshal(b)
		ok(e)
		if !bytes.Equal(x, y) {
			t.Fatal("metadata map exact", f.name)
		}
		for i, v := range a.Tensors {
			at, aa := a.Lookup(v.Name)
			bt, bb := b.Lookup(v.Name)
			if !aa || !bb || at != &a.Tensors[i] || bt != &b.Tensors[i] {
				t.Fatal("lookup")
			}
		}
		if _, yes := b.Lookup("__metadata__"); yes {
			t.Fatal("metadata is not a tensor")
		}
		if f.full {
			aout, bout := sha256.New(), sha256.New()
			ok(a.Rebuild(aout, bytes.NewReader(f.b)))
			ok(b.Rebuild(bout, bytes.NewReader(f.b)))
			sum := sha256.Sum256(f.b)
			if !bytes.Equal(aout.Sum(nil), sum[:]) || !bytes.Equal(bout.Sum(nil), sum[:]) {
				t.Fatal("full file rebuild")
			}
		}
		t.Logf("source=%s tensors=%d header=%d exact=%x full=%t", f.name, len(a.Tensors), a.HeaderLen, sha256.Sum256(a.Header), f.full)
	}
	for _, f := range fs {
		check(f)
	}
	for _, j := range []string{`{"__metadata__":{"a":"b"},"__metadata__":{"x":"y"}}`, `{"a":{"dtype":"U8","shape":[0],"data_offsets":[0,0]},"a":{"dtype":"U8","shape":[0],"data_offsets":[0,0]}}`, `{"__metadata__":{"v":"x"},"a":{"dtype":"U8","shape":[0],"data_offsets":[0,0]}}`, `{"a":{"dtype":"U8","shape":[0],"data_offsets":[0,0]},"__metadata__":{"v":"x"}}`} {
		b := binary.LittleEndian.AppendUint64(nil, uint64(len(j)))
		b = append(b, j...)
		check(fixture{"synthetic header control", b, int64(len(b)), true})
	}
	cpu := func() int64 {
		var u syscall.Rusage
		_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
		return u.Utime.Nano() + u.Stime.Nano()
	}
	for _, f := range fs {
		for p := 0; p < 8; p++ {
			for arm := 0; arm < 2; arm++ {
				old := (p+arm)%2 == 0
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				c := cpu()
				start := time.Now()
				for k := 0; k < 10; k++ {
					if old {
						_, e := repSTParse(bytes.NewReader(f.b), f.size, repSTOptions{AllowUnknownDType: true})
						ok(e)
					} else {
						_, e := altSTParse(bytes.NewReader(f.b), f.size, altSTOptions{AllowUnknownDType: true})
						ok(e)
					}
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&z)
				t.Logf("source=%s pair=%d old=%t wall=%d cpu=%d alloc=%d", f.name, p, old, elapsed.Nanoseconds(), cpu()-c, z.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
