from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) authorityRebase(');j=s.index('\nfunc (s *Store) applyAuthorityRebase',i);old=s[i:j].rstrip()
a=old.index('\tcomponentRefs := make(map[[32]byte]int)');b=old.index('\tanchors :=',a)
before=old[a:b]
after='''    // First discover the exact record graph. If a source record fails to
    // load, validate all earlier records' own components in original order
    // before returning that failure (the original error precedence).
    var loadErr error
    for _,id:=range rr.AuthLive{
        sha,_:=decodeHexSHA256(id)
        rec,e:=s.authLoad(sha)
        if e!=nil{loadErr=e;break}
        if rec==nil{loadErr=errAuthMissing;break}
        records[sha]=rec
        for _,base:=range rec.Bases{children[base.SHA]=append(children[base.SHA],sha)}
    }
    const maxObject, maxTargets, maxAnchors, maxStaging = 32 << 20, 8, 4, 16 << 20
    eligible:=func(base [32]byte)bool{
        dependents:=children[base]
        if rr.authRoots[base] || records[base].Form != authFormPin || len(dependents)==0 || len(dependents)>maxTargets{return false}
        for _,sha:=range dependents {
            m,inScope:=manifests[sha];r:=records[sha]
            if !inScope||m.TotalLength>maxObject||!rr.authRoots[sha]||len(children[sha])!=0||r.Form!=authFormDelta||len(r.Bases)!=1{return false}
        }
        return true
    }
    projection:=map[[32]byte]bool{}
    if loadErr==nil{
        for base:=range records{if eligible(base){for _,p:=range records[base].Pieces{if !rr.directChunks.has(p.SHA){projection[p.SHA]=true}}}}
    }
    componentRefs:=make(map[[32]byte]int)
    for _,id:=range rr.AuthLive{
        sha,_:=decodeHexSHA256(id)
        rec,ok:=records[sha]
        if !ok{return report,loadErr}
        // Even with no projection, verify every complete own closure and
        // decode every referenced digest in the original record order.
        refs,e:=s.authRecordChunks(rec)
        if e!=nil{return report,e}
        seen:=map[[32]byte]bool{}
        for _,c:=range refs{
            sum,e:=decodeHexSHA256(c.SHA256)
            if e!=nil{return report,e}
            if projection[sum]&&!seen[sum]{seen[sum]=true;if componentRefs[sum]<2{componentRefs[sum]++}}
        }
    }
'''
assert 'componentRefs[sum]++' in before
new=old[:a]+after+old[b:]
a2=new.index('\t\tdependents := children[base]',new.index('var bestSaving'))
b2=new.index('\n\t\t// Only charge exclusive',a2)
new=new[:a2]+'''        if !eligible(base){continue}
        dependents:=children[base]
'''+new[b2:]
assert new.count('componentRefs[p.SHA] == 1')==1
Path(sys.argv[2]).write_text(s[:i]+new+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("bytes";"cmp";"context";"encoding/hex";"crypto/sha256";"errors";"os";"slices";"syscall";"time")\n'+old.replace('authorityRebase(', 'stockAuthorityRebase2314(',1)+'\n')
