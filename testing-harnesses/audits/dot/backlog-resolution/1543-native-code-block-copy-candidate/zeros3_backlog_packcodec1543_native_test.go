package main

import (
	"bytes"
	"debug/elf"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestBacklogPackCode1543Native(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	inputs := map[string][]byte{}
	for _, name := range []string{"go", "gofmt", "compile"} {
		path := filepath.Join(os.Getenv("ZEROS3_1543_GOROOT"), "bin", name)
		if name == "compile" {
			path = filepath.Join(os.Getenv("ZEROS3_1543_GOROOT"), "pkg", "tool", "linux_amd64", name)
		}
		f, e := elf.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		sec := f.Section(".text")
		if sec == nil {
			t.Fatal("missing executable section")
		}
		b, e := sec.Data()
		f.Close()
		if e != nil || len(b) < 512<<10 {
			t.Fatal(e, len(b))
		}
		at := (len(b) - (512 << 10)) / 3
		data := append([]byte(nil), b[at:at+(512<<10)]...)
		inputs[name] = data
		if _, e = s.PutObject("b", name, data, "", nil); e != nil {
			t.Fatal(e)
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = repackStore(dir, repackOptions{Compress: true, Recompress: true, TargetBytes: 64 << 20, MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit}); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	n := 0
	st := s.packSnap()
	for sum, loc := range st.primaries() {
		if loc.codec == packCodecCode {
			p, e := s.casRead(*sum)
			if e != nil || len(p) != int(loc.logical) {
				t.Fatal("actual verified native code record", e)
			}
			n++
		}
	}
	if n == 0 {
		t.Fatal("no native code records selected")
	}
	var wg sync.WaitGroup
	for worker := 0; worker < 6; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 4; i++ {
				for k, p := range inputs {
					_, b, e := s.GetObject("b", k)
					if e != nil || !bytes.Equal(b, p) {
						t.Errorf("exact native reopened %s: %v", k, e)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep", e, v.Issues)
	}
	t.Log(fmt.Sprintf("%d actual selected code17 records, exact real original bodies and concurrent reads after native repack/reopen/deep", n))
}
