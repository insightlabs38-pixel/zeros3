package sourceproducer

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

func TestGoProducerLarge(t *testing.T) {
	root := os.Getenv("ZEROS3_PRODUCER79_GO_OUT")
	if root == "" {
		root = t.TempDir()
	}
	p, q := rand.NewPCG(79, 100), rand.NewPCG(79, 100)
	const size = 64 << 20
	r, e := WritePCG(filepath.Join(root, "go-large-64MiB"), p, size)
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	var b [8192]byte
	for range size / len(b) {
		for i := 0; i < len(b); i += 8 {
			binary.LittleEndian.PutUint64(b[i:], q.Uint64())
		}
		h.Write(b[:])
	}
	if hex.EncodeToString(h.Sum(nil)) != r.SHA256 || p.Uint64() != q.Uint64() {
		t.Fatal("stream digest/state differs")
	}
	t.Logf("exact independent streaming producer bytes=%d sha=%s", r.Bytes, r.SHA256)
}
