import pathlib,re,sys
s=pathlib.Path('studies/3546/nar.go.txt').read_text()
s=re.sub(r'^func\(s \*Store\)VolumeOpenNAR.*\n','',s,flags=re.M)
for old,new in [('NARView','NARViewScratch3603'),('NARNode','NARNodeScratch3603'),('NARFile','NARFileScratch3603'),('narSpan','narSpanScratch3603'),('narIndexNode','narIndexNodeScratch3603'),('narFrame','narFrameScratch3603'),('OpenNAR','OpenNARScratch3603'),('narBad','narBadScratch3603')]:
 s=re.sub(r'\b'+old+r'\b',new,s)
s+='\ntype narParserScratch3603 struct{*NARViewScratch3603;tiny [16]byte;left,right []byte}\n'
for fn in ('span','token','want','compare','nameValid','start'):
 s=s.replace('func(v *NARViewScratch3603)'+fn+'(', 'func(v *narParserScratch3603)'+fn+'(')
s=s.replace('var b [8]byte;if e:=v.read(b[:],v.at);','b:=v.tiny[:8];if e:=v.read(b,v.at);')
s=s.replace('var b [16]byte;if x.n>int64(len(b))','b:=v.tiny[:];if x.n>int64(len(b))')
s=s.replace('var p,q [1024]byte;for off:=','if v.left==nil{v.left=make([]byte,1024)};if v.right==nil{v.right=make([]byte,1024)};p,q:=v.left,v.right;for off:=')
s=s.replace('var p [1024]byte;for off:=int64(0);off<a.n;','if v.left==nil{v.left=make([]byte,1024)};p:=v.left;for off:=int64(0);off<a.n;')
# Keep returned NARView free of mutable parser scratch. Only parser invocation uses new receiver.
a=s.index('func OpenNARScratch3603(');b=s.index('func(v *NARViewScratch3603)Close',a);x=s[a:b]
x=x.replace('v:=&NARViewScratch3603{r:r,offset:offset,size:length};','v:=&NARViewScratch3603{r:r,offset:offset,size:length};parser:=&narParserScratch3603{NARViewScratch3603:v};')
for fn in ('span','token','want','compare','nameValid','start'):x=x.replace('v.'+fn+'(', 'parser.'+fn+'(')
s=s[:a]+x+s[b:]
# Request-local lookup scratch, not retained in view.
s=s.replace('compareString(a narSpanScratch3603,b string)(int,error){var p [1024]byte;','compareString(a narSpanScratch3603,b string,p []byte)(int,error){')
s=s.replace('return v.Node(0)};id:=0','return v.Node(0)};id:=0;var scratch [1024]byte')
s=s.replace('v.nodes[v.children[mid]].name,part)','v.nodes[v.children[mid]].name,part,scratch[:])').replace('v.nodes[id].name,part)','v.nodes[id].name,part,scratch[:])')
assert 'parser:=&narParserScratch3603' in s and 'scratch[:])' in s
print(s)
