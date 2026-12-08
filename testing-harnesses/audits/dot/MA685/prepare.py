from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('// get returns an entry\'s payload, or nil.')
b=s.index('// rgPlanCacheTrim',a)
t=s[a:b]
pairs=[
 ('func (c *rgPlanCache) get(kind byte, k [32]byte) []byte {','''func (c *rgPlanCache) get(kind byte, k [32]byte) []byte {
     if hook:=testPlanPhase685;hook!=nil {t:=time.Now();defer func(){hook("get",time.Since(t),1)}()}'''),
 ('\tc.scanned, c.old, c.total = true, nil, 0','''    if hook:=testPlanPhase685;hook!=nil {t:=time.Now();defer func(){hook("scan",time.Since(t),len(c.old))}()}
    c.scanned, c.old, c.total = true, nil, 0'''),
 ('func (c *rgPlanCache) finish(complete bool) {','''func (c *rgPlanCache) finish(complete bool) {
     if hook:=testPlanPhase685;hook!=nil {t:=time.Now();defer func(){hook("finish",time.Since(t),len(c.old))}()}'''),
]
for x,y in pairs:
 assert t.count(x)==1,(x,t.count(x))
 t=t.replace(x,y)
Path(argv[2]).write_text(s[:a]+'var testPlanPhase685 func(string,time.Duration,int)\n\n'+t+s[b:])
