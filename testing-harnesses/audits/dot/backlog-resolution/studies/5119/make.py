from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a[:130],s.count(a));s=s.replace(a,b,1)
# Preserve old catalog bytes and old reader's decision for nonrecords.
sub('changesVersion  = 1','changesVersion  = 1\n\tchangesRecordsVersion = 2')
sub('''// planChanges finds what capture now has that base (nil: nothing) has not.''','''// records adds the descriptor closure of each exact retained generation needed
// to advance from a same-ID base. All intermediate readers remain pinned until
// the archive finishes. In a full or other-ID export only the named cut is
// promised, not history that may never exist at a receiver.
func (p *changesPlan) records(s *Store, old, target *RecordsRoot, hold *archivePinned) error {
    chain := []*RecordsRoot{target}
    if old != nil && old.ID == target.ID && old.Gen < target.Gen {
        for cur:=target; ; {
            g,commit:=cur.ParentGen,cur.Parent
            if g==old.Gen && commit==old.commit { break }
            if g<=old.Gen || g>=cur.Gen {return fmt.Errorf("%w: records %s has no exact retained lineage from generation %d to %d",errRecordsConflict,target.ID,old.Gen,target.Gen)}
            root:=archiveRoot{Kind:"records",ID:target.ID,Generation:g}
            if _,err:=hold.open(s,&root);err!=nil{return fmt.Errorf("record parent %s: %w",volKey(target.ID,g),err)}
            cur=hold.recs[volKey(target.ID,g)].root
            if cur.commit!=commit {return fmt.Errorf("%w: record parent %s differs",errRecordsConflict,volKey(target.ID,g))}
            chain=append(chain,cur)
        }
        slices.Reverse(chain)
    }
    if old!=nil && old.ID==target.ID && old.Gen==target.Gen && old.commit!=target.commit {return errRecordsConflict}
    var prev volRef
    if old!=nil {prev=old.tree}
    baseHave:=map[[32]byte]int64{}
    for i,r:=range chain {
        have:=map[[32]byte]int64{}
        var want []changesOld
        var nodes []volRef
        st:=RecordsDiffResult{second:func(ref volRef){nodes=append(nodes,ref)}}
        err:=s.recDiffTrees(prev,r.tree,&st,func(key string,a,b []byte) error {
            if a!=nil {
                v,err:=recDecode(a);if err!=nil{return err}
                for _,c:=range v.chunks {have[c.sum]=c.n;if i==0 && old!=nil {baseHave[c.sum]=c.n}}
            }
            if b!=nil {
                v,err:=recDecode(b);if err!=nil{return err}
                off:=int64(0)
                for _,c:=range v.chunks {want=append(want,changesOld{fmt.Sprintf("%x!%016x",key,off),c.sum,uint32(c.n)});off+=c.n}
            }
            return nil
        })
        if err!=nil{return err}
        slices.SortFunc(nodes,func(a,b volRef)int{return bytes.Compare(a.sum[:],b.sum[:])})
        for _,ref:=range nodes {
            if !p.seen[ref.sum] {p.seen[ref.sum]=true;p.meta=append(p.meta,archiveRec{sum:ref.sum,n:ref.n,kind:archNode})}
        }
        for _,c:=range want {
            if have[c.sum]!=int64(c.n) && baseHave[c.sum]!=int64(c.n) {p.chunk(c.sum,c.n);p.at(c.place,c.sum,c.n,false)}
        }
        p.record(archRecordsRoot,sha256.Sum256(r.raw),r.raw)
        prev=r.tree
    }
    return nil
}

// planChanges finds what capture now has that base (nil: nothing) has not.''')
# Target records branch; preserve tree/volume/snapshot defaults.
sub('''\t\tdefault:
\t\t\tvar old []snapshotEntryV1
\t\t\tif b >= 0 {
\t\t\t\told = base.rows(b)
\t\t\t}
\t\t\terr = p.snapshot(s, m, old, now.rows(i), b >= 0)''','''        case "records":
            p.doc.Version=changesRecordsVersion
            var old *RecordsRoot
            if b>=0 {old=base.hold.recs[volKey(base.members[b].ID,base.members[b].Generation)].root}
            err=p.records(s,old,now.hold.recs[volKey(m.ID,m.Generation)].root,now.hold)
        default:
            var old []snapshotEntryV1
            if b >= 0 { old = base.rows(b) }
            err = p.snapshot(s, m, old, now.rows(i), b >= 0)''')
sub('''\t\tif k == nil {
\t\t\tcontinue
\t\t}
\t\tgens, err := s.rootGenerations(k, roots[i].ID)''','''        if k == nil || k==recordKind {continue} // required record generations were selected and pinned above
        gens, err := s.rootGenerations(k, roots[i].ID)''')
sub('''\tif err := captureRecordsMember(c.Members); err != nil {
\t\treturn st, err
\t}
\tnow, err := s.captureSideAt''','''    now, err := s.captureSideAt''')
sub('''\tst = p.doc.stats()
\tfor i := range p.data''','''    if p.doc.Version==changesRecordsVersion {hdr.Features=append(hdr.Features,archiveRecords)}
    st = p.doc.stats()
    for i := range p.data''')
