package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

var ma1384ByteClass = func() (out [256]bool) {
	for i := range out {
		out[i] = isUnreservedByte(byte(i))
	}
	return
}()

func ma1384Table(dst []byte, s string) []byte {
	for i := range len(s) {
		b := s[i]
		if ma1384ByteClass[b] {
			dst = append(dst, b)
		} else {
			dst = append(dst, '%', upperHexDigits[b>>4], upperHexDigits[b&15])
		}
	}
	return dst
}

func ma1384Runs(dst []byte, s string) []byte {
	last := 0
	for i := range len(s) {
		b := s[i]
		if ma1384ByteClass[b] {
			continue
		}
		if i > last {
			dst = append(dst, s[last:i]...)
		}
		dst = append(dst, '%', upperHexDigits[b>>4], upperHexDigits[b&15])
		last = i + 1
	}
	return append(dst, s[last:]...)
}

var ma1384Shapes = []struct {
	name  string
	value string
}{
	{"short", "src/http/folder/index.go"},
	{"long-clean", strings.Repeat("ABZ-_~09abc", 40)},
	{"long-tree", "tenant/" + strings.Repeat("owner/path/subdir/", 38) + "file.log"},
	{"mixed", "tenant/name with spaces/quick café + 日本.md"},
	{"mostly-escaped", strings.Repeat("日本&+% a", 50)},
	{"all-escaped", strings.Repeat("  +", 180)},
}

func TestMA1384ByteIdentity(t *testing.T) {
	alphabet := make([]byte, 256)
	for i := range alphabet {
		alphabet[i] = byte(i)
	}
	samples := []string{"", string(alphabet), string(bytes.Repeat(alphabet, 4))}
	for _, s := range ma1384Shapes {
		samples = append(samples, s.value)
	}
	for _, s := range samples {
		want := sigv4AppendEncoded([]byte("<Key>"), s)
		for i, fn := range []func([]byte, string) []byte{ma1384Table, ma1384Runs} {
			got := fn([]byte("<Key>"), s)
			if !bytes.Equal(want, got) {
				t.Fatal("output changed", i, fmt.Sprintf("%q", s)[:min(40, len(fmt.Sprintf("%q", s)))])
			}
		}
	}
}

var ma1384Sink []byte

func BenchmarkMA1384Append(b *testing.B) {
	for _, s := range ma1384Shapes {
		for _, v := range []struct {
			name string
			fn   func([]byte, string) []byte
		}{
			{"base", sigv4AppendEncoded[string]}, {"table", ma1384Table}, {"runs", ma1384Runs},
		} {
			b.Run(s.name+"/"+v.name, func(b *testing.B) {
				buf := make([]byte, 0, len(s.value)*3+32)
				b.SetBytes(int64(len(s.value)))
				b.ReportAllocs()
				for b.Loop() {
					ma1384Sink = v.fn(buf[:0], s.value)
				}
			})
		}
	}
}
