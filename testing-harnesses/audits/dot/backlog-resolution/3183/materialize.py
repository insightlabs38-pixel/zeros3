from pathlib import Path
import sys,difflib
p=Path('studies/3183');s=Path(sys.argv[1]).read_text();new=s
def replace(a,b):
 global new
 assert new.count(a)==1,(a,new.count(a))
 new=new.replace(a,b)
replace('repPQEncByteStrSplt = 9','repPQEncByteStrSplt = 9\n repPQEncALP = 10')
replace('9: "BYTE_STREAM_SPLIT"}','9: "BYTE_STREAM_SPLIT", 10:"ALP"}')
replace('Hard bool\n}\n\n// Port source: zeros3-z3/parquetz3/meta.go', 'Hard bool\n alpResearch bool // explicit internal qualification only; default opaque\n}\n\n// Port source: zeros3-z3/parquetz3/meta.go')
replace('for _, e := range c.Encodings {\n\t\tif e != repPQEncRLE', 'for _, e := range c.Encodings {\n if e==repPQEncALP&&!a.Lim.alpResearch{return "ALP recipe research not enabled"}\n\t\tif e != repPQEncRLE')
replace('if !repPQencodingSupported(spec, p.Enc) {','if p.Enc==repPQEncALP&&!a.Lim.alpResearch || !repPQencodingSupported(spec, p.Enc) {')
replace('case repPQEncByteStrSplt:\n\t\treturn c.Phys != repPQTBoolean','case repPQEncALP:\n return c.MaxRep==0&&(c.Phys==repPQTFloat||c.Phys==repPQTDouble)\n case repPQEncByteStrSplt:\n\t\treturn c.Phys != repPQTBoolean')
replace('type repPQlayout struct {\n\tDelta', 'type repPQlayout struct {\n ALP []byte // exact ALP vector replay metadata\n\tDelta')
replace('l.ValExpl || len(l.Delta) > 0','l.ValExpl || len(l.Delta) > 0 || len(l.ALP)>0')
replace('case pg.Enc == repPQEncDeltaLenBA:\n\t\treturn repPQencodeDeltaLength', 'case pg.Enc==repPQEncALP:\n b,e:=alpReplayFromRecipe(lay.ALP,pc.vals.buf,c.width(),pc.present,repPQMaxPageValues,int(pg.Uncomp));return b,e==nil\n case pg.Enc == repPQEncDeltaLenBA:\n\t\treturn repPQencodeDeltaLength')
replace('case pg.Enc == repPQEncDeltaLenBA:\n\t\tpc.vals, lay.Delta, err =', 'case pg.Enc==repPQEncALP:\n if !lim.alpResearch||c.MaxRep!=0||(c.Phys!=repPQTFloat&&c.Phys!=repPQTDouble){return pc,lay,repPQunsupported("ALP research profile")}\n raw,recipe,e:=alpReplayRecipe(values,c.width(),pc.present,repPQMaxPageValues,int(lim.MaxPage));if e!=nil{return pc,lay,repPQcorrupt("ALP values: %v",e)};pc.vals=repPQnewRecs(c);pc.vals.buf=raw;pc.vals.n=pc.present;lay.ALP=recipe\n case pg.Enc == repPQEncDeltaLenBA:\n\t\tpc.vals, lay.Delta, err =')
replace('repPQrecipeNest = 0x20','repPQrecipeNest = 0x20\n repPQrecipeALP = 0x40 // exact ALP layout extension, old versions reject\n')
replace('v &^ (repPQrecipeFrag | repPQrecipeNest)','v &^ (repPQrecipeFrag | repPQrecipeNest | repPQrecipeALP)')
replace('nest := r.nested()\n\tif nest {','for _,s:=range r.Segs{if s.Kind==repPQSegData&&len(s.Lay.ALP)>0{ver|=repPQrecipeALP;break}}\n nest := r.nested()\n\tif nest {')
replace('if len(s.Lay.Delta) > 0 {\n\t\t\t\t\tb = repPQappendUv', 'if len(s.Lay.ALP)>0{b=repPQappendUv(b,uint64(len(s.Lay.ALP)));b=append(b,s.Lay.ALP...)}\n if len(s.Lay.Delta) > 0 {\n\t\t\t\t\tb = repPQappendUv')
replace('sawHard, sawFrag := false, false','sawHard, sawFrag := false, false\n alp,sawALP:=ver&repPQrecipeALP!=0,false')
replace('if s.Page.Enc == repPQEncDeltaLenBA {\n\t\t\t\ts.Lay.Delta', 'if s.Page.Enc==repPQEncALP{if !alp||col.MaxRep!=0||(col.Phys!=repPQTFloat&&col.Phys!=repPQTDouble)||s.Lay.ValExpl||s.Lay.ValWidth {r.fail("segment %d: ALP version/profile",i)};sawALP=true;s.Lay.ALP=r.take(r.uv(uint64(lim.MaxPage)));if len(s.Lay.ALP)<7{r.fail("segment %d: ALP recipe",i)}}\n if s.Page.Enc == repPQEncDeltaLenBA {\n\t\t\t\ts.Lay.Delta')
replace('if nest && !out.nested() {','if alp!=sawALP{return nil,repPQrecipeErr("ALP version disagrees with segments")}\n if nest && !out.nested() {')
replace('int64(len(l.Delta)) + int64(len(l.LvlHdrs)', 'int64(len(l.Delta)) + int64(len(l.ALP)) + int64(len(l.LvlHdrs)')
replace('l.Delta = append([]byte(nil), l.Delta...)','l.Delta = append([]byte(nil), l.Delta...)\n l.ALP=append([]byte(nil),l.ALP...)')
new+='\n'+p.joinpath('kernel.go.txt').read_text()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