sub('''\tif doc.Version != changesVersion {
\t\treturn nil, nil, archErr("%s: changes of version %d are not supported (this build reads %d)", name, doc.Version, changesVersion)
\t}
\tfor i := a.content; i < int(a.hdr.Records); i++ {
\t\tk := map[byte]*rootKind{archVolumeRoot: volumeKind, archTreeRoot: fileTreeKind}[a.rec(i)[36]]''','''    if doc.Version!=changesVersion && doc.Version!=changesRecordsVersion {
        return nil,nil,archErr("%s: changes of version %d are not supported",name,doc.Version)
    }
    records:=slices.ContainsFunc(doc.Record.Members,func(m CaptureMember)bool{return m.Kind=="records"})
    if records!=(doc.Version==changesRecordsVersion) || records!=slices.Contains(a.hdr.Features,archiveRecords) {return nil,nil,archErr("%s: inconsistent records changes feature",name)}
    for i:=a.content;i<int(a.hdr.Records);i++ {
        k:=map[byte]*rootKind{archVolumeRoot:volumeKind,archTreeRoot:fileTreeKind,archRecordsRoot:recordKind}[a.rec(i)[36]]
        if k==recordKind && !records{return nil,nil,archErr("%s: record root in version 1 changes",name)}''')
sub('''\t\tr, err := parseBundleRoot(k, b)
\t\tif err == nil {
\t\t\t_, err = v.addGeneration(r)
\t\t}
\t\tif err != nil {
\t\t\treturn nil, nil, fmt.Errorf("%s: %w", name, err)
\t\t}
\t}
\tif v.scratch, err = os.MkdirTemp("", "zeros3-changes-*")''','''        r,err:=parseTransferRoot(b)
        if err==nil && r.kind!=k {err=archErr("root record kind differs")}
        if err==nil {
            _,err=v.addGeneration(r)
            if err==nil && r.rec!=nil {v.recs[r.commit]=r.rec}
        }
        if err!=nil{return nil,nil,fmt.Errorf("%s: %w",name,err)}
    }
    if v.scratch, err = os.MkdirTemp("", "zeros3-changes-*")''')
# Check capture independently once the original base dictionary is available.
sub('''\tif len(all) > 0 {
\t\terr = cfg.relay(*cfg.Source.found, *cfg.Dest.found, all, &sent)
\t}
\treturn release, sent, err
}

 // importBeside'''.replace(' //','//'),'''    if doc.Version==changesRecordsVersion {
        c,e:=from.CaptureAt(doc.Record.Series,doc.Record.Generation,false)
        if e!=nil{return nil,sent,e}
        x,e:=json.Marshal(c.CaptureRecord);if e!=nil{return nil,sent,e}
        y,e:=json.Marshal(doc.Record);if e!=nil{return nil,sent,e}
        if c.Commitment!=doc.Commit || !bytes.Equal(x,y){return nil,sent,archErr("changes catalog differs from its capture record")}
    }
    if len(all)>0 {err=cfg.relay(*cfg.Source.found,*cfg.Dest.found,all,&sent)}
    return release,sent,err
}

// importBeside''')
sub('''\t\t\t\t} else {
\t\t\t\t\tvolClient{cfg.Dest}.do(http.MethodDelete, "delete", url.Values{"volume": {m.ID}}, nil, nil)
\t\t\t\t}''','''                } else if m.Kind=="records" {
                    path:=zeros3RecordsPrefix+"delete?"+url.Values{"id":{m.ID}}.Encode()
                    cfg.Dest.signAndDo(context.Background(),http.MethodDelete,path,nil,nil)
                } else {
                    volClient{cfg.Dest}.do(http.MethodDelete,"delete",url.Values{"volume":{m.ID}},nil,nil)
                }''')
sub('''\t\t\t\t\tif r, err = parseTypedRoot(b); err == nil {
\t\t\t\t\t\tis = r.commit
\t\t\t\t\t}''','''                    if r,err=parseTransferRoot(b);err==nil {
                        if r.kind!=m.rootKind() || r.id!=m.ID || r.gen!=m.Generation {err=archErr("base root identity differs")}else{is=r.commit}
                    }''')
# The existing deferred cleanup used the named return value, which becomes
# nil when a post-hold operation fails. Keep the actual lease release closure.
sub('''	release = keepHeld(cfg.Dest, token, func() { keep() })
	defer func() {
		if err != nil {
			release()
		}
	}()
	a := from.bundles.archives[0]''','''    release = keepHeld(cfg.Dest, token, func() { keep() })
    defer func(done func()) {if err!=nil{done()}}(release)
    a := from.bundles.archives[0]''')
# Keep the legacy embedded README byte-stable. The new catalog documents
# exactly what history the record closure does and does not promise.
sub("// changesPlan is what a file of changes will have.",'''const changesRecordsReadme = ` 
Catalog version 2 adds record collections, using native root records (archive feature "records").
An incremental same-ID forward history names every required retained record root after the exact base and includes its necessary
nodes and chunks, even if a later generation no longer names them. A full export or changed member ID promises the named cut,
not all previous generations; a receiver advancing an existing ID still needs its exact lineage. Record roots and data remain
native, no opaque conversion. The original verified base is the only source of any base dictionary. Version 1 remains readable.
`

// changesPlan is what a file of changes will have.''')
sub("[]byte(changesReadme)","[]byte(changesFileReadme(p.doc.Version))")
sub("// changesPlan is what a file of changes will have.",'''func changesFileReadme(version int) string {
    if version==changesRecordsVersion{return changesReadme+changesRecordsReadme}
    return changesReadme
}

// changesPlan is what a file of changes will have.''')
Path(sys.argv[2]).write_text(s)
