from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
rep('recs=append(recs,owned...)','''if ma1794Arm==1||ma1794Arm==3 {recs=owned}else{recs=append(recs,owned...)}''')
rep('''var segRecs []segRecord
	for _, it := range items {''','''var segRecs []segRecord
 if ma1794Arm==1||ma1794Arm==3 {
  n:=0
  for _,it:=range items{n+=len(it.r.seg)}
  segRecs=make([]segRecord,0,n+1)
 }
	for _, it := range items {''')
rep('''all := make([]segRecord, 0, len(recs)+1)
	all = append(all, recs...)''','''all:=recs
 if ma1794Arm!=1&&ma1794Arm!=3{
  all=make([]segRecord,0,len(recs)+1)
  all=append(all,recs...)
 }''')
rep('''func (m *segMgr) idleBuf() {
	if b := m.wbuf; b != nil {''','''func (m *segMgr) idleBuf() {
 if (ma1794Arm==2||ma1794Arm==3)&&cap(m.wbuf)<=64<<10{return}
	if b := m.wbuf; b != nil {''')
s+='\nvar ma1794Arm int\n'
p.write_text(s)
