from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("TestMA4148InterleavedBaseExpiry","TestMA4166FlattenRetiredBase")
def put(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
put('for _, schedule := range []string{"prune-before", "prune-after"} {','for _, schedule := range []string{"prune-after"} {')
put('for policy := range 4 {','for _, flatten := range []bool{false,true} {\n                policy:=2')
put('t.Run(fmt.Sprintf("%s/%d", schedule, policy),','t.Run(fmt.Sprintf("%s/flatten-%t", schedule, flatten),')
put('''						_, after, _ := ma4118Footprint(t, d)
						v := versions[3]''','''                        beforeBytes,beforeBlocks,_:=ma4118Footprint(t,d)
                        afterBytes,afterBlocks:=beforeBytes,beforeBlocks
                        v:=versions[3]
                        if tc2!=3 || h2!=2 { t.Fatal("control must have a known depth-two root",tc2,h2) }
                        initial:=gf2SignedReader(t,&authLab{t:t,dir:d,s:l.s})(head,0,0)
                        if !bytes.Equal(initial,v){t.Fatal("pre-rewrite signed bytes differ")}
                        if flatten {
                           _,man:=l.manifest(head)
                           root,floor,err:=func()(*repRoot,int,error){
                              ma4166NoBase.Store(true)
                              defer func(){ma4166NoBase.Store(false)}()
                              return l.s.repConstructAt(man,bytes.NewReader(initial),nil,0,false)
                           }()
                           mustOK(t,err)
                           mustOK(t,l.s.publishRepRootAt(root,floor))
                           afterBytes,afterBlocks,_=ma4118Footprint(t,d)
                        }
                        // Same collection/repacking and reopen in both arms.
                        ma4118Retire(t,l)
                        l.s.SetAuthorityCache(0)
                        l.exact("flatten or identity control after second collection")
                        tc2,h2=ma4118Depth(t,l,head)
                        if tc2!=3 || (!flatten&&h2!=2) || (flatten&&h2!=1) {
                           t.Fatal("unexpected final depth",flatten,tc2,h2)
                        }
                        _, after, _ := ma4118Footprint(t,d)''')
put('MA4148 family=%s schedule=%s policy=%d',
    'MA4166 family=%s schedule=%s flatten=%t publish_delta_file_bytes=%d publish_delta_blocks=%d pre_rewrite_blocks=%d')
put('family, schedule, policy, suppressed,','family,schedule,flatten,afterBytes-beforeBytes,afterBlocks-beforeBlocks,beforeBlocks-empty,suppressed,')
s=s.replace("MA4148 exact:", "MA4166 exact:")
s += '\nvar ma4166NoBase atomic.Bool\n'
b.write_text(s)
