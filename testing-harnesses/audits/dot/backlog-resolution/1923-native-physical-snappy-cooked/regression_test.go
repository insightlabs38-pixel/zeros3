package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativePhysicalSnappyCooked1923(t *testing.T) {
	root := "/tmp/zs-resume/studies/1895/data"
	raw, e := os.ReadFile(root + "/manifest.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name, SHA256 string
		Bytes        int
	}
	if e = json.Unmarshal(raw, &rows); e != nil {
		t.Fatal(e)
	}
	lim := repStructuredParquetLimits()
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(root, r.Name))
			if e != nil || len(b) != r.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
				t.Fatal("actual source identity")
			}
			src := bytes.NewReader(b)
			f, e := repPQOpen(src, int64(len(b)), lim)
			if e != nil {
				t.Fatal(e)
			}
			var pages, explicit, eligible int
			var checkedError bool
			for ri := range f.RowGroups {
				for ci := range f.RowGroups[ri].Chunks {
					c := &f.RowGroups[ri].Chunks[ci]
					if c.Codec != repPQCodecSnappy {
						continue
					}
					e = f.Pages(src, c, func(p *repPQPage, _ []byte) error {
						wire, e := repPQReadPayload(src, p)
						if e != nil {
							return e
						}
						if p.Type == repPQPageDataV2 {
							if !p.IsComp {
								return nil
							}
							n := int(p.RepLen + p.DefLen)
							if n < 0 || n > len(wire) {
								return fmt.Errorf("levels")
							}
							wire = wire[n:]
						}
						body, _, e := repSNParse(wire, repSNLimits{})
						if e != nil {
							return e
						}
						pages++
						cp := repPQNewCompressor(repPQCodecSnappy, lim)
						got, cr, e := cp.Analyze(wire, int64(len(body)))
						if e != nil || !bytes.Equal(got, body) {
							return fmt.Errorf("native source %v", e)
						}
						if cr.ID != repPQCompSnapCmds {
							return nil
						}
						explicit++
						v, e := cp.Replay(cr, body)
						if e != nil || !bytes.Equal(v, wire) {
							return fmt.Errorf("exact cooked replay %v", e)
						}
						old, oe := stockPQExplicit1923(cp, cr, body)
						if oe != nil || !bytes.Equal(v, old) {
							return fmt.Errorf("original native replay differs %v", oe)
						}
						if len(cr.Cmds) >= 8<<10 {
							eligible++
							if !checkedError {
								checkedError = true
								broken := cr
								broken.Cmds = cr.Cmds[:len(cr.Cmds)-1]
								_, a := stockPQExplicit1923(cp, broken, body)
								_, b := cp.Replay(broken, body)
								if a == nil || fmt.Sprint(a) != fmt.Sprint(b) {
									return fmt.Errorf("grammar failure differs %v/%v", a, b)
								}
								cmds, e := repSNUnmarshal(cr.Cmds, int64(len(body)), repSNLimits{MaxDecoded: lim.MaxPage})
								if e != nil {
									return e
								}
								pos := 0
								for _, cmd := range cmds {
									if cmd.Kind != repSNLiteral {
										changed := bytes.Clone(body)
										changed[pos] ^= 1
										_, a := stockPQExplicit1923(cp, cr, changed)
										_, b := cp.Replay(cr, changed)
										if a == nil || fmt.Sprint(a) != fmt.Sprint(b) {
											return fmt.Errorf("child proof differs %v/%v", a, b)
										}
										_, a = stockPQExplicit1923(cp, broken, changed)
										_, b = cp.Replay(broken, changed)
										if a == nil || fmt.Sprint(a) != fmt.Sprint(b) {
											return fmt.Errorf("combined grammar precedence differs %v/%v", a, b)
										}
										break
									}
									pos += int(cmd.Len)
								}
							}
						}
						return nil
					})
					if e != nil {
						t.Fatal(e)
					}
				}
			}
			comps := map[repPQID][]byte{}
			recipe, _, _, e := repPQEncode(src, int64(len(b)), repPQOptions{Limits: lim}, func(_ string, id repPQID, v []byte) error { comps[id] = bytes.Clone(v); return nil })
			if e != nil {
				t.Fatal(e)
			}
			var whole bytes.Buffer
			get := func(id repPQID) ([]byte, error) {
				v, yes := comps[id]
				if !yes {
					return nil, fmt.Errorf("missing native component")
				}
				return v, nil
			}
			if e = repPQDecode(&whole, recipe, get, lim); e != nil || !bytes.Equal(whole.Bytes(), b) {
				t.Fatal("native whole file", e)
			}
			for _, off := range []int{7, len(b) / 2, len(b) - 1} {
				whole.Reset()
				n := min(4096, len(b)-off)
				if _, e = repPQDecodeRange(&whole, recipe, get, int64(off), int64(n), lim); e != nil || !bytes.Equal(whole.Bytes(), b[off:off+n]) {
					t.Fatal("native range", e)
				}
			}
			t.Logf("physical=%s pages=%d explicit=%d eligible=%d exact whole and ranges, grammar and child checks=%t", r.Name, pages, explicit, eligible, checkedError)
		})
	}
}
