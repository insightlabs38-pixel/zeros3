from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
a=s.index('func (s *Store) planHistoryRemoval(')
b=s.index('// histPending',a)
s=s[a:b].replace('planHistoryRemoval(', 'ma1323PlanHistoryRemoval(',1)
i=s.index('\t\told, ok := pending[ck]')
j=s.index('\n\t}\n\t// A digest',i)
s=s[:i]+'''        old, ok := pending[ck]
        var kept []*historyVersionEntry
        var gone [][32]byte
        if ok {
            kept, gone = ma1323SplitRows(old, drop)
        } else {
            kept, gone, err = s.ma1323FindAndSplit(ck, drop)
            if err != nil {return nil, 0, err}
        }
        if len(gone) != 0 {
            removed += len(gone)
            pending[ck] = kept
            changes = append(changes, change{ck, kept, gone})
        }'''+s[j:]
helpers='''func ma1323SplitRows(old []*historyVersionEntry, drop map[string]bool) ([]*historyVersionEntry, [][32]byte) {
    kept := make([]*historyVersionEntry,0,len(old))
    var gone [][32]byte
    for _, h := range old {
        if drop[h.versionID] {
            gone=append(gone,h.manifestSHA256)
        } else {
            kept=append(kept,h)
        }
    }
    return kept,gone
}

func (s *Store) ma1323FindAndSplit(ck string, drop map[string]bool) ([]*historyVersionEntry, [][32]byte, error) {
    ns := &s.ns
    if ns.damaged != nil {return nil,nil,ns.damaged}
    if l,ok:=ns.histMut.find(ck);ok {
        k,g:=ma1323SplitRows(l,drop)
        return k,g,nil
    }
    if ns.histFrozen!=nil {
        if l,ok:=ns.histFrozen.find(ck);ok {
            k,g:=ma1323SplitRows(l,drop)
            return k,g,nil
        }
    }
    payload,ok,e:=ns.hist.get(ck)
    if e!=nil||!ok {return nil,nil,ns.fail(e)}
    cursor,e:=newNSHistoryCursor(payload,ns.hist.g.strs)
    if e!=nil {return nil,nil,ns.fail(e)}
    // Missing selected IDs only make the survivor slice grow. Read
    // and validate every original row, including rows not retained.
    kept:=make([]*historyVersionEntry,0,max(0,cursor.total-len(drop)))
    var gone [][32]byte
    for cursor.left!=0 {
        var w nsHistoryWire
        if e:=cursor.next(&w);e!=nil {return nil,nil,ns.fail(e)}
        // Compare the same decoded text as historyVersionEntry.versionID.
        // No canonicalization of the caller's ID aliases is introduced.
        id:=w.id
        var tmp [36]byte
        if w.binaryID(){id=nsAppendUUID(tmp[:0],id)}
        if drop[string(id)] {
            var sha [32]byte
            copy(sha[:],w.digest)
            gone=append(gone,sha)
        } else {kept=append(kept,w.reify())}
    }
    return kept,gone,nil
}
'''
(p/'src/ma1323_trial_test.go').write_text('package main\n\n'+s+helpers)
