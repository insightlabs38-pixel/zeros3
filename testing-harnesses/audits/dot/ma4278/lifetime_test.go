package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestMA4278RequestLifetime(t *testing.T) {
	for _, family := range []string{"pythia", "olmo"} {
		t.Run(family, func(t *testing.T) {
			vs, header := ma4254Fixtures(t, os.Getenv("ZEROS3_MA4254_DIR"), family)
			raw := vs[1]
			root := filepath.Join(os.Getenv("ZEROS3_MA4254_STORES"), family)
			pin, e := os.ReadFile(root + ".record.sha256")
			mustOK(t, e)
			l := &authLab{t: t, dir: root, want: map[string][]byte{}}
			l.open()
			defer l.close()
			l.s.SetAuthorityCache(0)
			l.s.SetWindowCache(0)
			if ma4254Record(t, l.s, raw)+"\n" != string(pin) {
				t.Fatal("frozen record mismatch")
			}
			man := l.man(ma4254Key)
			calls, firstKeeps, nested := 0, 0, 0
			for _, bg := range []bool{false, true} {
				for i := range 32 {
					n := 512 << 10
					off := (i*109881 + header - 3) % (len(raw) - n + 1)
					rd, e := l.s.authOpenServedFor(man, [32]byte{}, byteRange{int64(off), int64(off + n - 1)}, bg)
					mustOK(t, e)
					p, ok := rd.(*primedReader)
					if !ok {
						t.Fatal("missing primed signed-shaped reader")
					}
					top, ok := p.rd.(*authObjReader)
					if !ok {
						t.Fatal("missing authentic body reader")
					}
					zn, ok := top.body.(*authZN7Body)
					if !ok {
						t.Fatal("missing numeric body")
					}
					if bg && zn.carryEnd != 0 || !bg && zn.carryEnd != int64(off+n) || len(zn.carry.data) > 256<<10 {
						t.Fatal("wrong range-bound carry")
					}
					if len(zn.carry.data) != 0 {
						if bg || zn.carryAt != int64(off+authReadPiece) {
							t.Fatal("invalid first pull carry")
						}
						firstKeeps++
					}
					top.ctx.pfwg.Wait()
					for _, body := range top.ctx.open {
						if child, ok := body.(*authZN7Body); ok && child != zn {
							nested++
							if child.carryEnd != 0 || len(child.carry.data) != 0 {
								t.Fatal("nested body carried readable suffix")
							}
						}
					}
					if i%4 == 0 {
						rd.close()
					} else {
						b, e := rd.next()
						mustOK(t, e)
						if !bytes.Equal(b, raw[off:off+authReadPiece]) {
							t.Fatal("first bytes")
						}
						b, e = rd.next()
						mustOK(t, e)
						if !bytes.Equal(b, raw[off+authReadPiece:off+n]) {
							t.Fatal("last bytes")
						}
						if len(zn.carry.data) != 0 || zn.carryAt != 0 {
							t.Fatal("final pull remembered an unused suffix")
						}
						if b, e = rd.next(); len(b) != 0 || e != io.EOF {
							t.Fatal("missing exact EOF", e)
						}
						rd.close()
					}
					if len(zn.carry.data) != 0 || zn.carryAt != 0 || zn.carryEnd != 0 {
						t.Fatal("closed body retained range")
					}
					calls++
				}
			}
			// Open the same real numeric record as a depth-two dependency,
			// even when the natural frozen trajectory uses ordinary bases.
			depCtx := l.s.newAuthBgCtx()
			dep, _, e := depCtx.body(sha256.Sum256(raw), int64(len(raw)), 2)
			mustOK(t, e)
			piece := make([]byte, 512<<10)
			gotN, e := dep.ReadAt(piece, int64(header))
			mustOK(t, e)
			depZN, ok := dep.(*authZN7Body)
			if !ok || gotN != len(piece) || !bytes.Equal(piece, raw[header:header+len(piece)]) ||
				depZN.carryEnd != 0 || len(depZN.carry.data) != 0 {
				t.Fatal("numeric dependency acquired a served suffix")
			}
			depCtx.close()
			whole, e := l.s.authOpenReader(man, byteRange{0, int64(len(raw) - 1)})
			mustOK(t, e)
			p := whole.(*primedReader)
			b := p.rd.(*authObjReader).body.(*authZN7Body)
			if len(b.carry.data) != 0 || b.carryEnd != 0 {
				t.Fatal("whole retained boundary carry")
			}
			var out bytes.Buffer
			for {
				f, e := whole.next()
				if e == io.EOF {
					break
				}
				mustOK(t, e)
				out.Write(f)
			}
			whole.close()
			if !bytes.Equal(out.Bytes(), raw) || firstKeeps < 16 {
				t.Fatal("whole bytes or nontrivial serving admission absent", firstKeeps)
			}
			t.Logf("MA4278 lifetime family=%s requests=%d first_eligible=%d observed_nested=%d", family, calls, firstKeeps, nested)
		})
	}
}
