from pathlib import Path
p=Path('/tmp/zs-base207/zeros3.go')
s=p.read_text()
needle='func (s *Store) VolumeChanges(vol string, from, gen uint64, off int64, limit int) (out []VolumeRange, next int64, err error) {'
assert s.count(needle)==1
s=s.replace(needle,'''func (s *Store) VolumeChanges(vol string, from, gen uint64, off int64, limit int) (out []VolumeRange, next int64, err error) {
 return s.volumeChanges(vol,from,gen,off,limit,nil)
}

// volumeChangeSummary retains only the requested prefix of coalesced ranges.
// Input ranges are ascending, from the same native traversal as VolumeChanges.
type volumeChangeSummary struct {
 limit int
 ranges []VolumeRange
 pending VolumeRange
 count,bytes int64
}
func (s *volumeChangeSummary) flush(){
 if s.pending.Len==0{return}
 s.count++;s.bytes+=s.pending.Len
 if len(s.ranges)<s.limit{s.ranges=append(s.ranges,s.pending)}
 s.pending=VolumeRange{}
}
func (s *volumeChangeSummary) add(lo,hi int64){
 if lo>=hi{return}
 if s.pending.Len>0&&s.pending.Off+s.pending.Len>=lo{
  s.pending.Len=max(s.pending.Len,hi-s.pending.Off);return
 }
 s.flush();s.pending=VolumeRange{lo,hi-lo}
}

func (s *Store) volumeChanges(vol string, from, gen uint64, off int64, limit int, summary *volumeChangeSummary) (out []VolumeRange, next int64, err error) {''',1)
needle='''	emit := func(b0, b1 uint64) {
		if lo, hi := max(int64(b0)<<geo.blockLog, off), min(int64(b1)<<geo.blockLog, end); lo < hi {
			out = imgAddRange(out, lo, hi-lo)
		}
	}
	page := func() ([]VolumeRange, int64, error) {'''
assert s.count(needle)==1
s=s.replace(needle,'''	common := min(a.root.Size,b.root.Size)
	emit := func(b0, b1 uint64) {
		if lo, hi := max(int64(b0)<<geo.blockLog, off), min(int64(b1)<<geo.blockLog, end); lo < hi {
            if summary!=nil{summary.add(lo,min(hi,common))}else{out=imgAddRange(out,lo,hi-lo)}
		}
	}
	page := func() ([]VolumeRange, int64, error) {
        if summary!=nil{
            // The size difference is an unconditional final interval. The
            // scan was clipped to common, so this merges exactly like imgUnion.
            summary.add(max(common,off),end)
            summary.flush()
            return nil,0,nil
        }''',1)
# Prevent any future caller from passing incompatible output pagination.
needle='''	if from == 0 || off < 0 {
		return nil, 0, fmt.Errorf("%w: changes are asked from a generation and an offset", errVolumeArgument)
	}'''
assert s.count(needle)==1
s=s.replace(needle,needle+'''
    if summary!=nil && limit!=0{return nil,0,fmt.Errorf("%w: summary requires complete traversal",errVolumeArgument)}
''',1)
needle='''				var l []VolumeRange
				if l, _, err = s.VolumeChanges(m.ID, was.Generation, m.Generation, 0, 0); err != nil {
					break
				}
				for _, r := range l {
					x.Differ += r.Len
				}
				if x.Changed = int64(len(l)); len(l) == 0 && !x.Resized {
					x.Status = "equal" // another generation of the same state
				}
				x.Ranges, x.More = l[:min(len(l), limit)], len(l) > limit'''
assert s.count(needle)==1
s=s.replace(needle,'''				summary:=volumeChangeSummary{limit:limit,ranges:[]VolumeRange{}}
                if _,_,err=s.volumeChanges(m.ID,was.Generation,m.Generation,0,0,&summary);err!=nil{break}
                x.Differ,x.Changed=summary.bytes,summary.count
                if summary.count==0&&!x.Resized{x.Status="equal"}
                x.Ranges,x.More=summary.ranges,summary.count>int64(limit)''',1)
Path('/tmp/zs-resume/studies/1749/modified.go.txt').write_text(s)
