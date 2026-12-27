from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) rgBuild(');j=s.index('\nfunc (g *rgGraph) extRefs',i)
old=s[i:j].rstrip()
marker='\tvar outside []liveMan'
assert marker in old
new=old.replace(marker,marker+'''
    // A simple bucket/prefix scope cannot nominate or pick sibling scopes.
    // Still read and verify each complete manifest, retaining only the fields
    // used later by external ownership accounting in this one graph build.
    compactOutside := scoped && len(pol.scopes)==0
    type outsideOwner struct { sha [32]byte; chunks []chunkRef }
    var outsideOwners []outsideOwner
''',1)
start='''\t\tif scoped && !inScope(lm.bucket, lm.key) && !named[lm.man.ManifestUUID] {
\t\t\tif !siblings.add(lm) {'''
replace='''\t\tif scoped && !inScope(lm.bucket, lm.key) && !named[lm.man.ManifestUUID] {
            if compactOutside {
                outsideOwners=append(outsideOwners,outsideOwner{sha,lm.man.Chunks})
                return nil
            }
\t\t\tif !siblings.add(lm) {'''
assert start in new;new=new.replace(start,replace,1)
a=new.index('\tfor _, lm := range outside {\n\t\tman := lm.man')
b=new.index('\n\treturn g, nil',a)
stock=new[a:b]
rep='''    accountOutside := func(sha [32]byte, direct []chunkRef) error {
        if i, ok := g.idx[sha]; ok {
            // A base another family's key names is stored regardless of this slice.
            g.nodes[i].live = true
            return nil
        }
        if r := recs[sha]; r != nil {
            chunks, err := s.authRecordChunks(r)
            if err != nil { return err }
            g.extRefs(chunks)
        } else {
            g.extRefs(direct)
        }
        return nil
    }
    // Explicit scopes keep the incumbent full outside witness; compact
    // bucket/prefix scopes use identical verified SHA/chunk vectors in order.
    if compactOutside {
        for _, o := range outsideOwners {
            if err := accountOutside(o.sha, o.chunks); err != nil { return nil, err }
        }
    } else {
        for _, lm := range outside {
            sha, _ := decodeHexSHA256(lm.man.ObjectSHA256)
            if err := accountOutside(sha, lm.man.Chunks); err != nil { return nil, err }
        }
    }
'''
new=new[:a]+rep+new[b:]
a2=s.index('func (s *Store) AuthorityOptimize(');b2=s.index('\nconst authorityMemo',a2)
oldopt=s[a2:b2]
Path(sys.argv[2]).write_text(s[:i]+new+'\n'+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("context";"fmt";"slices";"strings";"syscall";"time";"runtime";"encoding/hex")\n'+old.replace(' rgBuild(', ' stockRgBuild2323(',1)+'\n'+oldopt.replace(' AuthorityOptimize(', ' stockAuthorityOptimize2323(',1).replace('s.rgBuild(ctx, pol)','s.stockRgBuild2323(ctx, pol)',1))
