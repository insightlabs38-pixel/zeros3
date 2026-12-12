from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) reconEstimate(');b=s.index('// selectPacks adds',a)
q=s[a:b]
sw='func (s *Store) reconEstimate(f *reconFamily, order [][32]byte) (now, planned float64) {'
assert q.count(sw)==1
new=q.replace(sw,'func (s *Store) ma1715Estimate(f *reconFamily, order [][32]byte) (now, planned float64) {')
i=new.index('	cur := ');j=new.index('	var a, b int',i)
new=new[:i]+'''	type extent struct { pack,first,last int64 }
	type record struct {
		now,planned extent
		hasPlan bool
		stored,logical int64
	}
	where:=make(map[[32]byte]record,len(f.pieces))
	for sha:=range f.pieces {
		if l,ok:=st.lookup(sha);ok {
			off:=int64(l.off)
			row:=record{now:extent{int64(l.pack),(off-packRecordHeaderSize)>>reconWindow,(off+int64(l.stored)-1)>>reconWindow},stored:int64(l.stored),logical:int64(l.logical)}
			where[sha]=row
		}
	}
	var vpack, voff, vlog int64 = 0, 0, defaultPackTargetBytes
	for _,sha:=range order {
		row,ok:=where[sha]
		if !ok {
			// The incumbent accepts order entries outside f.pieces, and
			// still accounts for their effect on subsequent planned spans.
			l,found:=st.lookup(sha)
			if !found{continue}
			row.stored,row.logical=int64(l.stored),int64(l.logical)
		}
		if vlog >= defaultPackTargetBytes {
			vpack, voff, vlog = vpack-1, packHeaderSize, 0
		}
		row.planned=extent{vpack,voff>>reconWindow,(voff+packRecordHeaderSize+row.stored-1)>>reconWindow}
		// An entry only in order must be eligible in the planned metric
		// and remain absent in the current metric.
		if !ok { row.now=extent{first:1,last:0} }
		row.hasPlan=true
		where[sha]=row
		voff += packRecordHeaderSize + row.stored
		vlog += row.logical + packRecordHeaderSize
	}
	ws:=map[win]bool{}
	count:=func(planned bool, got [][32]byte)int {
		clear(ws)
		for _,sha:=range got {
			row,ok:=where[sha]
			if !ok||planned&&!row.hasPlan {continue}
			e:=row.now
			if planned {e=row.planned}
			for w:=e.first;w<=e.last;w++ {ws[win{e.pack,w}]=true}
		}
		return len(ws)
	}
'''+new[j:]
new=new.replace('count(cur, got)','count(false, got)').replace('count(plan, got)','count(true, got)')
p.write_text(s[:b]+new+s[b:])
