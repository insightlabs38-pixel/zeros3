import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
rep('position     uint32\n\tcarry        [3]byte','position     uint32\n\tmask, previous uint32\n\tcarry        [4]byte')
rep('// Complete aligned words only. Short suffixes are passed unchanged on finish.','// x86 uses a variable 5-byte instruction lookahead and retains up to four bytes.\n\tif s.id==4 {\n\t\tk:=s.inverseX86(s.scratch)\n\t\ts.used=copy(s.carry[:],s.scratch[k:]);return s.scratch[:k]\n\t}\n\t// Complete aligned words only. Short suffixes are passed unchanged on finish.')
rep('case 5, 7:\n\t\t\tif plen','case 4, 5, 7:\n\t\t\tif plen')
rep('if s.position&3 != 0 {','if id!=4 && s.position&3 != 0 {')
rep('s.id = byte(id)\n\t\tdefault:', 's.id = byte(id)\n\t\t\tif id==4 { s.previous=^uint32(4);if s.position-s.previous>5{s.previous=s.position-5} }\n\t\tdefault:')
s+='\n'+p.joinpath('inverse.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
