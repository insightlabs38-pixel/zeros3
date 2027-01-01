from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b,n=1):
 global s
 assert s.count(a)==n,(a[:100],s.count(a))
 s=s.replace(a,b,1)
# Map reconstruction uses only canonical catalogue and physical digest/length
# directory, all included in the ordinary media bootstrap. Logical chunked
# value proof is required on verify/import/materialization, not metadata list.
a=s.index('func (v *bundleView) rebuildCompact');x=s[a:]
x=x.replace('\n\t\t\th := sha256.New()','',1)
old='''data, e := a.record(int(rec))
					if e != nil {
						return e
					}
					if int64(len(data)) != n {
						return archErr("compact chunk length")
					}
					h.Write(data)
					'''
assert x.count(old)==1;x=x.replace(old,'')
x=x.replace('if off != l.Size || !bytes.Equal(h.Sum(nil), want[:]) {','if off != l.Size {')
s=s[:a]+x
rep('''if err := a.verifyPlan(s, catalog.Sum(nil)); err != nil {''','''if slices.Contains(a.hdr.Features,archiveCompactRecords){
 if err:=s.verifyCompactRoots(a.hdr.Roots);err!=nil{return nil,err}
 }
 if err := a.verifyPlan(s, catalog.Sum(nil)); err != nil {''')
rep('''if len(missing) == 0 {
		return res, nil
	}
	hold := newArchivePinned()
	defer hold.close()
	p, err := planArchive(from, nil, missing''','''if len(missing)==0{return res,nil}
 if err:=from.verifyCompactRoots(missing);err!=nil{return res,err}
 hold:=newArchivePinned()
 defer hold.close()
 p,err:=planArchive(from,nil,missing''',2)
rep('''aw := newArchiveWriter(w)
	plain := func(typ uint8, data []byte) error {''','''if err:=s.verifyCompactRoots(p.hdr.Roots);err!=nil{return st,err}
 aw:=newArchiveWriter(w)
 plain:=func(typ uint8,data []byte)error{''')
a=s.index('func (s *Store) RecordsExport(w io.Writer');x=s[a:];needle='\n\tvar readers []*RecordsReader'
assert x.count(needle)>=1;x=x.replace(needle,'''
 if s.bundles!=nil{
  var roots []archiveRoot
  for _,g:=range gens{if g>base&&g<=gen{roots=append(roots,archiveRoot{Kind:"records",ID:id,Generation:g})}}
  if e:=s.verifyCompactRoots(roots);e!=nil{return nil,e}
 }
 var readers []*RecordsReader''',1);s=s[:a]+x
s+='''

// Compact native nodes are reconstructible from the standard media
// bootstrap, including on a single medium. Actual data proof is delayed
// until an operation promises a verified archive or materialized root.
func(s *Store) verifyCompactRoots(roots []archiveRoot)error{
 if s.bundles==nil{return nil}
 seen:=map[string]bool{}
 for _,a:=range s.bundles.archives{
  if !slices.Contains(a.hdr.Features,archiveCompactRecords){continue}
  ar:=a.hdr.Roots[0];name:=volKey(ar.ID,ar.Generation)
  if seen[name]||!slices.ContainsFunc(roots,func(r archiveRoot)bool{return r.Kind=="records"&&r.ID==ar.ID&&r.Generation==ar.Generation}){continue}
  seen[name]=true
  err:=func()error{
   rd,e:=s.RecordsOpen(ar.ID,ar.Generation);if e!=nil{return e};defer rd.Close()
   it:=rd.view.iter("")
   for it.next(){
    v,e:=recDecode(it.val);if e!=nil{return e};if !v.chunked(){continue}
    h:=sha256.New();for _,c:=range v.chunks{data,e:=s.casRead(c.sum);if e!=nil{return e};if int64(len(data))!=c.n||sha256.Sum256(data)!=c.sum{return archErr("compact content chunk mismatch")};h.Write(data)}
    if !bytes.Equal(h.Sum(nil),v.sha[:]){return archErr("compact record value digest mismatch")}
   }
   return it.err()
  }();if err!=nil{return err}
 }
 return nil
}
'''
p.write_text(s)
