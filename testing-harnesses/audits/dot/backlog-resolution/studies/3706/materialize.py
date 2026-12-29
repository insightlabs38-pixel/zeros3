import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
a=old.index('func n5XZSingle(');b=old.index('\nfunc ',a+5);f=old[a:b]
assert f.count(' || bh[1]&3 > 1')==1
f=f.replace(' || bh[1]&3 > 1','')
a0=f.index('\n\t\tdistance := 0');b0=f.index('\n\t\tfilter, e := n5XZVLI(limit, &bo)',a0)
oldparse=f[a0:b0]
assert 'case 4, 5, 7:' in oldparse
f=f[:a0]+'''
 type leadingFilter struct{id uint64;param uint32}
 var leading [3]leadingFilter
 numLeading:=int(flags&3)
 for i:=0;i<numLeading;i++{
  filter,e:=n5XZVLI(limit,&bo);if e!=nil{return bad()}
  plen,e:=n5XZVLI(limit,&bo);if e!=nil||plen>uint64(len(limit)-bo){return bad()}
  var param uint32
  switch filter{
  case 3:
   if plen!=1{return bad()};param=uint32(limit[bo])+1
  case 4,5,7:
   if plen!=0&&plen!=4{return bad()}
   if plen==4{param=binary.LittleEndian.Uint32(limit[bo:])}
   if (filter==5||filter==7)&&param&3!=0{return bad()}
  default:return nil,0,fmt.Errorf("XZ filter outside delta/x86/ARM/PPC/LZMA2")
  }
  leading[i]=leadingFilter{filter,param};bo+=int(plen)
 }
'''+f[b0:]
assert f.count('if distance == 0 && bcj == 0 {')==1
f=f.replace('if distance == 0 && bcj == 0 {','if numLeading == 0 {')
i=f.index('\n\t\tif distance > 0 {');j=f.index('\n\t\tck :=',i)
f=f[:i]+'''
 for i:=numLeading-1;i>=0;i--{
  stage:=leading[i]
  switch stage.id{
  case 3:
   d:=int(stage.param);for j:=d;j<len(raw);j++{raw[j]+=raw[j-d]}
  case 4:bcjInverse(raw,stage.param)
  case 5,7:legacyBCJInverse3701(byte(stage.id),raw,stage.param)
  }
 }
'''+f[j:]
s=old[:a]+f+old[b:]
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
