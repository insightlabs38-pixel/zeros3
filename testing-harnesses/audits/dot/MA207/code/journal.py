from pathlib import Path
p=Path('work/zeros3.go');s=p.read_text()
a=s.index('func journalGroupFrames(');b=s.index('// A verified checkpoint',a)
f=s[a:b]
f=f.replace('func journalGroupFrames(body []byte, first uint64, count int, visit func(journalRecord)) bool {','''var ma207Mode int // local audit control

func journalGroupFrames(body []byte, first uint64, count int, visit func(journalRecord)) bool {
	return ma207FrameProof(body,first,count,visit,nil)
}
func ma207FrameProof(body []byte, first uint64, count int, visit func(journalRecord), cuts []uint32) bool {
	nbody:=len(body)''',1)
f=f.replace('''		body = body[end:]''','''		if cuts!=nil {
			cuts[i]=uint32(nbody-len(body))
			cuts[i+1]=uint32(int64(nbody-len(body))+end)
		}
		body = body[end:]''',1)
f=f.replace('func journalCheckGroup(b []byte, pos journalGroupPos, count int) (journalGroupPos, bool) {','''func journalCheckGroup(b []byte, pos journalGroupPos, count int) (journalGroupPos, bool) {
	return ma207GroupProof(b,pos,count,nil)
}
func ma207GroupProof(b []byte, pos journalGroupPos, count int, cuts []uint32) (journalGroupPos, bool) {''',1)
f=f.replace('!journalGroupFrames(b[journalGroupBegin:end-journalGroupFooter], pos.sequence+1, count, nil)','!ma207FrameProof(b[journalGroupBegin:end-journalGroupFooter], pos.sequence+1, count, nil, cuts)',1)
s=s[:a]+f+s[b:]
a=s.index('func scanJournalGroups(');b=s.index('func openGroupedJournal(',a)
f=s[a:b]
f=f.replace('var group []byte','var scratch []byte\n\tvar cuts []uint32',1)
x='''		if cap(group) < size {
			group = make([]byte, 0, size)
		}
		group = group[:size]
		if _, err := io.ReadFull(r, group); err != nil {
			return sc, pos, applyErr, err
		}
		next, ok := journalCheckGroup(group, pos, count)'''
y='''		var group []byte
		borrow:=(ma207Mode==1||ma207Mode==3)&&size<=r.Size()
		if borrow {
			var err error
			group,err=r.Peek(size)
			if err!=nil{
				if err==io.EOF&&len(group)>0{err=io.ErrUnexpectedEOF}
				return sc,pos,applyErr,err
			}
		} else {
			if cap(scratch)<size {scratch=make([]byte,size)}
			group=scratch[:size]
			if _,err:=io.ReadFull(r,group);err!=nil{return sc,pos,applyErr,err}
		}
		var bounds []uint32
		if (ma207Mode==2||ma207Mode==3)&&apply!=nil&&applyErr==nil {
			if cap(cuts)<count+1 {cuts=make([]uint32,count+1)}
			bounds=cuts[:count+1]
		}
		next,ok:=ma207GroupProof(group,pos,count,bounds)'''
assert x in f;f=f.replace(x,y,1)
x='''		if apply != nil && applyErr == nil {
			journalGroupFrames(group[journalGroupBegin:size-journalGroupFooter], pos.sequence+1, count, func(rec journalRecord) {'''
y='''		if bounds!=nil {
			body:=group[journalGroupBegin:size-journalGroupFooter]
			for i:=0;i<count&&applyErr==nil;i++ {
				frame:=body[bounds[i]:bounds[i+1]]
				rec:=journalRecord{seq:pos.sequence+uint64(i)+1,recType:frame[6],payload:frame[journalHeaderSize:len(frame)-4]}
				if keep{rec.payload=bytes.Clone(rec.payload)}
				applyErr=apply(rec)
			}
		} else if apply != nil && applyErr == nil {
			journalGroupFrames(group[journalGroupBegin:size-journalGroupFooter], pos.sequence+1, count, func(rec journalRecord) {'''
assert x in f;f=f.replace(x,y,1).replace('''		sc.Frames += count''','''		if borrow {r.Discard(size)}
		sc.Frames += count''',1)
p.write_text(s[:a]+f+s[b:])
