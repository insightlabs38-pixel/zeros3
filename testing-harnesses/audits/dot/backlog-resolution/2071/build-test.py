from pathlib import Path
p=Path(__file__).parent
s=Path('/tmp/zs-resume/studies/2064/regression_test.go').read_text()
old=(p/'prior264.patch').read_text()
a=old.index('+// Compact intrusive LRU:')
b=old.index('\n // readIndex returns',a)
order='\n'.join(l[1:] for l in old[a:b].splitlines() if l.startswith('+'))
order=order.replace('remoteReadIndexNode','adaptiveNode2071').replace('remoteReadIndexOrder','adaptiveOrder2071').replace('newRemoteReadIndexOrder','newAdaptiveOrder2071')
# The source prior already has exact small/promote/demote thresholds.
assert 'len(o.small) <= 32' in order and 'len(o.at) <= 16' in order
anchor='type lru2044 struct{}'
assert s.count(anchor)==1;s=s.replace(anchor,order+'\n\n'+anchor)
old='order []remoteReadIndexKey // least recently used first'
assert s.count(old)==1;s=s.replace(old,'order *adaptiveOrder2071 // least recently used first')
old='''if i := slices.Index(c.order, k); i >= 0 {
			c.order = append(slices.Delete(c.order, i, i+1), k)
		}'''
assert s.count(old)==1;s=s.replace(old,'''if c.order!=nil{c.order.touch(k)}''')
old='''c.m[k], c.order, c.used = ri, append(c.order, k), c.used+ri.bytes
	for c.used > remoteReadIndexCacheBytes && len(c.order) > 1 {
		v := c.order[0]
		c.order = c.order[1:]'''
assert s.count(old)==1;s=s.replace(old,'''if c.order==nil{c.order=newAdaptiveOrder2071()}
    c.m[k],c.used=ri,c.used+ri.bytes
    c.order.add(k)
    for c.used>remoteReadIndexCacheBytes&&c.order.count()>1{
      v:=c.order.pop()''')
old='return slices.Clone(c.order), c.used'
assert s.count(old)==1;s=s.replace(old,'''if c.order==nil{return nil,c.used}
    if c.order.at==nil{return slices.Clone(c.order.small),c.used}
    var keys []remoteReadIndexKey
    for i:=c.order.head;i!=0;i=c.order.nodes[i].next{keys=append(keys,c.order.nodes[i].key)}
    return keys,c.used''')
s=s.replace('TestBacklogRemoteLRUCost2064','TestBacklogEarlierAdaptiveVsList2071').replace('i < 512; i++','i < 32768; i++')
# 8 pairs suffice to measure both already O(1) candidates.
s=s.replace('pair < 12','pair < 8')
(p/'regression_test.go').write_text(s)
