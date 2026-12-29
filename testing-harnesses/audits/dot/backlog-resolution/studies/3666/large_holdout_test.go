package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"testing"
)

func TestParquetEncodingNative3666(t *testing.T) {
	for _, name := range []string{"3640/out/medium.json", "3665/out/mixed.json"} {
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + name)
		if e != nil {
			t.Fatal(e)
		}
		var rows []struct{ Name, Path string }
		if e = json.Unmarshal(b, &rows); e != nil {
			t.Fatal(e)
		}
		// One actual ordinary and two actual dictionary/mixed producers.
		for _, p := range rows[:1+len(rows)/3] {
			t.Run(p.Name, func(t *testing.T) {
				raw, e := os.ReadFile(p.Path)
				if e != nil {
					t.Fatal(e)
				}
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				builder := s.newRepBuilder(int64(len(raw)), nil, nil)
				defer builder.close()
				rep, e := builder.encodeStructured(bytes.NewReader(raw), int64(len(raw)), repKindParquet)
				if e != nil {
					t.Fatal(e)
				}
				id, e := builder.finishRep(rep)
				if e != nil {
					t.Fatal(e)
				}
				if e = builder.flush(); e != nil {
					t.Fatal(e)
				}
				if e = builder.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
					t.Fatal(e)
				}
				call, e := builder.env.open(id)
				if e != nil {
					t.Fatal(e)
				}
				for _, off := range []int64{0, int64(len(raw) / 2), int64(len(raw) - 4096)} {
					var out bytes.Buffer
					_, e = repSCParquetRangeTo(call, &out, off, 4096)
					if e != nil || !bytes.Equal(out.Bytes(), raw[off:off+4096]) {
						t.Fatal("range mismatch", e)
					}
				}
				t.Logf("actual native structured exact full proof and three physical ranges, recipe %d", len(rep.Recipe))
			})
		}
	}
}
