import pathlib,difflib,sys,subprocess
p=pathlib.Path(__file__).parent;base=pathlib.Path(sys.argv[1]);old=base.read_text();s=old
a='''\tif meta.index(5) >= 0 {
\t\tvar kvs []*tcFields'''
b='''    // For a row-only subset, the original file-wide geographic promises
    // are no longer exact. Keep both metadata representations coherent.
    if len(kept)==len(names) && len(groups)!=len(all) {
        renamedGeo:=false;for name,to:=range m.rename{renamedGeo=renamedGeo||to!=""&&to!=name}
        if !renamedGeo {if e:=pqUpdateRowSubsetGeo(meta,newGroups,have,schema);e!=nil{return nil,0,e}}
    }
\tif meta.index(5) >= 0 {
\t\tvar kvs []*tcFields'''
assert s.count(a)==1;s=s.replace(a,b)
s+='\n'+p.joinpath('geo.go.txt').read_text()
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'
s=subprocess.check_output([gofmt],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
