from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='''		c := &changes[i]
		live := map[[32]byte]bool{}'''
assert s.count(q)==1
s=s.replace(q,'''		c := &changes[i]
        // If few digests were retired, do not index every survivor merely to
        // test that small set. Dense removals keep the incumbent procedure.
        if len(c.gone)==1 || len(c.kept)>=16&&len(c.gone)<=len(c.kept)/2 {
            cur,ferr:=s.objFindCK(c.ck)
            if ferr!=nil {
                c.gone=[][32]byte{{}} // unknown current root: use the same wholesale sentinel
            }else{
                var sha [32]byte
                if cur!=nil{sha=cur.manifestSHA256}
                c.gone=filterSmallRetiredHistory(c.kept,c.gone,sha)
            }
            continue
        }
		live := map[[32]byte]bool{}''')
i=s.index("\n// histPending",s.index("func (s *Store) planHistoryRemoval("))
s=s[:i]+'''
// filterSmallRetiredHistory retains the order and multiplicity of purge notes,
// keeping the all-zero sentinel, but marks liveness only for purge candidates.
func filterSmallRetiredHistory(kept []*historyVersionEntry,gone [][32]byte,cur [32]byte)[][32]byte {
    if len(gone)==1 {
        sha:=gone[0]
        if sha==([32]byte{}){return gone}
        if sha==cur{return gone[:0]}
        for _,h:=range kept {
            if h.manifestSHA256==sha{return gone[:0]}
        }
        return gone
    }
    witness:=make(map[[32]byte]bool,len(gone))
    for _,sha:=range gone{if sha!=([32]byte{})&&sha!=cur{witness[sha]=false}}
    pending:=len(witness)
    for _,h:=range kept{
        if pending==0{break}
        if found,ok:=witness[h.manifestSHA256];ok&&!found{
            witness[h.manifestSHA256]=true
            pending--
        }
    }
    out:=gone[:0]
    for _,sha:=range gone{
        if sha==([32]byte{})||sha!=cur&&!witness[sha]{out=append(out,sha)}
    }
    return out
}
'''+s[i:]
b.write_text(s)
