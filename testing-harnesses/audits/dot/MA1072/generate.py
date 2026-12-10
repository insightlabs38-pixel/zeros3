from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func hcBrotliz3Derive(');b=s.index('\n}\n',a)+3
r=s[a:b].replace('hcBrotliz3Derive(payload, body []byte, tr *hcBrotliz3Trace, firstQuality int)','ma1072Derive(payload, body []byte, tr *hcBrotliz3Trace, firstQuality,mode int)',1)
o='''	bigFirst := len(body) >= 1<<20'''
n=o+'''
 var template hcBrotliz3_cmdProbe
 if mode&1!=0 {template=*hcBrotliz3_newCmdProbe(tr)}
 var blocks [2][10][]int
 if mode&2!=0 {
  for _,q:=range order {for stage:=range 2 {
   blocks[stage][q]=hcBrotliz3_lgBlockCandidates(q,tr.LgWin,stage)
  }}
 }
'''
assert r.count(o)==1
r=r.replace(o,n,1)
o='''						for _, lb := range hcBrotliz3_lgBlockCandidates(q, tr.LgWin, stage) {'''
n='''                        var choices []int
                        if mode&2!=0 {choices=blocks[stage][q]}else{choices=hcBrotliz3_lgBlockCandidates(q,tr.LgWin,stage)}
						for _, lb := range choices {'''
assert r.count(o)==1
r=r.replace(o,n,1)
o='''								if r.matches(payload, body, hcBrotliz3_newCmdProbe(tr)) {
									return r, true
								}'''
n='''                                var probe *hcBrotliz3_cmdProbe
                                if mode&1!=0 {
                                 cursor:=template;probe=&cursor
                                }else{probe=hcBrotliz3_newCmdProbe(tr)}
								if r.matches(payload, body, probe) {
									return r, true
								}'''
assert r.count(o)==1
r=r.replace(o,n,1)
(p/'src'/'ma1072_variants_test.go').write_text('package main\nimport "slices"\n'+r)
