from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (g *rgGraph) keepOpt(');b=s.index('switch r.Form {\n\tcase authFormPin:',a);q=s[a:b]
i=q.index('chunks, err := g.s.authRecordChunks(r)')
q=q[:i]+'''seen := map[int32]bool{}
    add := func(sum [32]byte, length int64) {
        id, ok := g.cid[sum]
        if !ok {
            id = g.comp(sum, length, g.s.physChunk(sum, length, map[[32]byte]int64{}, g.pol.PriceCurrentStorage))
        }
        o.pieces = append(o.pieces,id)
        if !seen[id] {
            seen[id] = true
            o.comps = append(o.comps,id)
        }
    }
    if r.Form == authFormRep {
        chunks, err := g.s.authRecordChunks(r)
        if err != nil {
            return nil, err
        }
        for _, c := range chunks {
            sum, _ := decodeHexSHA256(c.SHA256)
            add(sum,c.Length)
        }
    } else {
        // Pin/delta records hold typed identities already. Preserve their
        // order and the same first-seen current/repacked physical prices.
        for _, p := range r.Pieces {
            add(p.SHA,p.Len)
        }
    }
    '''
p.write_text(s[:a]+q+s[b:])
