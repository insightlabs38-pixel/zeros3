from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (p rsParams) features(')
b=s.index('// sketchFeaturesAt streams',a)
v=s[a:b]
old='parts := (n + slice - 1) / slice'
assert v.count(old)==1
v=v.replace(old,old+'''
 if parts==1{
  // Keep the same single-part cap and avoid scheduling a worker
  // or copying the only slice of fingerprints before normalization.
  level:=lvl0
  return rsNorm(rsScan(nil,b,0,n,0,&level,2*p.MaxFeat+64),level),level
 }''',1)
s=s[:a]+v+s[b:]
a=s.index('func (p rsParams) sketchFeaturesAt(')
b=s.index('// rsPost is one posting',a)
v=s[a:b]
old='func (p rsParams) sketchFeaturesAt(r io.ReaderAt, size int64, k int) ([]uint64, []rsFeat, uint8, error) {'
assert v.count(old)==1
v=v.replace(old,'''const rsStreamBufferBytes=rsWindow-1+1<<20

'''+old+'''
 return p.sketchFeaturesAtBuffer(r,size,k,make([]byte,rsStreamBufferBytes))
}

// buf is private to this call while its contents are scanned. Only
// values, never buffer slices, are retained in the returned features.
func (p rsParams) sketchFeaturesAtBuffer(r io.ReaderAt,size int64,k int,buf []byte)([]uint64,[]rsFeat,uint8,error){''',1)
assert v.count('buf := make([]byte, rsWindow-1+1<<20)')==1
v=v.replace('buf := make([]byte, rsWindow-1+1<<20)','',1)
s=s[:a]+v+s[b:]
old='feats[v], lvls[v], err = pol.Region.sketchFeaturesAt(r, nd.size, 16)'
assert s.count(old)==1
s=s.replace(old,'''feats[v], lvls[v], err = pol.Region.sketchFeaturesAtBuffer(r,nd.size,16,regionBuffer)''',1)
old='sk, feats[v], lvls[v], err = pol.Region.sketchFeaturesAtBuffer(r,nd.size,16,regionBuffer)'
assert s.count(old)==1
s=s.replace(old,'''if regionBuffer==nil{regionBuffer=make([]byte,rsStreamBufferBytes)}
    '''+old,1)
old='tx := time.Now()\n\tfor _, v := range eligible {'
assert s.count(old)==1
s=s.replace(old,'var regionBuffer []byte\n '+old,1)
p.write_text(s)
