#!/usr/bin/env python3
"""Extract the retirement sort verbatim; separate filtering from comparison."""
from pathlib import Path
import argparse
p=argparse.ArgumentParser()
p.add_argument("pristine")
p.add_argument("out")
p.add_argument("--mode",choices=("probe","tuple","filter","both"),default="probe")
a=p.parse_args()
s=Path(a.pristine).read_text()
prefix=s.index("func (r *retireSet) unlinkSwapped(")
lo=s.index("\tfor _, k := range slices.SortedFunc(", prefix)
cut=s.index("\t\tfireTestHook(hookMaintBeforePackUnlink)",lo)
source=s[lo:cut]
expect='''	for _, k := range slices.SortedFunc(maps.Keys(r.m), func(a, b [2]string) int { return cmp.Compare(a[0]+a[1], b[0]+b[1]) }) {
		e := r.m[k]
		if !e.swapped {
			continue
		}
'''
assert source==expect
c="func(a, b [2]string) int { return cmp.Compare(a[0]+a[1], b[0]+b[1]) }"
pair='''func(a,b [2]string) int {
		if t := cmp.Compare(a[0],b[0]); t != 0 { return t }
		return cmp.Compare(a[1],b[1])
	}'''
m="map[[2]string]*retireEnt"
selected='''	var keys [][2]string
	for k,e := range ledger {
		if e.swapped {keys=append(keys,k)}
	}
'''
stock="slices.SortedFunc(maps.Keys(ledger), "+c+")"
choose=lambda comp:"slices.SortFunc(keys, "+comp+")"
if a.mode=="probe":
    at=s.index("type retireEnt struct {")
    exact=s[at:s.index("\n}\n",at)+3]
    result='package ma5026\nimport ("maps";"slices";"cmp")\n'+exact+"\n"
    for name,fromMap,comp in (("stock",True,c),("tuple",True,pair),("filter",False,c),("both",False,pair)):
        if fromMap:
            body=f'\tordered := slices.SortedFunc(maps.Keys(ledger), {comp})\n'+'''	keys := ordered[:0]
	for _,k := range ordered {
		if ledger[k].swapped {keys=append(keys,k)}
	}
'''
        else:
            body=selected+"\t"+choose(comp)+"\n"
        result+=f"func {name}(ledger {m}) [][2]string {{\n"+body+"\treturn keys\n}\n"
else:
    if a.mode=="tuple":
        candidate=source.replace(c,pair)
    else:
        candidate=selected.replace("range ledger","range r.m")+"\t"+choose(pair if a.mode=="both" else c)+"\n"+'''	for _,k := range keys {
		e := r.m[k]
'''
    result=s[:lo]+candidate+s[cut:]
Path(a.out).write_text(result)
