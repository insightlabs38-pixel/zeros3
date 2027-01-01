package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestAvroActualManifestCodecs5214(t *testing.T) {
	r := os.Getenv("ZS_ROOT5214")
	b, e := os.ReadFile(filepath.Join(r, "studies/5214/out/oracle.json"))
	if e != nil {
		t.Fatal(e)
	}
	// Separate struct fields with explicit JSON tags for snake_case receipts.
	var w []struct {
		Path, Codec, Digest, SHA256 string
		Rows, Bytes                 int64
		DecodedBytes                int64 `json:"decoded_bytes"`
	}
	if e = json.Unmarshal(b, &w); e != nil || len(w) == 0 {
		t.Fatal(e)
	}
	seen := map[string]int{}
	counts := map[string]int64{}
	for _, x := range w {
		p := filepath.Join(r, "fixtures/iceberg5214", filepath.FromSlash(x.Path))
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(b)
		if int64(len(b)) != x.Bytes || hex.EncodeToString(h[:]) != x.SHA256 {
			t.Fatal("fixture exact", x.Path)
		}
		f, e := bergAvroOpen(b)
		if e != nil || f.codec != x.Codec {
			t.Fatal("external codec", x.Path, e)
		}
		hash := sha256.New()
		var n, size int64
		var lenbuf [8]byte
		e = f.each(nil, func(row *bergAvroRecord) error {
			p := row.join()
			binary.LittleEndian.PutUint64(lenbuf[:], uint64(len(p)))
			hash.Write(lenbuf[:])
			hash.Write(p)
			size += int64(len(p))
			n++
			return nil
		})
		if e != nil || n != x.Rows || size != x.DecodedBytes || hex.EncodeToString(hash.Sum(nil)) != x.Digest {
			t.Fatalf("%s codec=%s rows=%d bytes=%d digest=%x error=%v expected=%+v", x.Path, x.Codec, n, size, hash.Sum(nil), e, x)
		}
		seen[x.Codec]++
		counts[x.Codec] += n
	}
	for _, c := range []string{"null", "snappy", "zstandard"} {
		if seen[c] == 0 || counts[c] == 0 || seen[c] != seen["null"] || counts[c] != counts["null"] {
			t.Fatal("codec coverage", seen, counts)
		}
		t.Logf("actual external %s files=%d rows=%d complete decoded record digest exact", c, seen[c], counts[c])
	}
}
