from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("TestMA4166FlattenRetiredBase","TestMA4192FlattenWithLiveSibling").replace("MA4166 family=","MA4192 family=").replace("MA4166 exact:","MA4192 exact:")
def once(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
once('ma4118Retire(t, l, 0, 1, 2)','ma4118Retire(t,l,0,1)')
once('beforeBytes, beforeBlocks, _ := ma4118Footprint(t, d)',
'''sharedBefore:=ma4192Shared(t,l,head,"stage-2.safetensors")
                        beforeBytes, beforeBlocks, _ := ma4118Footprint(t, d)''')
once('signed := gf2SignedReader(t, &authLab{t: t, dir: d, s: l.s})',
'''sharedAfter:=ma4192Shared(t,l,head,"stage-2.safetensors")
                        signed := gf2SignedReader(t, &authLab{t: t, dir: d, s: l.s})
                        older:=versions[2]
                        if !bytes.Equal(signed("stage-2.safetensors",0,0),older){t.Fatal("retained sibling whole differs")}
                        for _,o:=range small{
                          if !bytes.Equal(signed("stage-2.safetensors",o,4096),older[o:o+4096]){t.Fatal("retained sibling range differs",o)}
                        }''')
once('source_bytes=%d", family,','source_bytes=%d shared_stored_before=%d shared_stored_after=%d", family,')
once('tc0, h0, tc2, h2, source)','tc0,h0,tc2,h2,source,sharedBefore,sharedAfter)')
s+='''
func ma4192Shared(t *testing.T,l *repLab,a,b string)int{
    t.Helper()
    reach:=func(k string)map[[32]byte]repDepRole{
        e,_:=l.manifest(k)
        r:=repMustRoot(t,l.s,e.manifestUUID)
        source:=l.s.newRepSource(r.Descs,nil)
        defer source.close()
        graph,e2:=(&repEnv{Src:source,Limits:repProdLimits}).reachable(r.Rep)
        mustOK(t,e2)
        return graph.Role
    }
    x,y:=reach(a),reach(b)
    shared:=0
    for id,kind:=range x{
       if id!=repEmptySHA&&kind==repDepStored&&y[id]==repDepStored{shared++}
    }
    return shared
}
'''
b.write_text(s)
