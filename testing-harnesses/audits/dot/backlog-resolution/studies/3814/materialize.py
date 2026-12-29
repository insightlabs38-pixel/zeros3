import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
rep('carry        [3]byte','carry        [7]byte')
rep('// Complete aligned words only. Short suffixes are passed unchanged on finish.','''// New ARM64 and RISC-V filters use the exact independently verified
 // inverse prefix. RISC-V has 8-byte lookahead, retains at most seven bytes.
 if s.id==10 || s.id==11 {
   k:=0
   if s.id==10 {k=xzStreamARM64Inverse(s.scratch,s.position)} else {k=xzStreamRISCVInverse(s.scratch,s.position)}
   s.used=copy(s.carry[:],s.scratch[k:])
   s.position+=uint32(k)
   return s.scratch[:k]
 }
 // Complete aligned words only. Short suffixes are passed unchanged on finish.''')
rep('case 5, 7:\n\t\t\tif plen','case 5, 7, 10, 11:\n\t\t\tif plen')
rep('if s.position&3 != 0 {','if (id==11 && s.position&1!=0) || (id!=11 && s.position&3!=0) {')
s+='\n'+p.joinpath('arch.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
