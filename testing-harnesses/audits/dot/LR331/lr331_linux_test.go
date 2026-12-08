package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLR331RetentionClasses(t *testing.T) {
	dir := os.Getenv("LR331_INPUT")
	if dir == "" {
		t.Skip("no scoped corpus")
	}
	type row struct {
		Component string
		Roots     []int
	}
	type lane struct {
		Name   string
		Groups []row
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	must(e)
	var variants []lane
	must(json.Unmarshal(raw, &variants))
	survivorBytes, e := os.ReadFile(filepath.Join(dir, "survivors.txt"))
	must(e)
	live := map[int]bool{}
	for _, x := range strings.Fields(string(survivorBytes)) {
		n, e := strconv.Atoi(x)
		must(e)
		live[n] = true
	}
	if len(live) == 0 {
		t.Fatal("empty retention witness")
	}

	code := func(b, d []byte) int {
		if len(b) == 0 {
			return 0
		}
		z := xdLZRCPayload(b, d, 1<<30)
		if z == nil || len(z) > len(b)+4 {
			return len(b) + 4
		}
		dec, e := xdLZRCDecode(z, d, int64(len(b)))
		must(e)
		if !bytes.Equal(dec, b) {
			t.Fatal("native decoded bytes differ")
		}
		return len(z)
	}
	for _, v := range variants {
		var logical, rootCount, total, shared, maxDecoded, maxEncoded, coldWorst, survivors, survivorShared int
		var seen = map[int]bool{}
		began := time.Now()
		for _, g := range v.Groups {
			d, e := os.ReadFile(filepath.Join(dir, g.Component))
			must(e)
			dc := code(d, nil)
			used, keep := false, false
			for _, i := range g.Roots {
				if seen[i] {
					t.Fatal("duplicate root in layout")
				}
				seen[i] = true
				b, e := os.ReadFile(filepath.Join(dir, "roots", strconv.Itoa(i)))
				must(e)
				own, primed := code(b, nil), code(b, d)
				usedHere := len(d) > 0 && primed+12 < own
				out := own
				if usedHere {
					out = primed + 12
					used = true
					keep = keep || live[i]
					maxDecoded = max(maxDecoded, len(d))
					maxEncoded = max(maxEncoded, dc)
					coldWorst = max(coldWorst, out+dc)
				}
				if !usedHere {
					coldWorst = max(coldWorst, out)
				}
				if live[i] {
					survivors += out
				}
				total += out
				logical += len(b)
				rootCount++
			}
			if used {
				shared += dc + 64
			}
			if keep {
				survivorShared += dc + 64
			}
		}
		if rootCount < 20 {
			t.Fatal("insufficient roots")
		}
		t.Logf("LR331 lane=%s roots=%d logical=%d full=%d shared=%d maxDecoded=%d maxEncoded=%d coldWorst=%d survivor=%d survivorShared=%d encodeNS=%d exact=true", v.Name, rootCount, logical, total+shared, shared, maxDecoded, maxEncoded, coldWorst, survivors+survivorShared, survivorShared, time.Since(began).Nanoseconds())
	}
}
