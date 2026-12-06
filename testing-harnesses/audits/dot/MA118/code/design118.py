"""Select independent exact String heap controls in disposable native copies."""
from pathlib import Path
import sys
a,b,*ops=sys.argv[1:]
s=Path(a).read_text()
o=set(ops)
assert o <= {"count","index","hybrid","bucket8","bucket9","bucket10","short16","short32","short64"}
buckets={int(x[6:]) for x in o if x.startswith("bucket")}
short={int(x[5:]) for x in o if x.startswith("short")}
assert len(buckets)<=1 and len(short)<=1
i=s.index("func (c *repCLCtx) prepareStringBounds")
j=s.index("\n}\n",i)+3
part=s[i:j]
if "count" in o:
    old='''	for _, b := range c.str {
		if b == 0 {
			count++
			if count > 1<<18 {
				return repCLlimit("string entry count")
			}
		}
	}'''
    assert part.count(old)==1
    part=part.replace(old,'''	const block = 16 << 10
	for at := 0; at < len(c.str); at += block {
		count += bytes.Count(c.str[at:min(len(c.str), at+block)], []byte{0})
		if count > 1<<18 {
			return repCLlimit("string entry count")
		}
	}''',1)
if o & {"index","hybrid"}:
    old='''	for i, b := range c.str {
		if b == 0 {
			c.strEnds = append(c.strEnds, uint32(i))
		}
	}'''
    assert part.count(old)==1
    q={"index":"true","hybrid":"count <= len(c.str)/12"}[next(iter(o & {"index","hybrid"}))]
    part=part.replace(old,'''	if '''+q+''' {
		for at := 0; at < len(c.str); {
			i := bytes.IndexByte(c.str[at:], 0)
			if i < 0 {
				break
			}
			at += i
			c.strEnds = append(c.strEnds, uint32(at))
			at++
		}
	} else {
'''+old+'''
	}''',1)
if buckets:
    shift=next(iter(buckets))
    old='	return nil\n'
    assert part.count(old)==1
    part=part.replace(old,'''	c.strEndPage = nil
	n := (len(c.str) >> '''+str(shift)+''') + 2
	if count>=512 && n<=count/4 {
		c.strEndPage=make([]uint32,n)
		j:=0
		for i:=range c.strEndPage {
			edge:=uint32(i<<'''+str(shift)+''')
			for j<len(c.strEnds)&&c.strEnds[j]<edge {j++}
			c.strEndPage[i]=uint32(j)
		}
	}
'''+old,1)
s=s[:i]+part+s[j:]
if buckets:
    i=s.index("type repCLCtx struct {")
    j=s.index("\n",i)+1
    s=s[:j]+"\tstrEndPage []uint32\n"+s[j:]
i=s.index("func (c *repCLCtx) strAt")
j=s.index("\n}\n",i)+3
part=s[i:j]
old='''		j := sort.Search(len(c.strEnds), func(i int) bool { return c.strEnds[i] >= off })'''
v=old
if buckets:
    shift=next(iter(buckets))
    v='''		lo, hi := 0, len(c.strEnds)
		if len(c.strEndPage) != 0 {
			i := off >> '''+str(shift)+'''
			lo, hi = int(c.strEndPage[i]), min(hi, int(c.strEndPage[i+1])+1)
		}
		j := lo + sort.Search(hi-lo, func(i int) bool { return c.strEnds[lo+i] >= off })'''
    # j==hi can only arise at the true end, unless the source breaks
    # its own immutable directory invariant; explicit bound is cheap.
    part=part.replace('if j == len(c.strEnds) {','if j == hi {',1)
if short:
    n=next(iter(short))
    v='''		if n := bytes.IndexByte(c.str[off:min(int(off)+'''+str(n)+''', len(c.str))], 0); n >= 0 {
			if !c.chargeIdentity(n) {
				return nil
			}
			return c.str[off:uint32(n)+off]
		}
'''+v
assert part.count(old)==1
part=part.replace(old,v,1)
s=s[:i]+part+s[j:]
Path(b).write_text(s)
