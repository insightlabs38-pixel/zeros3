from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func lzrcDecode(win');b=s.index('// rcLit decodes',a)
c=s.index('func rcLit(',b);d=s.index('// rcMatchedLit decodes',c)
e=s.index('func rcMatchedLit(',d);z=s.index('// rcTreeDec decodes',e)
dec=s[a:b];lit=s[c:d];match=s[e:z]
def sub(s,old,new):return re.sub(r'\b'+old+r'\b',new,s)
lite=sub(lit,'rcLit','ma2360Lit').replace('for sym < 0x100 {','for sym < 0x80 {')
a='\treturn rng, code, ip, sym'
assert lite.count(a)==1
lite=lite.replace(a,'''    if sym<0x100{
        if rng<rcTop{rng,code,ip=rng<<8,code<<8|rcIn(in,ip),ip+1}
        var bit uint32
        rng,code,bit,probs[sym&0x1ff]=rcSel(rng,code,pv)
        sym=sym<<1|bit
    }
'''+a)
matched=sub(sub(match,'rcMatchedLit','ma2360Matched'),'rcLit','ma2360Lit')
start='\t\ti := offs + mbit + sym'
assert matched.count(start)==1
matched=matched.replace(start,start+'''
        if sym>=0x80 {
            if rng<rcTop{rng,code,ip=rng<<8,code<<8|rcIn(in,ip),ip+1}
            var bit uint32
            rng,code,bit,probs[min(i,0x2ff)]=rcSel(rng,code,pv)
            return rng,code,ip,sym<<1|bit
        }''')
a='''		if sym >= 0x100 {
			return rng, code, ip, sym
		}
'''
assert matched.count(a)==1
matched=matched.replace(a,'')
decoder=[]
for name,useMatch in [('ma2360PlainOnly',False),('ma2360Both',True)]:
 q=sub(sub(dec,'lzrcDecode',name),'rcLit','ma2360Lit')
 if useMatch:q=sub(q,'rcMatchedLit','ma2360Matched')
 decoder.append(q)
p.write_text(s[:z]+lite+matched+''.join(decoder)+s[z:])
