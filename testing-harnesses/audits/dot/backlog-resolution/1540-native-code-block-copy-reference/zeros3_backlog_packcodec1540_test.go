package main

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type packCode1540Case struct {
	name                  string
	raw, stock, code      []byte
	stockCodec, codeCodec byte
	sha                   [32]byte
	spotted               bool
}

func TestBacklogPackCodec1540(t *testing.T) {
	goroot := os.Getenv("ZEROS3_1540_GOROOT")
	names := []string{filepath.Join(goroot, "bin", "go"), filepath.Join(goroot, "bin", "gofmt"), filepath.Join(goroot, "pkg", "tool", "linux_amd64", "compile"), "/usr/bin/git", "/usr/bin/python3", "/usr/bin/ffmpeg"}
	if a := os.Getenv("ZEROS3_1540_ARM64"); a != "" {
		names = append(names, a)
	}
	var cases []packCode1540Case
	for _, name := range names {
		f, e := elf.Open(name)
		if e != nil {
			t.Log("optional absent/nonELF", name, e)
			continue
		}
		for _, section := range []string{".text", ".rodata"} {
			sec := f.Section(section)
			if sec == nil {
				continue
			}
			b, e := sec.Data()
			if e != nil {
				t.Fatal(e)
			}
			width := 64 << 10
			if len(b) < width {
				continue
			}
			count := 12
			if section == ".rodata" {
				count = 3
			}
			for i := 0; i < count; i++ {
				at := (len(b) - width) * i / max(1, count-1)
				raw := append([]byte(nil), b[at:at+width]...)
				p := packCode1540Case{name: fmt.Sprintf("%s:%v:%s:%d", filepath.Base(name), f.Machine, section, i), raw: raw, sha: sha256.Sum256(raw), spotted: mcSure(raw)}
				c := newPackCompressor()
				c.static, c.num, c.tab, c.code = true, true, true, true
				v, k := c.encodeAlone(raw)
				p.code, p.codeCodec = append([]byte(nil), v...), k
				c.code = false
				v, k = c.encodeAlone(raw)
				p.stock, p.stockCodec = append([]byte(nil), v...), k
				for _, r := range []struct {
					b []byte
					k byte
				}{{p.code, p.codeCodec}, {p.stock, p.stockCodec}} {
					got, e := decodePackPayload(r.k, r.b, uint32(len(raw)), p.sha, nil)
					if e != nil || !bytes.Equal(got, raw) {
						t.Fatal("exact actual native payload", p.name, r.k, e)
					}
				}
				cases = append(cases, p)
			}
		}
		f.Close()
	}
	if len(cases) < 36 {
		t.Fatal("missing real corpus", len(cases))
	}
	var chosen []packCode1540Case
	total, miss := 0, 0
	for _, p := range cases {
		t.Logf("packcodec1540 case=%s sure=%t code=%d stock=%d candidate_bytes=%d stock_bytes=%d", p.name, p.spotted, p.codeCodec, p.stockCodec, len(p.code), len(p.stock))
		if p.codeCodec == packCodecCode {
			chosen = append(chosen, p)
			total++
			if len(p.code) >= len(p.stock) {
				miss++
			}
		}
	}
	if total < 10 {
		t.Fatal("no real selected code records", total)
	}
	t.Logf("packcodec1540 selected=%d of=%d no_byte_advantage=%d", total, len(cases), miss)
	for _, x86 := range []bool{true, false} {
		var family []packCode1540Case
		for _, p := range chosen {
			if (p.code[0] == mcX86) == x86 {
				family = append(family, p)
			}
		}
		if len(family) < 12 {
			t.Fatal("missing real code family", x86, len(family))
		}
		census1540=struct{rows,oneTable,oneLiterals,literals,matches,matchBytes,copied,copiedBytes uint64}{}
		for _,p:=range family{dst:=make([]byte,len(p.raw));if !mcDecodeCensus1540(dst,p.code)||!bytes.Equal(dst,p.raw){t.Fatal("census exact",p.name)}}
		t.Logf("block1540 census x86=%t records=%d values=%+v",x86,len(family),census1540)
		for r := 0; r < 6; r++ {
			for arm := 0; arm < 2; arm++ {
				candidate := (r+arm)%2 == 0
				dst := make([]byte, 64<<10)
				var r0, r1 syscall.Rusage
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)
				if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r0); e != nil {
					t.Fatal(e)
				}
				start := time.Now()
				var check uint64
				for round := 0; round < 8; round++ {
					for _, p := range family {
						var ok bool
						if candidate {
							ok = mcDecodeCopy1540(dst, p.code)
						} else {
							ok = mcDecode(dst, p.code)
						}
						if !ok || sha256.Sum256(dst) != p.sha || !bytes.Equal(dst, p.raw) {
							t.Fatal("exact x86/ARM selected native bytes", candidate, p.name)
						}
						check += uint64(dst[(round*97)%len(dst)])
					}
				}
				runtime.ReadMemStats(&after)
				if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r1); e != nil {
					t.Fatal(e)
				}
				cpu := float64((r1.Utime.Sec+r1.Stime.Sec-r0.Utime.Sec-r0.Stime.Sec)*1000000+r1.Utime.Usec+r1.Stime.Usec-r0.Utime.Usec-r0.Stime.Usec) / 1000
				t.Logf("packcodec1540 x86=%t candidate=%t rep=%d records=%d cpu_ms=%.3f elapsed_ms=%.3f alloc=%d sum=%d", x86, candidate, r, len(family)*8, cpu, float64(time.Since(start).Nanoseconds())/1e6, after.TotalAlloc-before.TotalAlloc, check)
			}
		}
	}
}
