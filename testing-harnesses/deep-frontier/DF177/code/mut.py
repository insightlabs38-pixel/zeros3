"""Planted defects of DF177, each switched on by DF177_MUT in one mutated build (a copy of the tree)."""
import re
p='zeros3.go'; s=open(p).read(); n=0
def m(name,a,b,count=1):
    global s,n
    assert s.count(a)==count,(name,s.count(a)); s=s.replace(a,b); n+=1
M=lambda x:f'(os.Getenv("DF177_MUT") == "{x}")'
m('to',"return (q.To == nil || lo < *q.To) &&",f"return (q.To == nil || lo < *q.To || {M('to')} && lo == *q.To) &&")
m('begin',"			x.cur.begin = x.mark\n			x.note(x.mark)\n",f"			if !{M('begin')} {{\n			x.cur.begin = x.mark\n			x.note(x.mark)\n}}\n")
m('beginspan',"			x.cur.begin = x.mark\n			x.note(x.mark)\n",f"			x.cur.begin = x.mark\n			if !{M('beginspan')} {{ x.note(x.mark) }}\n")
m('chain',"		if !bytes.Equal(sum[:], rest[8+n-32:8+n]) {",f"		if !bytes.Equal(sum[:], rest[8+n-32:8+n]) && !{M('chain')} {{")
m('blocksum',"		if sha256.Sum256(b) != k.sum {",f"		if sha256.Sum256(b) != k.sum && !{M('blocksum')} {{")
m('whole',"		if x.finish(); x.done != p.size ||",f"		if x.finish(); !{M('whole')} && x.done != p.size || !{M('whole')} &&")
m('link',"	if err != nil || done != s.Size || hex.EncodeToString(link[:]) != s.Index {",f"	if err != nil || done != s.Size || !{M('link')} && hex.EncodeToString(link[:]) != s.Index {{")
m('fresh',"now.end != o.base || now.ID != cat.ID {",f"!{M('fresh')} && now.end != o.base || now.ID != cat.ID {{")
m('pinheld',"return p.Start < s.Base+s.Size })",f"return !{M('pinheld')} && p.Start < s.Base+s.Size }})")
m('last',"return &streamRow{Start: &res.Start, Last: last.Last}, nil",f"if {M('last')} {{ return &streamRow{{Start: &res.Start}}, nil }}\n		return &streamRow{{Start: &res.Start, Last: last.Last}}, nil")
m('reach',"		hi = max(hi, in[i].hi)\n",f"		if hi = max(hi, in[i].hi); {M('reach')} {{ hi = in[i].hi }}\n")
m('undated',"if len(q.Series) == 0 && !k.undated &&",f"if len(q.Series) == 0 && (!k.undated || {M('undated')}) &&")
m('moved',"		if err != nil || now.end == cat.end {\n			return err\n",f"		if err != nil || now.end == cat.end || {M('moved')} {{\n			return err\n")
m('rangesum',"					last.blocks, last.size = append(last.blocks, k), last.size+k.size",f"					if last.blocks, last.size = append(last.blocks, k), last.size+k.size; {M('rangesum')} {{ last.blocks[0].off++ }}")
m('retaintime',"return t[1] >= *before })",f"return t[1] >= *before && !{M('retaintime')} || t[0] >= *before }})")
m('dedupe',"now.ID == cat.ID && i >= 0 {",f"now.ID == cat.ID && i >= 0 && !{M('dedupe')} {{")
m('compact',"	for _, p := range c.pins {\n		b = append(",f"	for _, p := range c.pins {{\n		if {M('compact')} {{ continue }}\n		b = append(")
m('unixneg',"return n / 1000, true",f"if {M('unixneg')} {{ return n / 100, true }}\n			return n / 1000, true")
m('pinrest',"p.sum != \"\" && hex.EncodeToString(s[:]) != p.sum {",f"p.sum != \"\" && !{M('pinrest')} && hex.EncodeToString(s[:]) != p.sum {{")
m('delete',"[]string{\"log\", \"idx\"}",f"map[bool][]string{{false: {{\"log\", \"idx\"}}, true: {{\"log\"}}}}[{M('delete')}]")
open(p,'w').write(s); print(n)
