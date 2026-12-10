from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
rep('''	// restarts lists the stream offsets a range can start at without lead-in, and the smallest worthwhile piece
	// of a range split across workers.
	restarts() ([]int64, int64)''','''	// nextRestart returns the first legal restart at or after off.
	nextRestart(off int64) (int64, bool)
	minPiece() int64''')
rep('''	restarts, minPiece := sk.restarts()
	minPiece = cmp.Or(repSeekMinPiece, minPiece)''','''	minPiece := cmp.Or(repSeekMinPiece, sk.minPiece())''')
rep('''		i, _ := slices.BinarySearch(restarts, next)
		if i == len(restarts) || restarts[i] >= off+n-minPiece/2 {
			break
		}
		cuts, next = append(cuts, restarts[i]), restarts[i]+target''','''		at,ok:=sk.nextRestart(next)
		if !ok || at>=off+n-minPiece/2 {
			break
		}
		cuts,next=append(cuts,at),at+target''')
rep('func (z *gzSeek) restarts() ([]int64, int64) { return z.rs, 256 << 10 }','''func (z *gzSeek) minPiece() int64 {return 256<<10}
func (z *gzSeek) nextRestart(off int64)(int64,bool){
 i,_:=slices.BinarySearch(z.rs,off)
 if i==len(z.rs){return 0,false}
 return z.rs[i],true
}''')
rep('	rs     []int64 // block offsets\n','')
rep('func (z *zsSeek) restarts() ([]int64, int64) { return z.rs, 512 << 10 }','''func (z *zsSeek) minPiece() int64{return 512<<10}
func (z *zsSeek) nextRestart(off int64)(int64,bool){
 // Segments already contain the sorted block starts. Skip only frame
 // header, checksum, and skippable-frame pieces, which aren't restarts.
 i:=sort.Search(len(z.segs),func(i int)bool{return z.segs[i].off>=off})
 for i<len(z.segs)&&z.segs[i].block<0{i++}
 if i==len(z.segs){return 0,false}
 return z.segs[i].off,true
}''')
rep('''	for _, sg := range segs {
		if sg.block >= 0 {
			z.rs = append(z.rs, sg.off)
		}
	}
	if reach != nil && !zsIgnoreReach''','''	if reach != nil && !zsIgnoreReach''')
p.unlink();p.write_text(s)
