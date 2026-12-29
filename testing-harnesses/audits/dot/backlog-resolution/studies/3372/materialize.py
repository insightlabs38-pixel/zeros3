import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
# Insert only in image original preservation, after existing original writer setup.
one('res := &ImageOriginal{Volume: vol, Note: note}\n\tclones := imgClones{}','res := &ImageOriginal{Volume: vol, Note: note}\n clones:=imgClones{}\n var virtualReader VolumeDevice;var virtualRanges []imgVirtualOriginalRange;var virtualAt int;var virtualBlock int64;var virtualGen uint64;var virtualBuf []byte\n if f.virtual!=nil {virtualGen=gens[st.id];if virtualGen==0{return nil,imgBad(f.name,"standalone original lacks captured state")};g,e:=to.show(disk,virtualGen);if e!=nil{return nil,e};if g.Size!=st.size{return nil,imgBad(f.name,"standalone original captured geometry")};virtualReader,e=to.reader(disk,virtualGen);if e!=nil{return nil,e};defer virtualReader.Close();virtualRanges,e=st.virtualOriginalRanges();if e!=nil{return nil,e};if g.Block==volDefaultBlock{virtualBlock=volDefaultBlock};virtualBuf=make([]byte,imgIO)}')
one('h.Write(p)\n\t\tend := at + int64(len(p))\n\t\tfor i, r := range out {','h.Write(p)\n if virtualReader!=nil{if e:=imgVirtualOriginalCompare(virtualReader,virtualRanges,&virtualAt,at,p,virtualBuf,virtualBlock,virtualGen,clones,res);e!=nil{return nil,e}}\n end := at + int64(len(p))\n\t\tfor i, r := range out {')
s+='\n'+p.joinpath('original.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
