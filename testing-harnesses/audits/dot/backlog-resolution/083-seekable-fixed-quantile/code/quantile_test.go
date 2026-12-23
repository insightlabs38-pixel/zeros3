package quantile

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestQuantile83(t *testing.T) {
	b, e := os.ReadFile("inputs.bin")
	if e != nil {
		t.Fatal(e)
	}
	want, e := os.ReadFile("expected.sha256")
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	var v [4]byte
	at := time.Now()
	for i := 0; i < len(b); i += 8 {
		u := binary.LittleEndian.Uint64(b[i:])
		q := NormalQ24(u)
		if q != -NormalQ24(Mask53-u) {
			t.Fatal("symmetry")
		}
		binary.LittleEndian.PutUint32(v[:], uint32(q))
		h.Write(v[:])
	}
	got := hex.EncodeToString(h.Sum(nil))
	if got != strings.TrimSpace(string(want)) {
		t.Fatal("cross-language q24 differs", got)
	}
	t.Logf("targeted=%d SHA256=%s two-symmetry calls wall=%s", len(b)/8, got, time.Since(at))
	h.Reset()
	at = time.Now()
	for i := uint64(0); i < 1_000_000; i++ {
		binary.LittleEndian.PutUint32(v[:], uint32(CounterQ24(i, 831)))
		h.Write(v[:])
	}
	got = hex.EncodeToString(h.Sum(nil))
	want, e = os.ReadFile("counter.sha256")
	if e != nil || got != strings.TrimSpace(string(want)) {
		t.Fatal("counter cross-language differs", got, e)
	}
	t.Logf("counter=1000000 SHA256=%s wall=%s", got, time.Since(at))
}

func TestQuantile83Seek(t *testing.T) {
	b, e := os.ReadFile("seek.tsv")
	if e != nil {
		t.Fatal(e)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		fields := strings.Fields(line)
		i, e := strconv.ParseUint(fields[0], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		seed, e := strconv.ParseUint(fields[1], 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		want, e := strconv.ParseInt(fields[2], 10, 32)
		if e != nil || CounterQ24(i, seed) != int32(want) {
			t.Fatal("direct seek differs", line, e)
		}
	}
	t.Log("72 independent full-range counter and wraparound offsets exact")
}
