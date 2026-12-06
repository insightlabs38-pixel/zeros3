package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func init() {
	if m := os.Getenv("MA106_MODE"); m != "" {
		ma106Mode = m
	}
}

type ma106Reader struct {
	r           *bytes.Reader
	trace       hash.Hash
	calls, stop int
}

var ma106ReadStop = errors.New("test: source temporarily unavailable")

func (r *ma106Reader) ReadAt(b []byte, off int64) (int, error) {
	var e [16]byte
	binary.LittleEndian.PutUint64(e[:], uint64(off))
	binary.LittleEndian.PutUint64(e[8:], uint64(len(b)))
	_, _ = r.trace.Write(e[:])
	r.calls++
	if r.calls == r.stop {
		return 0, ma106ReadStop
	}
	return r.r.ReadAt(b, off)
}

func TestMA106PackShape(t *testing.T) {
	for _, n := range []int{0, 1, 127, 128, 1024, 16383, 16384, 1048576} {
		b := bytes.Repeat([]byte{12, 34, 56, 78}, (n+7)/4)
		raw := b[3 : 3+n]
		for _, w := range []int{0, 1, 127, 128, 16384} {
			ss := [repDXnumStream][]byte{bytes.Repeat([]byte{9}, w), nil, []byte("test"), bytes.Repeat([]byte{43}, w/2)}
			trace := &ma106Reader{r: bytes.NewReader(b), trace: sha256.New()}
			got, e := repDXPackComponentAt(trace, 3, n, &ss)
			want := repIXPackComp(raw, ss[:])
			if e != nil || trace.calls != 1 || !bytes.Equal(want, got) {
				t.Fatalf("n%d w%d e%v", n, w, e)
			}
		}
	}
}

func TestMA106NativeSinkContract(t *testing.T) {
	stopErr := errors.New("test: emitted component could not be persisted")
	for _, f := range ma100Files(t) {
		if !strings.HasSuffix(f, ".dex") {
			continue
		}
		raw, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		d, e := repDXParse(bytes.NewReader(raw), int64(len(raw)), repDXLimits{})
		if e != nil {
			t.Fatal(e)
		}
		var full, fullReads int
		for _, lane := range []string{"whole", "emit-first", "emit-middle", "read-first", "read-middle", "read-last"} {
			start, drop := 0, 0
			switch lane {
			case "emit-first":
				drop = 1
			case "emit-middle":
				drop = max(1, full/2)
			case "read-first":
				start = 1
			case "read-middle":
				start = max(1, fullReads/2)
			case "read-last":
				start = fullReads
			}
			r := &ma106Reader{r: bytes.NewReader(raw), trace: sha256.New(), stop: start}
			hh := sha256.New()
			phases := sha256.New()
			var groups [][]byte
			var hs [][32]byte
			events := 0
			z, err := repDXEncodeAt(d, r, repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Observe: func(v string) { _, _ = phases.Write([]byte(v + "\n")) },
				Cut: func(src io.ReaderAt, secs []repIXSec) ([]int, error) { return repMCUnitCutAt(src, secs, 4096) },
				Emit: func(b []byte) error {
					events++
					if events == drop {
						return stopErr
					}
					groups = append(groups, b)
					hs = append(hs, sha256.Sum256(b))
					return nil
				}})
			for i, b := range groups {
				src := sha256.Sum256(b)
				if src != hs[i] {
					t.Fatalf("%s %s retained bytes changed at %d", f, lane, i)
				}
				_, _ = hh.Write(src[:])
			}
			if lane == "whole" {
				if err != nil || z == nil || events == 0 {
					t.Fatalf("%s valid encode failed %v", f, err)
				}
				full, fullReads = events, r.calls
			} else if drop > 0 {
				if !errors.Is(err, stopErr) || z != nil || events != drop {
					t.Fatalf("%s callback failure %v", f, err)
				}
			} else if err == nil || z != nil || r.calls < start {
				t.Fatalf("%s read termination %v", f, err)
			}
			t.Logf("emit106\t%s\t%s\t%d\t%d\t%x\t%x\t%x\t%v", filepath.Base(f), lane, events, r.calls, r.trace.Sum(nil), hh.Sum(nil), phases.Sum(nil), err)
		}
	}
}
