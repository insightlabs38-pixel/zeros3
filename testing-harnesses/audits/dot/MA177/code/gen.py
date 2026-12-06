#!/usr/bin/env python3
"""Wire verified paged leaf-fragment summaries into the signed catalog."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
lab=Path(sys.argv[2]).read_text()
reuse=Path(sys.argv[3]).read_text()

a=reuse.index('type lr114Page struct')
b=reuse.index('type lr114Cache',a)
lib=reuse[a:b]+'''
type lr114Cache struct{
 pages map[[32]byte]lr114Page
 fragments map[[32]byte][]byte
 keptPage,keptFragments int
 pageWork bytes.Buffer
}
'''
a=reuse.index('func (c *lr114Cache) page(')
b=reuse.index('func lr114PortableHash(',a)
lib+=reuse[a:b].replace('c.pageHits++','')
a=lab.index('func lr114LeafSummary(')
lib+=lab[a:]
lib=lib.replace('lr114LeafSummary','snapshotPagedSummary177').replace('lr114Cache','snapshotPageCache177').replace('lr114Page','snapshotCatalogPage177')
lib=lib.replace('walkMetadataTreeFrags114','walkMetadataTreeHooks177')
lib=lib.replace('c.reads++','').replace('c.fragmentHits++','')
lib=lib.replace('return readBoundedFile(filepath.Join(dir, hex.EncodeToString(sha[:])), metaPageLimit)', '''path:=filepath.Join(dir,hex.EncodeToString(sha[:]))
 if _,ok:=c.pages[sha];ok{return readSnapshotOwned113(path,metaPageLimit,&c.pageWork)}
 return readBoundedFile(path,metaPageLimit)''')
lib=lib.replace('return empty, errSnapshotCorrupt\n\t}', 'return empty,fmt.Errorf("%w: missing snapshot page format marker",errSnapshotCorrupt)\n\t}',1)


# Match the legacy portable proof error, including empty descriptors.
lib=lib.replace('return empty, errSnapshotCorrupt', 'return empty, fmt.Errorf("%w: paged snapshot disagrees with its portable identity", errSnapshotCorrupt)')
lib=lib.replace('head, e := json.Marshal(d)\n\tif e != nil || !bytes.HasSuffix(head, []byte("\\\"entries\\\":null}")) {\n\t\treturn empty, fmt.Errorf("%w: paged snapshot disagrees with its portable identity", errSnapshotCorrupt)\n\t}\n\tif n > 0 {',
  '''if n > 0 {
    // Only nonempty rows replace the head's entries field; preserve an empty array on an empty tree.
    d.Entries = nil
    head,e:=json.Marshal(d)
    if e!=nil || !bytes.HasSuffix(head,[]byte(`"entries":null}`)){return empty,fmt.Errorf("%w: paged snapshot disagrees with its portable identity",errSnapshotCorrupt)}''')
assert 'd.Entries = nil' in lib
lib=lib.replace('bill := 3*len(b) + 64*len(r)', '''// Charge expanded keys and object/row storage separately from encoded strings.
 bill := 3*len(b) + 224*cap(r)
 for _,row:=range r {bill+=cap(row.key)}''')
lib=lib.replace('type snapshotPageCache177 struct', '''// Request-owned only. Verified rereads, never cache residency, authorize reuse.
type snapshotPageCache177 struct''')
lib=lib.replace('var spans [][]byte','// Leaf JSON is joined with the current head, then hashed with its portable envelope.\n var spans [][]byte').replace('{\n\n', '{\n')

i=s.index('func walkMetadataTree(')
j=s.index('\nfunc verifyMetadataArchive(',i)
f=s[i:j]
a='func walkMetadataTree(root [32]byte, read func([32]byte) ([]byte, error), visit func([]byte, *objectEntry) error) (uint64, int, error) {'
assert f.count(a)==1
f=f.replace(a,a+'''
 return walkMetadataTreeHooks177(root,read,visit,nil,nil)
}

func walkMetadataTreeHooks177(root [32]byte,read func([32]byte)([]byte,error),visit func([]byte,*objectEntry)error,
 parse func([32]byte,[]byte)(uint8,[]metadataPageEntry,error),leaf func([32]byte,[]metadataPageEntry)error)(uint64,int,error){
''',1)
a='level, rows, err := decodeMetadataPage(data)'
assert f.count(a)==1
f=f.replace(a,'''var level uint8
 var rows []metadataPageEntry
 if parse!=nil{level,rows,err=parse(sum,data)}else{level,rows,err=decodeMetadataPage(data)}''',1)
a='return count, nil'
assert f.count(a)==1
f=f.replace(a,'if level==0&&leaf!=nil{if err:=leaf(sum,rows);err!=nil{return 0,err}};return count,nil',1)
s=s[:i]+f+s[j:]

i=s.index('func (s *Store) scanSnapshotsWithPages(')
j=s.index('type snapshotPagesGCReport',i)
f=s[i:j]
a='return s.scanSnapshotCatalog176(notePage, nil)'
assert f.count(a)==1
f=f.replace(a,'return s.scanSnapshotCatalog176(notePage,nil,nil)',1)
a='visit func(snapshotDescriptorV1))'
assert f.count(a)==1
f=f.replace(a,'visit func(snapshotDescriptorV1), project func([]byte)(string,error))',1)
f=f.replace('if visit != nil {','if visit != nil||project!=nil {',1)
a='d, _, derr := s.decodeStoredSnapshot(data, notePage)'
assert f.count(a)==1
f=f.replace(a,'''var d snapshotDescriptorV1
  var derr error
  var idFound string
  if project!=nil{idFound,derr=project(data)
  }else{d,_,derr=s.decodeStoredSnapshot(data,notePage);idFound=d.SnapshotID}''',1)
a='if d.SnapshotID != id {'
assert f.count(a)==1
f=f.replace(a,'if idFound!=id {',1)
a='if visit == nil {'
assert f.count(a)==1
f=f.replace(a,'if project!=nil{continue};if visit == nil {',1)
s=s[:i]+f+s[j:]

i=s.index('func (s *Store) listSnapshotSummaries176(')
j=s.index('// readSnapshot looks up exactly',i)
s=s[:i]+'''func(s *Store) listSnapshotSummaries176()([]snapshotSummary,error){
 s.snapshotMu.RLock()
 defer s.snapshotMu.RUnlock()
 summaries:=make([]snapshotSummary,0)
 var issues []VerifyIssue
 if slices.Contains(s.formatSnapshot().Features,snapshotPagesFeature){
  var c snapshotPageCache177
  _,issues=s.scanSnapshotCatalog176(nil,nil,func(data []byte)(string,error){
   var summary snapshotSummary
   var e error
   if bytes.HasPrefix(data,[]byte(snapshotPagesMagic)){summary,e=snapshotPagedSummary177(s,data,&c)
   }else{var d snapshotDescriptorV1;d,e=decodeSnapshotDescriptor(data);summary=summarizeSnapshot(d)}
   if e==nil{summaries=append(summaries,summary)}
   return summary.SnapshotID,e
  })
 }else{
  _,issues=s.scanSnapshotCatalog176(nil,func(d snapshotDescriptorV1){summaries=append(summaries,summarizeSnapshot(d))},nil)
 }
 if len(issues)>0{
  iss:=issues[0]
  return nil,fmt.Errorf("%w: %s: %s (and %d more issue(s))",errSnapshotCorrupt,iss.Subject,iss.Detail,len(issues)-1)
 }
 return summaries,nil
}

'''+lib+'\n'+s[j:]
sys.stdout.write(s)
