package main

import (
	"bytes"
	"testing"
)

// Release fixtures include members smaller than a kilobyte. Clamp the
// independent readback oracle's intervals, not any engine limit.
func ma3142Readback(t *testing.T, l *authLab) {
	t.Helper()
	for key, want := range l.want {
		last := int64(len(want)) - 1
		if last < 0 {
			t.Fatalf("unexpected empty release fixture %q", key)
		}
		if actual := l.read(key, byteRange{0, last}); !bytes.Equal(actual, want) {
			t.Fatalf("whole release member differs: %q", key)
		}
		for _, candidate := range [][2]int64{{0, 4095}, {12345, 12345 + 65535}, {last / 3, last/3 + 1<<20}, {last - 999, last}} {
			begin, end := max(int64(0), candidate[0]), min(last, candidate[1])
			if begin > end {
				continue
			}
			if actual := l.read(key, byteRange{begin, end}); !bytes.Equal(actual, want[begin:end+1]) {
				t.Fatalf("release member %q differs at [%d,%d]", key, begin, end)
			}
		}
	}
}
