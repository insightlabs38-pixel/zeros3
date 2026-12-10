from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
rep('''func (m *repZSmatchModel) decode(r io.ByteReader, v *repZSblockView, n int) ([]repZSseqRec, error) {
	trip := make([]repZSseqRec, n)''','''func (m *repZSmatchModel) decode(r io.ByteReader, v *repZSblockView, n int) ([]repZSseqRec,error){
 return m.decodeInto(r,v,n,nil)
}
func (m *repZSmatchModel) decodeInto(r io.ByteReader, v *repZSblockView, n int, trip []repZSseqRec) ([]repZSseqRec, error) {
	if cap(trip)<n{trip=make([]repZSseqRec,n)}else{trip=trip[:n]}''')
rep('''func repZSreadTriples(r io.ByteReader, n int) ([]repZSseqRec, error) {
	trip := make([]repZSseqRec, n)''','''func repZSreadTriples(r io.ByteReader, n int)([]repZSseqRec,error){
 return repZSreadTriplesInto(r,n,nil)
}
func repZSreadTriplesInto(r io.ByteReader, n int,trip []repZSseqRec) ([]repZSseqRec, error) {
	if cap(trip)<n{trip=make([]repZSseqRec,n)}else{trip=trip[:n]}''')
rep('type repZSreplayFrame struct {','var ma814Mode int\n\ntype repZSreplayFrame struct {\n scratch []repZSseqRec')
rep('trip, err = rf.model.decode(units, v, int(k.NSeq))','''if ma814Mode&1!=0{
					trip,err=rf.model.decodeInto(units,v,int(k.NSeq),rf.scratch)
					if err==nil{rf.scratch=trip}
				}else{
					trip,err=rf.model.decode(units,v,int(k.NSeq))
				}''')
rep('trip, err = repZSreadTriples(units, int(k.NSeq))','''if ma814Mode&2!=0{
					trip,err=repZSreadTriplesInto(units,int(k.NSeq),rf.scratch)
					if err==nil{rf.scratch=trip}
				}else{
					trip,err=repZSreadTriples(units,int(k.NSeq))
				}''')
p.unlink();p.write_text(s)
