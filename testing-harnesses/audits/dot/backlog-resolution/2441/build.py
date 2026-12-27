from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
q='func (s *Store) readSnapshotFrameStatWithRows(id string, showRows *[]byte) (snapshotDescriptorV1, []byte, os.FileInfo, error) {'
assert s.count(q)==1
s=s.replace(q,q.replace('showRows *[]byte)','showRows *[]byte, storageSHA ...*[32]byte)'),1)
a=s.index('func (s *Store) readSnapshotFrameStatWithRows(');b=s.index('\n}\n',a)+2
f=s[a:b];q='\treturn d, legacy, fi, nil'
assert f.count(q)==1
f=f.replace(q,'    if len(storageSHA)>0 { *storageSHA[0]=sha256.Sum256(data) }\n'+q,1);s=s[:a]+f+s[b:]
a=s.index('type RecoveryRoot struct {');b=s.index('\n}',a)
s=s[:b]+'\n\tsnapshotStorage [32]byte // transient same-read witness, not plan wire data'+s[b:]
a=s.index('func (s *Store) recoveryState()');b=s.index('\n}\n',a)+2
f=s[a:b];f=f.replace('recoveryState()','recoveryState(captureSnapshotStorage ...bool)',1)
q='\tfor _, d := range snaps {\n\t\tsum, err := s.snapshotCommitment(d.SnapshotID)'
assert f.count(q)==1
r='''\tfor _, d := range snaps {
        if len(captureSnapshotStorage)>0 && captureSnapshotStorage[0] {
            var stored [32]byte
            desc,frame,_,err:=s.readSnapshotFrameStatWithRows(d.SnapshotID,nil,&stored)
            if err==nil && frame==nil {frame,err=encodeSnapshotDescriptor(desc)}
            if err!=nil{return nil,fmt.Errorf("snapshot %s: %w",d.SnapshotID,err)}
            sum:=sha256.Sum256(frame)
            p.Roots=append(p.Roots,RecoveryRoot{Kind:"snapshot",ID:desc.SnapshotID,Commitment:hex.EncodeToString(sum[:]),Bucket:desc.SourceBucket,Prefix:desc.SourcePrefix,Objects:len(desc.Entries),snapshotStorage:stored})
            continue
        }
        sum,err:=s.snapshotCommitment(d.SnapshotID)'''
s=s[:a]+f.replace(q,r,1)+s[b:]
a=s.index('func (p *RecoveryPlan) recoveryDomains(');b=s.index('\n}\n',a)+2
orig=s[a:b];f=orig
start=f.index('\tp.Sources = append(p.Sources, src)')
r='''    var captured *mendSource
    if slices.ContainsFunc(p.Roots,func(r RecoveryRoot)bool{return r.Kind=="snapshot"}) {
        sets,err:=scanProtSets(mp)
        if err!=nil{return err}
        captured=&mendSource{g:g,r:newProtPieceReader(g,sets,mp)}
        defer captured.r.close()
        captured.ents,err=captured.r.table()
        if err!=nil{return fmt.Errorf("recovery: domain metadata: %w",err)}
    }
    name := "domains:" + set[:min(16, len(set))]
    src.Roots=0
    for i := range p.Roots {
        r:=&p.Roots[i]
        covered:=src.Behind==0
        if r.Kind=="snapshot" {
            covered=false
            if !validSnapshotID(r.ID){return recErr("invalid snapshot root %s",r.ID)}
            if en:=captured.at("snapshots/"+r.ID+".snap");en!=nil && r.snapshotStorage!=([32]byte{}) {
                // The exact stored root digest binds the portable commitment
                // from the same checked descriptor; not a full closure proof.
                got,err:=recoverySnapshotStoredSHA(captured,en)
                if err!=nil{return fmt.Errorf("recovery: domain snapshot %s: %w",r.ID,err)}
                covered=got==r.snapshotStorage
            }
        }
        if covered {r.Covered=append(r.Covered,name);src.Roots++}
    }
    p.Sources=append(p.Sources,src)
    return nil
}'''
helper='''
// recoverySnapshotStoredSHA hashes the exact protected descriptor through
// the ordinary checked reader with bounded scratch, including zero rows.
func recoverySnapshotStoredSHA(src *mendSource,en *protMetaEnt)([32]byte,error){
 var sum [32]byte
 if en.size<1 || en.size>maxSnapshotPayload+snapshotHeaderSize+4 {return sum,errProtTable}
 v:=&mendView{size:en.size,src:src,ent:en}
 var off int64
 for _,row:=range en.rows {if row.n<1||row.n>en.size-off{return sum,errProtTable};v.patch=append(v.patch,mendPatch{off:off,n:row.n,row:row});off+=row.n}
 if off!=en.size{return sum,errProtTable}
 h:=sha256.New()
 n,err:=io.Copy(h,io.NewSectionReader(v,0,en.size))
 if err!=nil{return sum,err};if n!=en.size{return sum,io.ErrUnexpectedEOF}
 copy(sum[:],h.Sum(nil));return sum,nil
}
'''
s=s[:a]+f[:start]+r+helper+s[b:]
a=s.index('func makeRecoveryPlan(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='\tp, err := s.recoveryState()'
assert f.count(q)==1
f=f.replace(q,'''    cfg,_:=readProtectConfig(dir)
    captureSnapshotStorage:=len(domains)>0 || cfg!=nil && len(cfg.Domains)>0
    p, err := s.recoveryState(captureSnapshotStorage)''',1)
s=s[:a]+f+s[b:]
Path(sys.argv[2]).write_text(s)
Path(sys.argv[3]).write_text('package main\n'+orig.replace('recoveryDomains(', 'stockRecoveryDomains2441(',1)+'\n')
