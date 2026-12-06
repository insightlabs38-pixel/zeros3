package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Set only by this single-process research harness. Production code is not modified.
var lr60Observe func(group, stream, n int)

func TestLR60Capture(t *testing.T) {
	root := os.Getenv("LR60_CORPUS")
	if root == "" {
		t.Skip("set LR60_CORPUS")
	}
	for _, path := range ma100Files(t) {
		name := filepath.Base(path)
		data, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		dest := filepath.Join(root, name)
		if e := os.MkdirAll(dest, 0700); e != nil {
			t.Fatal(e)
		}
		r := bytes.NewReader(data)
		var sizes [8][]int
		var groups [][]byte
		refSum := 0
		lr60Observe = func(i, stream, n int) {
			if i != len(groups) || stream < 0 || stream >= len(sizes) || n < 0 {
				t.Fatal("observed group geometry", i, stream, n)
			}
			sizes[stream] = append(sizes[stream], n)
			refSum++
		}
		defer func() { lr60Observe = nil }()
		cut := func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }
		emit := func(c []byte) error {
			group := len(groups)
			groups = append(groups, bytes.Clone(c))
			n := repCLNumStreams
			if strings.HasSuffix(name, ".dex") {
				n = repDXnumStream
			}
			_, s, e := repIXSplitComp(c, n)
			if e != nil {
				return e
			}
			var tape []byte
			tape = binary.AppendUvarint(tape, uint64(n))
			for j := 0; j < n; j++ {
				tape = binary.AppendUvarint(tape, uint64(len(sizes[j])))
				seen := 0
				for _, z := range sizes[j] {
					seen += z
					tape = binary.AppendUvarint(tape, uint64(z))
				}
				if seen != len(s[j]) {
					return fmt.Errorf("stream %d lengths sum %d not %d", j, seen, len(s[j]))
				}
				sizes[j] = sizes[j][:0]
			}
			if e := os.WriteFile(filepath.Join(dest, fmt.Sprintf("%06d.comp", group)), c, 0600); e != nil {
				return e
			}
			return os.WriteFile(filepath.Join(dest, fmt.Sprintf("%06d.tape", group)), tape, 0600)
		}
		var meta []byte
		if strings.HasSuffix(name, ".dex") {
			f, e := repDXParse(r, int64(len(data)), repDXLimits{})
			if e != nil {
				t.Fatal(e)
			}
			f2, e := repDXEncodeAt(f, r, repDXStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: cut, Emit: emit})
			if e != nil {
				t.Fatal(e)
			}
			meta = f2.Meta
		} else {
			f, e := repCLParse(r, int64(len(data)), repCLLimits{})
			if e != nil {
				t.Fatal(e)
			}
			f2, e := repCLEncodeAt(f, r, repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: cut, Emit: emit})
			if e != nil {
				t.Fatal(e)
			}
			meta = f2.Meta
		}
		lr60Observe = nil
		out, e := ma100Decode(name, meta, groups)
		if e != nil || !bytes.Equal(out, data) {
			t.Fatal("exact reconstructed source", name, e)
		}
		if e := os.WriteFile(filepath.Join(dest, "meta.bin"), meta, 0600); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(dest, "source.sha"), []byte(fmt.Sprintf("%x\n", sha256.Sum256(data))), 0600); e != nil {
			t.Fatal(e)
		}
		all := sha256.New()
		bytesTotal := 0
		for _, b := range groups {
			d := sha256.Sum256(b)
			all.Write(d[:])
			bytesTotal += len(b)
		}
		t.Logf("capture\t%s\t%d\t%d\t%d\t%d\t%x\t%x\t%x", name, len(data), len(groups), refSum, bytesTotal, sha256.Sum256(data), sha256.Sum256(meta), all.Sum(nil))
	}
}
