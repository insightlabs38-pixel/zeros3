from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func translateCatalogOf(');b=s.index('type detachedDeflate',a);r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('func translateCatalogOf(s *repDFStream, mask uint32) translateCatalog {','''
func translateCatalogOf(s *repDFStream,mask uint32)translateCatalog{return ma1022Catalog(s,mask,nil,0)}
func ma1022Catalog(s *repDFStream,mask uint32,bitmap []uint64,maskBits uint64)translateCatalog{''')
edit('key := translateTokenKey(b.Tokens[i:], mask)','''
            key:=translateTokenKey(b.Tokens[i:],mask)
            if bitmap!=nil{
             h:=dwDcore_mix64(key)
             i,j:=h&maskBits,(h>>32)&maskBits
             if bitmap[i/64]&(uint64(1)<<(i%64))==0||bitmap[j/64]&(uint64(1)<<(j%64))==0{continue}
            }''')
edit('''	for i := 0; i+8 <= len(b.Tokens); {
		best, at := 0, translatePosition{}
		for _, p := range c.index[translateTokenKey(b.Tokens[i:], mask)] {
			if p.block == 0 {''','''
 mode:=ma1022Mode.Load()
 for i:=0;i+8<=len(b.Tokens);{
  best,at:=0,translatePosition{}
  hits:=c.index[translateTokenKey(b.Tokens[i:],mask)]
  for j,p:=range hits{
   if p.block==0||(mode&2!=0&&j==1&&p==hits[0]){''')
edit('''	members := slices.Clone(parts)
	for _, m := range parts {''','''
 modeMask:=ma1022Mode.Load()
 members:=slices.Clone(parts)
 if modeMask&4!=0{
  idx.Sources=make([][32]byte,0,len(parts))
  idx.SourceSizes=make([]int,0,len(parts))
  idx.SourceTables=make([]translateSourceBlock,0,len(source.Blocks))
  idx.Frames=make([]translateFrame,0,len(stream.Blocks))
 }
 for _,m:=range parts{''')
edit('c = translateCatalogOf(source, mask)','''
        if modeMask&1==0{c=translateCatalogOf(source,mask)}else{
         count:=0
         for _,b:=range stream.Blocks{count+=max(0,len(b.Tokens)-7)}
         bitsN:=1<<bits.Len(uint(max(64<<10,count*8)-1))
         gate:=make([]uint64,bitsN/64);gm:=uint64(bitsN-1)
         for _,b:=range stream.Blocks{
          for i:=0;i+8<=len(b.Tokens);i++{
           h:=dwDcore_mix64(translateTokenKey(b.Tokens[i:],mask))
           a,z:=h&gm,(h>>32)&gm
           gate[a/64]|=uint64(1)<<(a%64);gate[z/64]|=uint64(1)<<(z%64)
          }
         }
         c=ma1022Catalog(source,mask,gate,gm)
        }
        ma1022Keys.Store(int64(len(c.index)))''')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
