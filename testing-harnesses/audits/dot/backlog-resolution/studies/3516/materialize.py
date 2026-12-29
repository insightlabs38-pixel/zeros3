import pathlib,sys,subprocess,difflib,re
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old.replace('type SquashFSView struct {','type SquashFSView struct {\n fragmentMu sync.Mutex\n fragmentCache map[uint32][]byte\n fragmentOrder []uint32\n fragmentBytes int64',1)
# Replace only the fragment-table + decode sequence inside selected ReadAt.
a=s.index('b, e := v.table(v.fragmentTable, uint64(n.frag), 16)',s.index('func (f *SquashFSFile) ReadAt'));b=s.index('start := int64(n.fragAt)',a)
s=s[:a]+'''b,e:=v.squashFragment(n.frag)
 if e!=nil{return int(at-off),e}
 '''+s[b:]
s+='\n'+p.joinpath('cache.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
