import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text();assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13';out=s
changes=[('''func (s *Store) newMapAhead(p *remotePlanner, geo volGeo, tree volRef, whole bool) *mapAhead {
	if p == nil''','''func (s *Store) newMapAhead(p *remotePlanner, geo volGeo, tree volRef, whole bool) *mapAhead {
    return s.newMapAheadMode(p,geo,tree,whole,false)
}

// A full unique closure visits equal subtree identities once. Its remote
// lookahead keeps the same first-occurrence order without expanding repeats.
func (s *Store) newMapAheadMode(p *remotePlanner,geo volGeo,tree volRef,whole,unique bool)*mapAhead{
	if p == nil'''),('''		if level = slices.Concat(below...); len(level) == 0 || len(level) > mapAheadLeaves || !whole && len(level) > mapAheadPart {
			return nil
		}''','''        if unique {
            next:=make([]volRef,0,len(level));seen:=make(map[volRef]struct{},len(level));capLeaves:=mapAheadLeaves;if !whole{capLeaves=mapAheadPart}
            for _,kids:=range below{for _,ref:=range kids{if _,ok:=seen[ref];ok{continue};if len(next)>=capLeaves{return nil};seen[ref]=struct{}{};next=append(next,ref)}}
            level=next
        } else {level=slices.Concat(below...)}
        if len(level)==0||len(level)>mapAheadLeaves||!whole&&len(level)>mapAheadPart{return nil}'''),('''out, err := s.volNeedsOf(r, base, map[[32]byte]bool{})''','''out, err := s.volNeedsOfMode(r, base, map[[32]byte]bool{},base==nil)'''),('''func (s *Store) volNeedsOf(r, base *VolumeRoot, nodes map[[32]byte]bool) ([]bundleChunkDesc, error) {
	var out []bundleChunkDesc''','''func (s *Store) volNeedsOf(r, base *VolumeRoot, nodes map[[32]byte]bool) ([]bundleChunkDesc, error) {
    return s.volNeedsOfMode(r,base,nodes,false)
}

func (s *Store) volNeedsOfMode(r,base *VolumeRoot,nodes map[[32]byte]bool,unique bool)([]bundleChunkDesc,error){
    unique=unique&&base==nil
    var seen map[volRef]struct{}
    if unique{seen=make(map[volRef]struct{})}
	var out []bundleChunkDesc'''),('''ahead := s.newMapAhead(p, r.geo, r.tree, base == nil)''','''ahead := s.newMapAheadMode(p, r.geo, r.tree, base == nil,unique)'''),('''walk = func(ref volRef, at uint64) error {
		have, err := bv.nodeAt(int(ref.level), at)''','''walk = func(ref volRef, at uint64) error {
        if unique{if _,ok:=seen[ref];ok{return nil};seen[ref]=struct{}{}}
		have, err := bv.nodeAt(int(ref.level), at)''')]
for a,b in changes:assert out.count(a)==1,a;out=out.replace(a,b)
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';out=subprocess.check_output([gofmt],input=out,text=True);pathlib.Path('studies/3651/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),'a/zeros3.go','b/zeros3.go')))
