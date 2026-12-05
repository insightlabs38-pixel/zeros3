#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
m=set(sys.argv[3:])
a=s.index('func (g *rgGraph) readTab(')
b=s.index('// saveReadTab keeps',a)
z=s[a:b]
if 'scratch' in m:
    assert z.count('w := rgPW{}')==1
    z=z.replace('w := rgPW{}','var local [256]byte\n\tw := rgPW{b:local[:0]}')
if 'seen' in m:
    old='''	seen := map[int32]int{} // depth-first ordinal: the closure's shape (shared bases, revisits)
	var walk func(x int32) bool
	walk = func(x int32) bool {
		if k, ok := seen[x]; ok {
			w.u(uint64(k) + 1)
			return true
		}
		w.u(0)
		seen[x] = len(seen)
'''
    new='''	// Same depth-first ordinal. Most closures can avoid the table
	// entirely; larger closures spill without changing the byte key.
	var inline [8]int32
	var overflow map[int32]int
	count:=0
	var walk func(x int32) bool
	walk = func(x int32) bool {
		if overflow==nil {
			for k:=0;k<count;k++{
				if inline[k]==x{w.u(uint64(k)+1);return true}
			}
		}else if k,ok:=overflow[x];ok{
			w.u(uint64(k)+1)
			return true
		}
		w.u(0)
		if count<len(inline){
			inline[count]=x
		}else{
			if overflow==nil{
				overflow=make(map[int32]int,16)
				for k,v:=range inline{overflow[v]=k}
			}
			overflow[x]=count
		}
		count++
'''
    assert z.count(old)==1
    z=z.replace(old,new).replace('len(seen) > rgReadMemoNodes','count > rgReadMemoNodes')
if 'value' in m:
    z=z.replace('(rgReadCosts, *[16]byte, bool)', '(rgReadCosts, [16]byte, bool, bool)')
    z=z.replace('return rgReadCosts{}, nil, false','return rgReadCosts{}, [16]byte{},false,false')
    z=z.replace('return c, &k, true','return c,k,true,true')
    z=z.replace('return rgReadCosts{}, &k, false','return rgReadCosts{},k,true,false')
s=s[:a]+z+s[b:]
if 'value' in m:
    rep("// readTab looks up v's closure; it returns the persistent key for storing a miss (nil: not keyable).","// readTab looks up v's closure and reports the exact persistent key and whether it can be stored.")
    rep('c, pk, ok := e.g.readTab(e, v, whole)','c, pk, keyable, ok := e.g.readTab(e, v, whole)')
    rep('''			if pk != nil {
				e.g.rtab.m[*pk] = rgReadCosts{e.rc[v], e.wh[v], whole}
				e.g.rtab.used[*pk], e.g.rtab.dirty = true, true
			}''','''			if keyable {
				e.g.rtab.m[pk]=rgReadCosts{e.rc[v],e.wh[v],whole}
				e.g.rtab.used[pk],e.g.rtab.dirty=true,true
			}''')
a=s.index('func (g *rgGraph) saveReadTab()')
b=s.index('// spend charges',a)
z=s[a:b]
if 'split' in m:
    old='''	slices.SortFunc(keys, func(a, b [16]byte) int {
		return cmp.Or(cmp.Compare(b2i(t.used[b]), b2i(t.used[a])), bytes.Compare(a[:], b[:]))
	})
'''
    new='''	// Preserve used-first and exact byte order without two table lookups
	// per sort comparison. No key in an unused suffix can displace a used key.
	used:=0
	for i,k:=range keys {
		if t.used[k] {keys[used],keys[i]=keys[i],keys[used];used++}
	}
	less:=func(a,b [16]byte)int{return bytes.Compare(a[:],b[:])}
	slices.SortFunc(keys[:used],less)
	if used<rgReadTabMax {slices.SortFunc(keys[used:],less)}
'''
    assert z.count(old)==1
    z=z.replace(old,new)
if 'presize' in m or 'reserve' in m:
    old='	var w rgPW\n'
    assert z.count(old)==1
    if 'presize' in m:
        z=z.replace(old,'''	// Exact varint output sizes, including unusual floating-point bit
	// patterns, keep byte identity and avoid append growth.
	encodedLen:=func(x uint64)int{return (bits.Len64(x|1)+6)/7}
	n:=encodedLen(uint64(len(keys)))+17*len(keys)
	for _,k:=range keys{
		c:=t.m[k]
		n+=encodedLen(math.Float64bits(c.sparse))+encodedLen(math.Float64bits(c.whole))
	}
	w:=rgPW{b:make([]byte,0,n)}
''')
    else:
        z=z.replace(old,'''	w:=rgPW{b:make([]byte,0,10+37*len(keys))}
''')
s=s[:a]+z+s[b:]
Path(sys.argv[2]).write_text(s)
