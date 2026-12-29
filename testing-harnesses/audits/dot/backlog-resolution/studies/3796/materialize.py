import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
a=s.index('func (r *VolumeReader) writeAndroidSparse(');b=s.index('func ',a+100) if False else len(s)
# Existing exporter is the verified exact dependency tail; retain common memo,
# emission, checksum and error logic. Insert only a candidate scan branch.
f=s[a:]
needle='scratch := make([]byte, min(int64(64<<10), bs))\n\tscan := func('
assert f.count(needle)==1
pref='''scratch := make([]byte, min(int64(64<<10), bs))
 // Bounded metadata-only discovery. Ordinary small and nonperiodic layouts
 // retain the original path. Any uncertain map falls back before output.
 var periodic []androidSparsePeriod
 if size>=64<<20 && ctx.Err()==nil {
  var p []androidSparsePeriod
  var e error
  func(){defer r.s.beginRead()();p,_,e=androidSparsePeriodSummary(r.root.geo,r.view.tree.ref,r.view.node,4096,1<<14,r.view.tree.data,r.view.tree.zero)}()
  if e==nil {for _,run:=range r.view.runs{p,e=androidSparsePeriodOverlay(p,run,r.root.geo,1<<14);if e!=nil{break}}}
  if e==nil {
   end:=0
   for i:=range p{if p[i].lo>=uint64(size){break};p[i].hi=min(p[i].hi,uint64(size));end++}
   p=p[:end]
   for _,q:=range p{if q.kind==volData&&q.clen>=4&&q.hi-q.lo>=max(uint64(block)*8,uint64(q.clen)*8){periodic=p;break}}
  }
 }
 scan := func('''
f=f.replace(needle,pref)
needle='e := r.Extents(func(ext VolumeExtent) error {'
assert f.count(needle)==1
f=f.replace(needle,'if periodic!=nil {\n'+p.joinpath('scan.go.txt').read_text()+'\n}\n'+needle,1)
s=s[:a]+f+'\n'+p.joinpath('period.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
