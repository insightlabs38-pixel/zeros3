#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
m=set(sys.argv[3:])
if 'gogc' in m:
    rep(
        '\t\twant := authSoftLimit(bound, int64(min(s[0].Value.Uint64(), math.MaxInt64)), int64(min(s[1].Value.Uint64(), math.MaxInt64)))',
        '\t\t// The runtime metric carries the signed GC percent in a uint64.\n'
        '\t\t// Preserve negative values (GOGC=off) as no growth headroom.\n'
        '\t\twant := authSoftLimit(bound, int64(min(s[0].Value.Uint64(), math.MaxInt64)), int64(s[1].Value.Uint64()))',
    )
if 'mib' in m:
    rep(
        '\tif os.Getenv("GOMEMLIMIT") == "" && *memMiB > 0 {',
        '\tif os.Getenv("GOMEMLIMIT") == "" && *memMiB > 0 {\n'
        '\t\tif *memMiB > math.MaxInt64>>20 {\n'
        '\t\t\tlog.Fatal("zeros3: authority: max-memory-mib is too large")\n'
        '\t\t}',
    )
a=s.index('func (g *rgGraph) readTab(')
b=s.index('// saveReadTab keeps',a)
z=s[a:b]
if 'scratch' in m:
    assert z.count('w := rgPW{}')==1
    z=z.replace('w := rgPW{}','var local [256]byte\n\tw := rgPW{b:local[:0]}')
if 'stack' in m:
    assert 'scratch' not in m
    z=z.replace('w := rgPW{}','var w rgReadKeyBytes')
    z=z.replace('sha256.Sum256(w.b)','w.sum()')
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
if 'stack' in m:
    body=Path(__file__).with_name('stack-body.txt').read_text()
    where=s.index("// readTab looks up")
    s=s[:where]+body+"\n"+s[where:]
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
if 'keybuf' in m:
    akey='\tkeys := slices.Collect(maps.Keys(t.m))'
    assert z.count(akey)==1
    z=z.replace(akey,'''	keys:=make([][16]byte,0,len(t.m))
	for k:=range t.m {keys=append(keys,k)}
''')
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
if 'prefix' in m:
    assert 'split' in m
    old='''	slices.SortFunc(keys[:used],less)
	if used<rgReadTabMax {slices.SortFunc(keys[used:],less)}
'''
    new='''	// Pick the needed lexicographic prefix before sorting very large
	// priority groups. All keys sharing the boundary byte stay in
	// the sorted prefilter, so the final exact prefix is unchanged.
	sortPrefix:=func(group [][16]byte,need int) {
		if need>=len(group) || len(group)-need<8192 {
			slices.SortFunc(group,less)
			return
		}
		var hist [256]int
		for _,k:=range group{hist[k[0]]++}
		pivot,total:=0,hist[0]
		for total<need {pivot++;total+=hist[pivot]}
		if len(group)-total<8192 {
			slices.SortFunc(group,less)
			return
		}
		j:=0
		for i,k:=range group {
			if int(k[0])<=pivot{group[i],group[j]=group[j],group[i];j++}
		}
		slices.SortFunc(group[:j],less)
	}
	sortPrefix(keys[:used],rgReadTabMax)
	if used<rgReadTabMax {sortPrefix(keys[used:],rgReadTabMax-used)}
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
