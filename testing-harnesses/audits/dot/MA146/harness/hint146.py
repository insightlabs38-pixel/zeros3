#!/usr/bin/env python3
"""Read-only lab candidate: preserve the full CAS proof and give it a physical hint."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
scope=sys.argv[3]
assert scope in ("all","remote")
a=s.index("type packProofScratch struct {");b=s.index("// Keep at most",a)
old=s[a:b]
s=s[:a]+'''type packProofWindow struct {
    st *packState
    pack int32
    start int64
    endIndex int
    data []byte
}

'''+old.replace("stored  []byte","stored  []byte\n    window *packProofWindow",1)+s[b:]
assert "window *packProofWindow" in s
a=s.index("func (st *packState) readPackedRecord(");b=s.index("// decodePackPayload turns",a)
x=s[a:b]
start=x.index("size := packRecordHeaderSize");end=x.index("if !t0.IsZero()",start)
x=x[:start]+'''size := packRecordHeaderSize + int(loc.stored)
    off := int64(loc.off)-packRecordHeaderSize
    var buf []byte
    var borrowed *packProofWindow
    if proof!=nil && proof.window!=nil {
        w:=proof.window
        at:=off-w.start
        if w.st==st && w.pack==loc.pack && at>=0 && at+int64(size)<=int64(len(w.data)) {
            buf=w.data[int(at):int(at)+size]
            borrowed=w
        }
    }
    if borrowed==nil {
        if proof == nil {
            buf = make([]byte, size)
        } else {
            buf = packProofBuffer(&proof.stored, size, packRecordHeaderSize)
        }
        if _, err := f.ReadAt(buf, off); err != nil {
            h.close()
            return nil, fmt.Errorf("pack: reading chunk %x: %w", sum, err)
        }
    }
    '''+x[end:]
a0=x.index("if [packRecordHeaderSize]byte");b0=x.index("if deferRawHash",a0)
x=x[:a0]+'''if [packRecordHeaderSize]byte(buf[:packRecordHeaderSize]) != want {
        if borrowed!=nil {
            return st.retryPackedProofWindow(sum,loc,h,tr,deferRawHash,proof,borrowed)
        }
        if !f.refetch(buf, off, func() bool {
            return [packRecordHeaderSize]byte(buf[:packRecordHeaderSize]) == want
        }) {
            return nil, fmt.Errorf("pack: record header for chunk %x disagrees with the index", sum)
        }
    }
    '''+x[b0:]
needle="if err != nil && f.refetch(buf,"
assert x.count(needle)==1
x=x.replace(needle,'''if err!=nil && borrowed!=nil {
        return st.retryPackedProofWindow(sum,loc,h,tr,deferRawHash,proof,borrowed)
    }
    '''+needle)
x+='''// A grouped read is only a hint. Suspect bytes make the original single-record
// path own the retry, including remote invalidation and duplicate selection.
func (st *packState) retryPackedProofWindow(sum [32]byte,loc packLoc,h *packHandles,tr *packTrace,deferRawHash bool,proof *packProofScratch,w *packProofWindow) ([]byte,error) {
    proof.window=nil
    data,err:=st.readPackedRecord(sum,loc,h,tr,deferRawHash,proof)
    proof.window=w
    return data,err
}

'''
s=s[:a]+x+s[b:]
a=s.index("func (s *Store) checkChunksParallel(");b=s.index("// materializeChunkMaps",a)
x=s[a:b]
x=x.replace("order := make([]uint32, n)","""order := make([]uint32, n)
    type pos struct {pack,span uint32; off uint64}
    var where []pos
    var initial *packState""",1)
old='''type pos struct {
			pack uint32
			off  uint64
		}
		where := make([]pos, n)
		st := s.packSnap()'''
assert old in x
x=x.replace(old,"where = make([]pos, n)\n        st := s.packSnap();initial=st",1)
needle="where[i] = pos{uint32(loc.pack) + 1, loc.off}"
assert needle in x
x=x.replace(needle,'''p:=pos{pack:uint32(loc.pack)+1,off:loc.off}
                if !st.packs[loc.pack].open {
                    p.span=uint32(packRecordHeaderSize)+loc.stored
                }
                where[i]=p''')
needle="i := order[k]"
assert x.count(needle)==1
gate="" if scope=="all" else " && remoteBodyAt(initial.packs[where[order[k]].pack-1].path)!=nil"
x=x.replace(needle,'''if initial!=nil && (h.proof==nil||h.proof.window==nil||k>=h.proof.window.endIndex) {
                if h.proof!=nil&&h.proof.window!=nil {h.proof.window.st=nil}
                first:=where[order[k]]
                if testHook==nil && (s.packTrace==nil || s.packTrace.OnRecord==nil) && s.packSnap()==initial && first.span!=0'''+gate+'''{
                    lo:=int64(first.off)-packRecordHeaderSize
                    hi:=lo+int64(first.span)
                    end:=k+1
                    for limit:=min(n,(k/block+1)*block);end<limit;end++{
                        next:=where[order[end]]
                        at:=int64(next.off)-packRecordHeaderSize
                        if next.pack!=first.pack||next.span==0||at!=hi||at+int64(next.span)-lo>256<<10{break}
                        hi=at+int64(next.span)
                    }
                    if end>k+1{ h.proofWindowLoad(initial,int32(first.pack-1),lo,hi,end) }
                }
            }
            '''+needle,1)
x+='''func (h *packHandles) proofWindowLoad(st *packState,pack int32,lo,hi int64,end int) {
    f,e:=h.open(st,pack)
    if e!=nil{return}
    if h.proof==nil {h.proof=&packProofScratch{}}
    if h.proof.window==nil {h.proof.window=&packProofWindow{}}
    w:=h.proof.window
    n:=int(hi-lo)
    if cap(w.data)<n {
        size:=64<<10
        for size<n {size<<=1}
        w.data=make([]byte,size)
    }
    w.data=w.data[:n]
    w.endIndex=end
    if _,e=f.ReadAt(w.data,lo);e!=nil{h.close();return}
    w.st,w.pack,w.start=st,pack,lo
}

'''
s=s[:a]+x+s[b:]
Path(sys.argv[2]).write_text(s)
