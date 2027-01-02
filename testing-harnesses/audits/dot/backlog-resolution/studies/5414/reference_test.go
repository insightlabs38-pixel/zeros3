package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type page5414 struct {
	Family                    string
	Page, Offset, Size, Width int
	SHA256                    string
}
type tally5414 struct {
	pages, eligible, tries, admitted, wins, admitWins int
	base, oracle, selected, raw                       int64
	stockTime, propose, encode                        time.Duration
}

func TestBoundedShapeSelector5414(t *testing.T) {
	root := os.Getenv("ZS_ROOT5414")
	var enc nxEncoder
	stats := map[string]*tally5414{}
	for _, pair := range [][2]string{{"studies/5383/out/manifest.json", "/tmp/zs-frontier5383/pages.bin"}, {"studies/5414/out/manifest.json", "/tmp/zs-nx5414/holdout.bin"}} {
		b, e := os.ReadFile(filepath.Join(root, pair[0]))
		if e != nil {
			t.Fatal(e)
		}
		var m struct {
			PayloadSHA string     `json:"payload_sha"`
			Rows       []page5414 `json:"rows"`
		}
		if e = json.Unmarshal(b, &m); e != nil {
			t.Fatal(e)
		}
		data, e := os.ReadFile(pair[1])
		if e != nil {
			t.Fatal(e)
		}
		h := sha256.Sum256(data)
		if hex.EncodeToString(h[:]) != m.PayloadSHA {
			t.Fatal("payload identity")
		}
		for _, p := range m.Rows {
			raw := data[p.Offset : p.Offset+p.Size]
			h := sha256.Sum256(raw)
			if hex.EncodeToString(h[:]) != p.SHA256 {
				t.Fatal("page identity")
			}
			s := stats[p.Family]
			if s == nil {
				s = &tally5414{}
				stats[p.Family] = s
			}
			s.pages++
			s.raw += int64(len(raw))
			start := time.Now()
			stock, ok := enc.pick(raw, len(raw))
			base := len(raw)
			if ok {
				z := enc.encode(nil, raw, stock)
				o := make([]byte, len(raw))
				if !nxDecode(o, z) || !bytes.Equal(o, raw) {
					t.Fatal("stock exact")
				}
				base = min(base, len(z))
			}
			s.stockTime += time.Since(start)
			s.base += int64(base)
			best, selected := base, base
			if ok {
				var alternatives []nxShape
				start = time.Now()
				// Test alternate integer mapping for a two-byte native layout using the
				// same incumbent row search, not a corpus-specific row width.
				if stock.w == 2 && stock.pred != nxNone && (stock.mp != nxInt || stock.pred != nxGrad || stock.l != 1) {
					a := stock
					a.mp = nxInt
					a.dec = 0
					a.pred = nxLag
					a.l = 1
					a.m = 0
					enc.load(raw, &a)
					enc.remap(&a)
					r := enc.rows(enc.y, a)
					r.est /= float64(r.w)
					if r.m > 0 {
						alternatives = append(alternatives, r)
					}
				}
				// A natural aligned integer layout offered only for shifted four-byte
				// geometry or a bytewise model. No dependence on known input type.
				if stock.w == 1 || stock.w == 4 && stock.ph != 0 {
					a := nxShape{w: 4, g: 1, mp: nxInt, pred: nxNone}
					enc.load(raw, &a)
					enc.remap(&a)
					a.est = enc.spread(enc.y, &a) / 4
					alternatives = append(alternatives, a)
				}
				s.propose += time.Since(start)
				if len(alternatives) > 0 {
					s.eligible++
				}
				for _, a := range alternatives {
					s.tries++
					admit := a.est <= stock.est*1.10
					if admit {
						s.admitted++
					}
					start = time.Now()
					z := enc.encode(nil, raw, a)
					s.encode += time.Since(start)
					o := make([]byte, len(raw))
					if !nxDecode(o, z) || !bytes.Equal(o, raw) {
						t.Fatal("alternate exact", p.Family, p.Page, a)
					}
					if len(z) < best {
						best = len(z)
						s.wins++
					}
					if admit && len(z) < selected {
						selected = len(z)
						s.admitWins++
					}
				}
			}
			s.oracle += int64(best)
			s.selected += int64(selected)
		}
	}
	for fam, s := range stats {
		t.Logf("%s %s", fam, fmt.Sprintf("pages%d raw%d stock%d oracle%d admitted%d eligible%d trials%d admittedTrials%d oracleWins%d admittedWins%d stockTime%s proposalTime%s trialTime%s", s.pages, s.raw, s.base, s.oracle, s.selected, s.eligible, s.tries, s.admitted, s.wins, s.admitWins, s.stockTime, s.propose, s.encode))
	}
}
