import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
if '\n\t"hash"\n' not in s:
 assert s.count('\t"hash/crc32"\n')==1;s=s.replace('\t"hash/crc32"\n','\t"hash"\n\t"hash/crc32"\n',1)
s+='\n'+p.joinpath('sparse.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
