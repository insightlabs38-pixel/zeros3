package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"errors"
	"os"
	"testing"
)

func TestBacklogNativeParquetCreditStore3732(t *testing.T) {
	for _, name := range []string{"3639/out/producers.json", "3665/out/mixed.json","3731/out/producer.json"} {
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + name)
		if e != nil {
			t.Fatal(e)
		}
		var rows []struct{ Name, Path, SHA string }
		if e = json.Unmarshal(b, &rows); e != nil {
			t.Fatal(e)
		}
		// All four independently verified wide inputs plus three dictionary/mixed controls.
		for _, p := range rows {
			t.Run(p.Name, func(t *testing.T) {
				raw, e := os.ReadFile(p.Path)
				if e != nil {
					t.Fatal(e)
				}
                if fmt.Sprintf("%x", sha256.Sum256(raw))!=p.SHA{t.Fatal("actual source digest")}
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				builder := s.newRepBuilder(int64(len(raw)), nil, nil)
				defer builder.close()
				rep, e := builder.encodeStructured(bytes.NewReader(raw), int64(len(raw)), repKindParquet)
                if p.Name=="cols256-rg8-mixed.parquet"{if e==nil||!errors.Is(e,errRepLimit){t.Fatal("unchanged native page budget",e)};t.Log("metadata accepted; native representation still refused page budget");return}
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
