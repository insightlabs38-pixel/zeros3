from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3344/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
q="lazy:=ma3344Mode.Load()==2"
assert s.count(q)==1
s=s.replace(q,"lazy:=ma3344Mode.Load()>=2")
q="""        f:=d.hdr.frames[j.i]
        j.buf=make([]byte,f.plen)"""
assert s.count(q)==1
s=s.replace(q,"""        f:=d.hdr.frames[j.i]
        if ma3344Mode.Load()==5 {
            if resident:=d.blob.ma3360VerifiedWholeSlice(f.poff,f.plen);resident!=nil{
                j.buf=resident
                ma3360Reused.Add(1)
                ma3360ScratchBytes.Add(f.plen)
                return true
            }
        }
        j.buf=make([]byte,f.plen)""")
s+='''
// ma3360VerifiedWholeSlice never borrows from restartable sparse spans.
// Callers may read the result but never modify it.
func (q *pieceSeq) ma3360VerifiedWholeSlice(off,n int64)[]byte {
    if q.lastI<0||q.c.sparse&&q.c.ranged||q.lastAt!=0||int64(len(q.last))!=q.pieces[q.lastI].Len||n<=0{
        return nil
    }
    lo:=off-q.offs[q.lastI]
    if lo<0||lo>int64(len(q.last))||n>int64(len(q.last))-lo{
        return nil
    }
    return q.last[lo:lo+n:lo+n]
}
var ma3360Reused,ma3360ScratchBytes atomic.Int64
'''
b.write_text(s)
