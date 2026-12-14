from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("func (s *Store) queryChunkRootMembership("),s.index("// readVerifiedManifestRows")
orig=s[a:b]
r=orig.replace("func (s *Store) queryChunkRootMembership(","func (s *Store) ma2985OrdinalMembership(",1)
i,j=r.index("\n\t// Roots in visit order"),r.index("\n\ttype manKey")
r=r[:i]+r[j:]
i,j=r.index("\n\troots :="),r.index("\n\t// Each distinct manifest once")
r=r[:i]+'''
	current:=make([]int32,len(curObjs))
	for i,o:=range curObjs {
		current[i]=manOf(o.entry.manifestUUID,o.entry.manifestSHA256)
	}
	history:=make([]int32,len(histObjs))
	for i,o:=range histObjs {
		history[i]=manOf(o.entry.manifestUUID,o.entry.manifestSHA256)
	}
	ups:=s.snapshotUploads()
	snaps,_:=s.scanSnapshotRoots()
	nSnap:=0
	for _,sn:=range snaps {nSnap+=len(sn.roots)}
	snapshot:=make([]int32,0,nSnap)
	for _,sn:=range snaps {
		for _,e:=range sn.roots {snapshot=append(snapshot,manOf(e.uuid,e.sha))}
	}
'''+r[j:]
i,j=r.index("\n\tfor i := range roots"),r.index("\n\townID, ownHit")
r=r[:i]+'''
	gotFor:=func(i int32)[]int32{
		if !readable[i] {return nil}
		return hits[i]
	}
	emit:=func(got []int32, ref rootRef){
		id,ok:=ids[ref]
		if !ok {id=int32(len(ids));ids[ref]=id}
		for _, j:=range got {pairs=append(pairs,pair{j,id})}
	}
	for i,o:=range curObjs{
		if got:=gotFor(current[i]);len(got)!=0{
			emit(got,rootRef{"current",o.bucket+"/"+o.key})
		}
	}
	for i,o:=range histObjs{
		if got:=gotFor(history[i]);len(got)!=0{
			emit(got,rootRef{"historical",fmt.Sprintf("%s/%s@%s",o.bucket,o.key,o.entry.versionID)})
		}
	}
	for _,up:=range ups{
		for _,p:=range up.parts{
			var got []int32
			for _,c:=range p.chunks{if j:=probe(c.SHA256);j>=0{got=append(got,j)}}
			if len(got)!=0{
				emit(got,rootRef{"multipart",fmt.Sprintf("%s/part%d",up.uploadID,p.partNumber)})
			}
		}
	}
	nSnap=0
	for _,sn:=range snaps{
		for _,e:=range sn.roots {
			if got:=gotFor(snapshot[nSnap]);len(got)!=0{
				emit(got,rootRef{"snapshot",sn.id+":"+e.key})
			}
			nSnap++
		}
	}
'''+r[j:]
header=orig.index("{\n")
orig=orig[:header+2]+"""	if ma2985UseOrdinals.Load(){return s.ma2985OrdinalMembership(own,q)}
"""+orig[header+2:]
Path(sys.argv[2]).write_text(s[:a]+"var ma2985UseOrdinals atomic.Bool\n\n"+orig+r+s[b:])
