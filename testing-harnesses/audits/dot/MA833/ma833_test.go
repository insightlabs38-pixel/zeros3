package main

import (
	"bytes"
	"os"
	"testing"
)

func TestMA833GitLeafPackIDAndPayloadParity(t *testing.T) {
	for _, name := range []string{"git", "libarchive"} {
		t.Run(name, func(t *testing.T) {
			read := func(mode string) *repGTPack {
				b, e := os.ReadFile("testing-harnesses/z3/gitz3/testdata/" + name + "-" + mode + ".pack")
				mustOK(t, e)
				p, e := repGTParsePackAt(bytes.NewReader(b), int64(len(b)), repGTSHA1, repGTDefaultLimits())
				mustOK(t, e)
				s, e := p.Resolve()
				mustOK(t, e)
				if s.Full+s.Delta != 1024 || s.Delta < 700 {
					t.Fatal("unexpected fixture graph")
				}
				return p
			}
			ofs, ref := read("ofs"), read("ref")
			for i, a := range ofs.Entries {
				ri := ref.IndexOfID(a.ID)
				if ri < 0 || a.Type != ref.Entries[ri].Type || a.RSize != ref.Entries[ri].RSize {
					t.Fatalf("different resolved object %d", i)
				}
				if i%17 == 0 || i == len(ofs.Entries)-1 {
					x, e := ofs.Object(i, nil)
					mustOK(t, e)
					y, e := ref.Object(ri, nil)
					mustOK(t, e)
					if !bytes.Equal(x, y) || !bytes.Equal(a.ID, repGTObjectID(repGTSHA1, a.Type, x)) {
						t.Fatal("cached leaf affected later payload")
					}
				}
			}
		})
	}
}
func TestMA833ApplyIntoKeepsEmptySemantics(t *testing.T) {
	b, e := repGTApplyDelta(nil, []byte{0, 0}, 256)
	mustOK(t, e)
	if b == nil || len(b) != 0 {
		t.Fatal("empty target semantics changed")
	}
}
