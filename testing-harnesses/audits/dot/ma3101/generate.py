from pathlib import Path
import sys
base=Path(sys.argv[1]).read_text()
i=base.index("var ma3085Arm ")
j=base.index("\n// commitObjectRootSerial",i)
block=base[i:j]
s=block.index("func (s *Store) ma3085Stock(")
l=block.index("func (s *Store) ma3089Lean(",s)
g=block.index("func (s *Store) ma3089Guard(",l)
stock=block[s:l]
lean=block[l:g]
a='''			hist, err := s.histPrepare(r.bucket, r.key, prev, prior, seen)
			if err != nil {
				r.err = fmt.Errorf("commit: reading history: %w", err)
				continue
			}'''
b='''			var hist *histPending
			if prev != nil {
				var err error
				hist, err = s.histPrepareCK(ck, prev, cur.manifestSHA256, prior, seen)
				if err != nil {
					r.err = fmt.Errorf("commit: reading history: %w", err)
					continue
				}
			}'''
assert stock.count(a)==1
typed=stock.replace("ma3085Stock(","ma3101Typed(",1).replace(a,b)
a='''                hist,err=s.histPrepare(r.bucket,r.key,prev,prior,p!=nil)'''
b='''                var ck string
                if p!=nil{ck=p.ck}else{ck=nsKey(r.bucket,r.key)}
                hist,err=s.histPrepareCK(ck,prev,cur.manifestSHA256,prior,p!=nil)'''
assert lean.count(a)==1
reused=lean.replace("ma3089Lean(","ma3101Reused(",1).replace(a,b)
entry='''var ma3085Arm atomic.Uint32
func (s *Store) runRootCommits(req []*rootCommitReq) {
    switch ma3085Arm.Load(){
    case 1:s.ma3101Typed(req)
    case 3:s.ma3101Reused(req)
    case 4:s.ma3089Lean(req)
    default:s.ma3085Stock(req)
    }
}
'''
Path(sys.argv[2]).write_text(base[:i]+entry+stock+typed+lean+reused+base[j:])
t=Path(sys.argv[3]).read_text().replace("MA3089","MA3101")
a='orders:=[5][4]uint32{{0,1,2,3},{3,2,0,1},{1,0,3,2},{2,3,1,0},{0,2,1,3}}'
assert a in t
t=t.replace(a,'orders:=[5][5]uint32{{0,1,2,3,4},{4,2,3,1,0},{1,0,4,3,2},{2,3,1,4,0},{0,4,2,1,3}}').replace('[]uint32{1,2,3}','[]uint32{1,2,3,4}')
t=t.replace('group members=37000','group members=46250')
Path(sys.argv[4]).write_text(t)
