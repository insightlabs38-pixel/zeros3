package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma132NameLegacy(root, key, digest string) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%s\x00%s\x00%d", root, key, digest, remotePageBytes)))
	return hex.EncodeToString(h[:16]) + ".rpc"
}
func TestMA132Identity(t *testing.T) {
	for i := 0; i < 8192; i++ {
		root := "https://fixtures.test/a/δ" + strings.Repeat("p", i%560)
		key := fmt.Sprintf("bundle/路%08d", i)
		digest := fmt.Sprintf("%064x", i)
		if got, want := remoteDiskName(root, key, digest), ma132NameLegacy(root, key, digest); got != want {
			t.Fatal(i, got, want)
		}
	}
}
func TestMA132Slots(t *testing.T) {
	dir := t.TempDir()
	stats := &remoteStats{}
	c := openRemoteDiskCache(dir, 64<<20, stats)
	if c == nil {
		t.Fatal("cache unavailable")
	}
	name := remoteDiskName("fixture", "bundle", "identity")
	page := int(remotePageBytes)
	for i, size := range []int{page, page - 37, 1, page} {
		data := bytes.Repeat([]byte{byte(17 + i)}, size)
		c.put(name, int64(i), data)
		got, ok := c.get(name, int64(i), size)
		if !ok || !bytes.Equal(got, data) || cap(got) != len(got) {
			t.Fatal(i, "read or ownership", ok)
		}
		if i == 1 {
			data[0] = 4
			same, ok := c.get(name, int64(i), size)
			if !ok || same[0] != 18 {
				t.Fatal("stored payload unexpectedly changed")
			}
		}
	}
	c.close()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 4*(page+8) {
		t.Fatal("slot geometry", len(b))
	}
	fresh := openRemoteDiskCache(dir, 64<<20, stats)
	defer fresh.close()
	for i, size := range []int{page, page - 37, 1, page} {
		got, ok := fresh.get(name, int64(i), size)
		if !ok || !bytes.Equal(got, bytes.Repeat([]byte{byte(17 + i)}, size)) {
			t.Fatal("reopen", i, ok)
		}
	}
	if _, ok := fresh.get(name, 12, page); ok {
		t.Fatal("miss returned data")
	}
}

var sinkName132 string
var sinkPage132 []byte

func BenchmarkMA132Disk(b *testing.B) {
	for _, path := range []string{"put", "get", "miss", "name-short", "name-long"} {
		b.Run(path, func(b *testing.B) {
			var c *remoteDiskCache
			size := int(remotePageBytes)
			name := remoteDiskName("fixture", "bundle", "identity")
			data := bytes.Repeat([]byte{33}, size)
			more := strings.Repeat("p", map[bool]int{false: 24, true: 750}[path == "name-long"])
			if !strings.HasPrefix(path, "name") {
				c = openRemoteDiskCache(b.TempDir(), 64<<20, &remoteStats{})
				defer c.close()
				for i := range 64 {
					c.put(name, int64(i), data)
				}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				idx := int64(i & 63)
				switch path {
				case "put":
					c.put(name, idx, data)
				case "get":
					sinkPage132, _ = c.get(name, idx, size)
				case "miss":
					sinkPage132, _ = c.get(name, idx+128, size)
				default:
					sinkName132 = remoteDiskName("https://fixtures.test/"+more, "bundle/k", name)
				}
			}
		})
	}
}
