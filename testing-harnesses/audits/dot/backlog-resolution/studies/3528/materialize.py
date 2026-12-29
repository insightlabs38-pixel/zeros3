import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
a=s.index('func (s *Store) FileTreeBuildFSVerity(');b=s.index('\ntype FSVerityView',a);stock=s[a:b].replace('FileTreeBuildFSVerity(','fileTreeBuildFSVerityStock3528(',1)
p.joinpath('stock_oracle_test.go').write_text('package main\nimport("context";"encoding/hex";"strings";"io";"cmp";"sha256")\n'+stock)
# Stock method has no direct io/cmp/sha256 imports unless used; infer exact known names.
import re
imports={'context':'context','hex':'encoding/hex','strings':'strings','io':'io','cmp':'cmp','sha256':'crypto/sha256','slices':'slices'}
p.joinpath('stock_oracle_test.go').write_text('package main\nimport('+ ';'.join('"'+v+'"'for k,v in imports.items()if re.search(r'\b'+k+r'\.',stock))+')\n'+stock)
s=s.replace('type FSVerityResult struct {','type FSVerityResult struct {\n DataReadBytes,ZeroDigestBytes int64',1)
a=s.index('func fsVerityBuild(');b=s.index('// FileTreeBuildFSVerity',a);f=s[a:b];f=f.replace('func fsVerityBuild(','func fsVerityBuildMapped(',1).replace('write func([]byte, int64) error) (root [64]byte, flat [32]byte, err error)','write func([]byte, int64) error, spans [][2]int64, sparse bool) (root [64]byte, flat [32]byte, readBytes, zeroBytes int64, err error)',1)
assert 'readBytes, zeroBytes int64' in f
f=f.replace('return root, flat, e','return root, flat, readBytes, zeroBytes, e').replace('return root, flat, fsVerityBad','return root, flat, readBytes, zeroBytes, fsVerityBad').replace('return root, flat, nil','return root, flat, readBytes, zeroBytes, nil')
i=f.index('\n\tfor at := int64(0); at < g.size;');j=f.index('\n\tfor i := range levels {',i)
f=f[:i]+'''
 var zero []byte
 var zd [64]byte
 si:=0
 for at:=int64(0);at<g.size;{
  if e:=ctx.Err();e!=nil{return root,flat,readBytes,zeroBytes,e}
  limit:=g.size;hole:=false
  if sparse{for si<len(spans)&&at>=spans[si][1]{si++};if si==len(spans){hole=true}else if at<spans[si][0]{hole=true;limit=spans[si][0]}else{limit=spans[si][1]}}
  n:=min(batch,limit-at);if n<=0{return root,flat,readBytes,zeroBytes,fsVerityBad("extent coverage")}
  if hole{if zero==nil{zero=make([]byte,batch);zd=fsVeritySum(h,padded,zero[:g.block])};fh.Write(zero[:n]);for j:=int64(0);j<n;j+=g.block{if e:=push(0,zd);e!=nil{return root,flat,readBytes,zeroBytes,e}};zeroBytes+=n}
  else{if e:=fsVerityRead(r,buf[:n],at);e!=nil{return root,flat,readBytes,zeroBytes,e};fh.Write(buf[:n]);rounded:=(n+g.block-1)/g.block*g.block;clear(buf[n:rounded]);for j:=int64(0);j<rounded;j+=g.block{if e:=push(0,fsVeritySum(h,padded,buf[j:j+g.block]));e!=nil{return root,flat,readBytes,zeroBytes,e}};readBytes+=n}
  at+=n
 }
'''+f[j:]
s=s[:a]+'''func fsVerityBuild(ctx context.Context,r io.ReaderAt,g fsVerityGeometry,salt []byte,write func([]byte,int64)error)(root [64]byte,flat [32]byte,err error){root,flat,_,_,err=fsVerityBuildMapped(ctx,r,g,salt,write,nil,false);return}
'''+f+s[b:]
needle='root, flat, e := fsVerityBuild(ctx, f, g, salt, write)';assert needle in s;s=s.replace(needle,'''spans,sparse,e:=fsVerityFileRanges(f,g);if e!=nil{return res,e}
 root,flat,readBytes,zeroBytes,e:=fsVerityBuildMapped(ctx,f,g,salt,write,spans,sparse)
 res.DataReadBytes,res.ZeroDigestBytes=readBytes,zeroBytes''',1)
s+='\n'+p.joinpath('sparse.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
