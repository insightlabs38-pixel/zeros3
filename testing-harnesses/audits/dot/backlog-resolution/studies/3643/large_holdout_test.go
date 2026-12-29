package main

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

func init() {
	nativeScratch3643 = func(t *testing.T, raw []byte) {
		must := func(e error) {
			t.Helper()
			if e != nil {
				t.Fatal(e)
			}
		}
		s, e := OpenStore(t.TempDir())
		must(e)
		defer s.Close()
		builder := s.newRepBuilder(int64(len(raw)), nil, nil)
		defer builder.close()
		rep, e := builder.encodeStructured(bytes.NewReader(raw), int64(len(raw)), repKindParquet)
		must(e)
		id, e := builder.finishRep(rep)
		must(e)
		must(builder.flush())
		must(builder.proof(id, int64(len(raw)), sha256.Sum256(raw)))
		call, e := builder.env.open(id)
		must(e)
		for _, off := range []int64{0, int64(len(raw) / 2), int64(len(raw) - 4096)} {
			var out bytes.Buffer
			_, e = repSCParquetRangeTo(call, &out, off, 4096)
			must(e)
			if !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
				t.Fatal("native exact range")
			}
		}
		t.Logf("actual native source proof/range exact %d bytes", len(raw))
	}
}
