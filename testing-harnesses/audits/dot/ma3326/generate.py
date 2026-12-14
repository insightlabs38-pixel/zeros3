from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='''		c := &changes[i]
		live := map[[32]byte]bool{}'''
assert s.count(q)==1
s=s.replace(q,'''		c := &changes[i]
        arm:=ma3326Arm.Load()
        if arm==2 || arm==1&&len(c.gone)<=8 {
            cur,ferr:=s.objFindCK(c.ck)
            if ferr!=nil {
                c.gone=[][32]byte{{}}
            }else{
                var sha [32]byte
                if cur!=nil{sha=cur.manifestSHA256}
                c.gone=ma3326Retire(c.kept,c.gone,sha,arm)
            }
            continue
        }
		live := map[[32]byte]bool{}''')
s+='''
var ma3326Arm atomic.Int32
func ma3326Retire(kept []*historyVersionEntry,gone [][32]byte,cur [32]byte,arm int32)[][32]byte {
    switch arm{
    case 1:
        out:=gone[:0]
        for _,sha:=range gone{
            if sha==([32]byte{}) {out=append(out,sha);continue}
            if sha==cur{continue}
            found:=false
            for _,h:=range kept{
                if h.manifestSHA256==sha{found=true;break}
            }
            if !found{out=append(out,sha)}
        }
        return out
    case 2:
        // Only retired candidates need membership state, not all kept rows.
        witness:=make(map[[32]byte]bool,len(gone))
        for _,sha:=range gone{if sha!=([32]byte{})&&sha!=cur {witness[sha]=false}}
        pending:=len(witness)
        for _,h:=range kept{
            if pending==0{break}
            if found,ok:=witness[h.manifestSHA256];ok&&!found {
                witness[h.manifestSHA256]=true
                pending--
            }
        }
        out:=gone[:0]
        for _,sha:=range gone{
            if sha==([32]byte{})||sha!=cur&&!witness[sha]{out=append(out,sha)}
        }
        return out
    default:
        live:=map[[32]byte]bool{cur:true}
        for _,h:=range kept{live[h.manifestSHA256]=true}
        out:=gone[:0]
        for _,sha:=range gone{if !live[sha] || sha==([32]byte{}){out=append(out,sha)}}
        return out
    }
}
'''
b.write_text(s)
