from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2745','MA2746')
s=s.replace('const n=4608','const n=2304').replace('const n = 4608','const n = 2304')
a='''	var moved [][]byte'''
if a not in s:a=' var moved [][]byte'
assert s.count(a)==1
s=s.replace(a,'''	// Repeated valid generations accumulate old sequence rosters.
	for g:=uint64(2);g<=5;g++ {
		var history [][]byte
		for i:=0;i<n;i++{
			k:=ma2744Digest(i)
			w,ok:=want[k]
			if !ok || i%100 < ratio { continue }
			rec,e:=unmarshalAuthRecord(w);mustOK(t,e)
			rec.Gen=g
			d,e:=rec.marshal();mustOK(t,e)
			history=append(history,agFrame(agRecordFrame,d));want[k]=d
		}
		add(history)
	}
	var moved [][]byte''',1)
s=s.replace('agTomb(k, 2)','agTomb(k, 6)').replace('agTomb(k,2)','agTomb(k,6)')
s=s.replace('func TestMA2746GroupedCarryMemory','func TestMA2746GroupedHistoryScan')
Path(sys.argv[2]).write_text(s)
