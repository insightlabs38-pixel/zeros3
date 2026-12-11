package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestMA1520EntropyGateRealArtifactCensus(t *testing.T) {
	root := os.Getenv("MA1520_WORKSPACE")
	tools := filepath.Join(runtime.GOROOT(), "pkg", "tool", runtime.GOOS+"_"+runtime.GOARCH)
	files := []struct{ name, path string }{
		{"git-xz", filepath.Join(root, "ma1510/corpus/git-2.51.3.tar.xz")},
		{"ffmpeg-xz", filepath.Join(root, "ma1510/corpus/ffmpeg-7.1.6.tar.xz")},
		{"go-compiler", filepath.Join(tools, "compile")},
		{"go-linker", filepath.Join(tools, "link")},
		{"zeros3-test-binary", filepath.Join(root, "ma1509/tmp/src.test")},
	}
	defer func() { ma1518Mode = 0 }()
	for _, x := range files {
		f, e := os.Open(x.path)
		mustOK(t, e)
		st, e := f.Stat()
		mustOK(t, e)
		h := sha256.New()
		_, e = io.Copy(h, f)
		mustOK(t, e)
		sum := h.Sum(nil)
		size := st.Size()
		enc := newBlockCompressor(true, 16)
		enc.native = true
		buf := make([]byte, 1<<16)
		for _, align := range []int64{0, 8191} {
			total, gated, anchors, oracle, anchorWins, oracleWins := 0, 0, 0, 0, 0, 0
			saved := int64(0)
			for at := align; at+int64(len(buf)) <= size; at += int64(len(buf)) {
				_, e := f.ReadAt(buf, at)
				mustOK(t, e)
				total++
				if lzrcWorthTrying(buf) {
					continue
				}
				gated++
				anchor := ma1518RepeatAnchor(buf)
				if anchor {
					anchors++
				}
				inspected := anchor || gated%11 == 0
				if !inspected {
					continue
				}
				oracle++
				digest := sha256.Sum256(buf)
				ma1518Mode = 0
				base, _ := enc.encode(buf)
				old := len(base)
				ma1518Mode = 1
				candidate, codec := enc.encode(buf)
				out, e := decodePackPayloadD(codec, candidate, uint32(len(buf)), digest, nil, nil, true)
				if e != nil || !bytes.Equal(out, buf) {
					t.Fatal("oracle cannot roundtrip", x.name, at, e)
				}
				if len(candidate) < old {
					oracleWins++
					if anchor {
						anchorWins++
						saved += int64(old - len(candidate))
					}
				}
			}
			t.Logf("MA1520 exact input=%s sha=%x alignment=%d file=%d blocks=%d gated=%d anchors=%d inspected=%d anchor_wins=%d forced_wins=%d saved=%d",
				x.name, sum, align, size, total, gated, anchors, oracle, anchorWins, oracleWins, saved)
		}
		mustOK(t, f.Close())
	}
}
