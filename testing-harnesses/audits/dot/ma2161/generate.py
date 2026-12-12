from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) physChunk(');b=s.index('// chunkPriceMemoEntries',a)
q=s[a:b]
old='''n := logical'''
assert q.count(old)==1
q=q.replace(old,'''v:=s.physChunkValue(sum,logical,current)
    memo[sum]=v
    return v
}
func (s *Store) physChunkValue(sum [32]byte, logical int64, current bool) int64 {
    n := logical''')
old='''memo[sum] = n + packRecordBytes
	return memo[sum]'''
assert q.count(old)==1
q=q.replace(old,'return n+packRecordBytes')
s=s[:a]+q+s[b:]
a=s.index('func (g *rgGraph) keepOpt(');b=s.index('switch r.Form {\n\tcase authFormPin:',a)
q=s[a:b]
a1=q.index('chunks, err := g.s.authRecordChunks(r)')
q=q[:a1]+'''mode:=ma2161Mode.Load()
    seen:=map[int32]bool{}
    add:=func(sum [32]byte, length int64) {
        id,ok:=g.cid[sum]
        if !ok {
            var price int64
            if mode&2!=0 {price=g.s.physChunkValue(sum,length,g.pol.PriceCurrentStorage)} else {
                price=g.s.physChunk(sum,length,map[[32]byte]int64{},g.pol.PriceCurrentStorage)
            }
            id=g.comp(sum,length,price)
        }
        o.pieces=append(o.pieces,id)
        if !seen[id] {seen[id]=true; o.comps=append(o.comps,id)}
    }
    if mode&1!=0 && r.Form!=authFormRep {
        for _,p:=range r.Pieces {add(p.SHA,p.Len)}
    } else {
        chunks,err:=g.s.authRecordChunks(r)
        if err!=nil {return nil,err}
        for _,c:=range chunks {sum,_:=decodeHexSHA256(c.SHA256); add(sum,c.Length)}
    }
    '''
p.write_text(s[:a]+q+s[b:]+'\nvar ma2161Mode atomic.Int32\n')
