package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestMA3037PayloadErrors(t *testing.T) {
	sum := [32]byte{1, 2, 3, 4}
	for i := range 5 {
		input := bytes.Repeat([]byte{21}, i)
		old := bundleReadFull(bytes.NewReader(input), make([]byte, 3), fmt.Sprintf("chunk %x payload", sum))
		got := readBundlePayload(bytes.NewReader(input), make([]byte, 3), sum)
		if fmt.Sprint(old) != fmt.Sprint(got) {
			t.Fatal(i, old, got)
		}
	}
	for _, e := range []error{bundleReadFull(testMA3037Closed{}, make([]byte, 3), "ignored"), readBundlePayload(testMA3037Closed{}, make([]byte, 3), sum)} {
		if e != io.ErrClosedPipe || strings.Contains(e.Error(), "truncated") {
			t.Fatal(e)
		}
	}
	t.Log("MA3037 exact payload error controls=7")
}

type testMA3037Closed struct{}

func (testMA3037Closed) Read(p []byte) (int, error) { return 0, io.ErrClosedPipe }
