import pathlib,sys,re,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
a=old.index('func fsVerityBuildMapped(');b=old.index('// FileTreeBuildFSVerity',a);f=old[a:b]
stock=f.replace('func fsVerityBuildMapped(','func fsVerityBuildMappedStock3748(',1)
imports=['context','io','crypto/sha256']
p.joinpath('stock_oracle_test.go').write_text('package main\nimport ('+';'.join('"'+v+'"'for v in imports)+')\n'+stock)
needle='buf := make([]byte, batch)'
insert='''
// Bulk the known identical leaf digests through full hash blocks. The
// bounded staging slice is reused only after its synchronous write returns.
// Partial groups retain the incumbent carry and padding rules.
var runBuf []byte
var pushRun func(int,[64]byte,int64)error
pushRun=func(i int,sum [64]byte,count int64)error{
 if count==0{return nil}
 if i==len(levels){if count!=1{return fsVerityBad("multiple root digests")};return push(i,sum)}
 l:=&levels[i]
 for l.used!=0 && count>0{if e:=push(i,sum);e!=nil{return e};count--}
 groups:=count/g.fan
 if groups>0{
  if groups>g.counts[i]-l.written{return fsVerityBad("tree level overflow")}
  capacity:=min(groups,batch/g.block)
  need:=capacity*g.block
  if int64(cap(runBuf))<need{runBuf=make([]byte,need)}else{runBuf=runBuf[:need]}
  for j:=int64(0);j<g.block;j+=g.digest{copy(runBuf[j:],sum[:g.digest])}
  parent:=fsVeritySum(h,padded,runBuf[:g.block])
  for j:=g.block;j<need;{j+=int64(copy(runBuf[j:],runBuf[:j]))}
  for n:=groups;n>0;{
   if e:=ctx.Err();e!=nil{return e}
   k:=min(n,capacity)
   if e:=write(runBuf[:k*g.block],g.offsets[i]+l.written*g.block);e!=nil{return e}
   l.written+=k;n-=k
  }
  if e:=pushRun(i+1,parent,groups);e!=nil{return e}
  count%=g.fan
 }
 for ;count>0;count--{if e:=push(i,sum);e!=nil{return e}}
 return nil
}
'''
assert needle in f
f=f.replace(needle,needle+'\n'+insert,1)
lo=f.index('for j := int64(0); j < n; j += g.block {');hi=f.index('zeroBytes += n',lo)
f=f[:lo]+'''if e:=pushRun(0,(zd),(n+g.block-1)/g.block);e!=nil{return root,flat,readBytes,zeroBytes,e}
'''+f[hi:]
# Keep byte hashing bounded and cancelable, but process up to a 16 MiB
# run per Merkle carry so groups straddling 1 MiB flat-hash batches coalesce.
needle='fh.Write(zero[:n])'
assert f.count(needle)==1
f=f.replace(needle,'''n = min(limit-at, max(batch, (int64(16)<<20)/g.block*g.block))
for left:=n;left>0;{
 if e:=ctx.Err();e!=nil{return root,flat,readBytes,zeroBytes,e}
 k:=min(left,batch)
 fh.Write(zero[:k])
 left-=k
}''',1)
s=old[:a]+f+old[b:]
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
