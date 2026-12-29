import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
a=s.index('func n5XZSingle(');b=s.index('\nfunc squashXZ(',a);z=s[a:b]
i=z.index('\n\t\tdistance := 0');j=z.index('\n\t\tfilter, e := n5XZVLI(limit, &bo)',i+1)
# j above is the second filter after the if-block because its indentation is two tabs.
z=z[:i]+'''
 distance:=0
 bcj:=false
 var bcjStart uint32
 if flags&3==1{
  filter,e:=n5XZVLI(limit,&bo);if e!=nil{return bad()}
  plen,e:=n5XZVLI(limit,&bo);if e!=nil||plen>uint64(len(limit)-bo){return bad()}
  switch filter{
  case 3:if plen!=1{return bad()};distance=int(limit[bo])+1
  case 4:if plen!=0&&plen!=4{return bad()};bcj=true;if plen==4{bcjStart=binary.LittleEndian.Uint32(limit[bo:])}
  default:return nil,0,fmt.Errorf("XZ filter outside delta/x86/LZMA2")
  };bo+=int(plen)
 }
'''+z[j:]
z=z.replace('if distance == 0 {\n\t\t\tinput', 'if distance == 0 && !bcj {\n\t\t\tinput',1)
i=z.index('\n\t\tck := b[checkAt');z=z[:i]+'\n if bcj{bcjInverse(raw,bcjStart)}\n'+z[i:]
s=s[:a]+z+s[b:]+'\n'+p.joinpath('bcj.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
