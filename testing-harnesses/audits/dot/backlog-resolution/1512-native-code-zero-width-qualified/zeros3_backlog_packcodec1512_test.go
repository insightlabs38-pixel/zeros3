package main

import (
	"bytes"
	"crypto/sha256"
	"debug/elf"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"syscall"
	"testing"
	"time"
)

type packCode1512Case struct {
	name                  string
	raw, stock, code      []byte
	stockCodec, codeCodec byte
	sha                   [32]byte
	spotted               bool
}

func TestBacklogPackCodec1512(t *testing.T) {
	goroot := os.Getenv("ZEROS3_1512_GOROOT")
	names := []string{filepath.Join(goroot, "bin", "go"), filepath.Join(goroot, "bin", "gofmt"), filepath.Join(goroot, "pkg", "tool", "linux_amd64", "compile"), "/usr/bin/git", "/usr/bin/python3", "/usr/bin/ffmpeg"}
	if a := os.Getenv("ZEROS3_1512_ARM64"); a != "" {
		names = append(names, a)
	}
	var cases []packCode1512Case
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
				p := packCode1512Case{name: fmt.Sprintf("%s:%v:%s:%d", filepath.Base(name), f.Machine, section, i), raw: raw, sha: sha256.Sum256(raw), spotted: mcSure(raw)}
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
	var chosen []packCode1512Case
	total, miss := 0, 0
	for _, p := range cases {
		t.Logf("packcodec1512 case=%s sure=%t code=%d stock=%d candidate_bytes=%d stock_bytes=%d", p.name, p.spotted, p.codeCodec, p.stockCodec, len(p.code), len(p.stock))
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
	t.Logf("packcodec1512 selected=%d of=%d no_byte_advantage=%d", total, len(cases), miss)
	profile := os.Getenv("ZEROS3_1512_PROFILE")
	var profileFile *os.File
	if profile != "" {
		var e error
		profileFile, e = os.Create(os.Getenv("ZEROS3_1512_PROFILE_PATH"))
		if e != nil {
			t.Fatal(e)
		}
		if e = pprof.StartCPUProfile(profileFile); e != nil {
			t.Fatal(e)
		}
	}
	repLimit := 3
	if profile != "" {
		repLimit = 9
	}
	for rep := 0; rep < repLimit; rep++ {
		for arm := 0; arm < 2; arm++ {
			useCode := (arm+rep)%2 == 0
			if profile != "" && useCode != (profile == "code") {
				continue
			}
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			var r0, r1 syscall.Rusage
			if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r0); e != nil {
				t.Fatal(e)
			}
			start := time.Now()
			sum := int64(0)
			digest := uint64(0)
			dst := make([]byte, 64<<10)
			for round := 0; round < 32; round++ {
				for _, p := range chosen {
					b, k := p.stock, p.stockCodec
					if useCode {
						b, k = p.code, p.codeCodec
					}
					got, e := decodePackPayload(k, b, uint32(len(p.raw)), p.sha, dst)
					if e != nil || !bytes.Equal(got, p.raw) {
						t.Fatal("decode/flat SHA", p.name, e)
					}
					sum += int64(len(b))
					digest += uint64(got[(round*97)%len(got)])
				}
			}
			runtime.ReadMemStats(&after)
			if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r1); e != nil {
				t.Fatal(e)
			}
			cpu := float64((r1.Utime.Sec+r1.Stime.Sec-r0.Utime.Sec-r0.Stime.Sec)*1000000+r1.Utime.Usec+r1.Stime.Usec-r0.Utime.Usec-r0.Stime.Usec) / 1000
			t.Logf("packcodec1512 cpu arm_code=%t engine=%s rep=%d cpu_ms=%.3f", useCode, os.Getenv("ZEROS3_1512_ENGINE"), rep, cpu)
			t.Logf("packcodec1512 arm_code=%t rep=%d records=%d logical=%d stored=%d elapsed_ms=%.3f alloc=%d sum=%d", useCode, rep, len(chosen)*32, int64(len(chosen))*32*(64<<10), sum, float64(time.Since(start).Nanoseconds())/1e6, after.TotalAlloc-before.TotalAlloc, digest)
		}
	}
	if profileFile != nil {
		pprof.StopCPUProfile()
		if e := profileFile.Close(); e != nil {
			t.Fatal(e)
		}
	}
}
