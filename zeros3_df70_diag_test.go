package main

import (
	"os"
	"testing"
)

func TestDF70Diag(t *testing.T) {
	if os.Getenv("ZEROS3_DF70_DIAG") == "" {
		t.Skip()
	}
	f := df70Fixture(t, "auth4m")
	for round := range 3 {
		for k, man := range f.mans {
			rd := f.s.openObjectReader(man, byteRange{0, man.TotalLength - 1})
			var ar *authObjReader
			if p, ok := rd.(*primedReader); ok {
				ar, _ = p.rd.(*authObjReader)
			}
			df70Drain(t, rd)
			if ar != nil && round == 2 {
				st := &ar.ctx.st
				t.Logf("%s pf=%v pieceReads %d bytes %d shared %d windows %d progs %d fetched %d", f.keys[k], ar.ctx.prefetch, st.pieceReads.Load(), st.pieceBytes.Load(), st.sharedHits.Load(), st.windows.Load(), st.progs.Load(), ar.ctx.fetched)
			}
		}
	}
}
