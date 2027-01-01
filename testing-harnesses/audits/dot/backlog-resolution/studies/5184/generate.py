from pathlib import Path
import sys,tempfile,subprocess,hashlib
base=Path(sys.argv[1]);assert hashlib.sha256(base.read_bytes()).hexdigest()=='fe52c5a3770d51fdefb808aeb18a7dd10b1547a103d59877e0af5833fbe23ea4'
with tempfile.TemporaryDirectory() as d:
 p=Path(d)/'zeros3.go';p.write_bytes(base.read_bytes())
 subprocess.run(['patch','--fuzz=0','-p1'],cwd=d,input=Path('studies/5175/candidate.patch').read_bytes(),check=True,stdout=subprocess.DEVNULL)
 s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a))
 s=s.replace(a,b)
rep('''func (v *bundleView) close() error {
	if v.derived != nil {
		defer v.derived.close()
	}
	for _, b := range v.files {
		b.f.Close()
	}
	if v.scratch != "" {
		return os.RemoveAll(v.scratch)
	}
	return nil
}''','''func (v *bundleView) close() error {
 var err error
 if v.derived!=nil {err=v.derived.close()}
 for _,b:=range v.files{b.f.Close()}
 if v.scratch!="" {err=errors.Join(err,os.RemoveAll(v.scratch))}
 return err
}''')
rep('func (d *archiveDerivedNodes) close() { d.f.Close(); os.Remove(d.f.Name()) }','func (d *archiveDerivedNodes) close() error {return errors.Join(d.f.Close(),os.Remove(d.f.Name()))}')
rep('''if len(h.Roots) != 1 || h.Roots[0].Kind != "records" || h.Roots[0].Base != "" || h.Roots[0].Record == nil || *h.Roots[0].Record+1 != h.Records || len(h.Bases) != 0 || h.External != 0 || !slices.Contains(h.Features, archiveRecords) || h.Records == 0 {''','''if h.Records==0 || len(h.Roots)!=1 || h.Roots[0].Kind!="records" || h.Roots[0].Base!="" || h.Roots[0].Record==nil || *h.Roots[0].Record!=h.Records-1 || len(h.Bases)!=0 || h.External!=0 || !slices.Equal(h.Features,[]string{archiveRecords,archiveCompactRecords}) {''')
rep('''if a.rec(int(i))[36] != want {
				return bad("compact record kind")
			}
		}
	}
	a.content''','''r:=a.rec(int(i))
 if r[36]!=want || r[37]!=0 || r[38]!=0 || r[39]!=0 || a.recLen(int(i))==0 {return bad("compact record kind or length")}
  }
  var line uint64;root:=h.Roots[0]
  if root.Line!=0||root.Lines==0{return bad("compact catalogue root interval")}
  for _,r:=range a.rows{if r.typ==archMemberCatalog {
   if r.count==0||r.first!=line||line>root.Lines||uint64(r.count)>root.Lines-line{return bad("compact catalogue member interval")}
   line+=uint64(r.count)
  }}
  if line!=root.Lines{return bad("compact catalogue coverage")}
 }
 a.content''')
rep('''slices.SortFunc(a.byDig, func(x, y uint32) int { return bytes.Compare(a.rec(int(x))[:32], a.rec(int(y))[:32]) })
	for i := int(h.Records);''','''slices.SortFunc(a.byDig, func(x, y uint32) int { return bytes.Compare(a.rec(int(x))[:32], a.rec(int(y))[:32]) })
 if slices.Contains(h.Features,archiveCompactRecords){for i:=1;i<len(a.byDig);i++{x,y:=int(a.byDig[i-1]),int(a.byDig[i]);if x<a.content&&y<a.content&&bytes.Equal(a.rec(x)[:32],a.rec(y)[:32]){return bad("duplicate compact content record")}}}
 for i := int(h.Records);''')
rep('''if ar.Line != 0 || ar.Lines == 0 || ar.Lines-1 != uint64(r.Records) || ar.Keys != r.Records || ar.Bytes != r.KeyBytes+r.ValueBytes {
		return archErr("compact records catalogue geometry")
	}''','''if ar.Line!=0||ar.Lines==0||ar.Lines-1!=uint64(r.Records)||ar.Keys!=r.Records||r.KeyBytes<0||r.ValueBytes<0||r.KeyBytes>math.MaxInt64-r.ValueBytes||ar.Bytes!=r.KeyBytes+r.ValueBytes||!ar.Created.Equal(r.Created){return archErr("compact records catalogue geometry")}
 first,err:=a.line(0);if err!=nil{return err}
 expected,err:=json.Marshal(struct{
 T string `json:"t"`;ID string `json:"id"`;Gen uint64 `json:"gen"`;Created time.Time `json:"created"`;Records int64 `json:"records"`;KeyBytes int64 `json:"key_bytes"`;ValueBytes int64 `json:"value_bytes"`
 }{"records",r.ID,r.Gen,r.Created,r.Records,r.KeyBytes,r.ValueBytes})
 if err!=nil||!bytes.Equal(first,expected){return archErr("compact records catalogue header")}
 used:=make([]bool,a.content)''')
# Only operate on the appended compact parser.
i=s.index('func (v *bundleView) rebuildCompact');prefix=s[:i];x=s[i:]
for name in ('k64','v','data','x'):x=x.replace(f'`json:"{name}"`',f'`json:"{name},omitempty"`')
x=x.replace('if l.T != "rec" || l.Size < 0 {','canon,e:=json.Marshal(l);if e!=nil||!bytes.Equal(canon,b){return archErr("compact noncanonical catalogue entry")};if l.T != "rec" || l.Size < 0 || l.Size>recMaxValue {')
x=x.replace('want, e := decodeHexSHA256(l.SHA)\n\t\tif e != nil {\n\t\t\treturn e\n\t\t}', 'want,e:=decodeHexSHA256(l.SHA);if e!=nil||hex.EncodeToString(want[:])!=l.SHA{return archErr("compact value digest spelling")}')
x=x.replace('if rec >= int64(a.content) {','if rec >= int64(a.content)||len(val.chunks)>=recMaxChunks {')
x=x.replace('n := int64(a.recLen(int(rec)))','used[rec]=true\n n := int64(a.recLen(int(rec)))')
x=x.replace('tree, e := c.finish()','for _,u:=range used{if !u{return archErr("unused compact content record")}}\n tree, e := c.finish()')
s=prefix+x
rep('func createArchive(dir string, from, base []string, all bool, roots []archiveRoot, whole []string, out string, codec uint8) (st ArchiveStats, err error) {','func createArchive(dir string, from, base []string, all bool, roots []archiveRoot, whole []string, out string, codec uint8, compact ...bool) (st ArchiveStats, err error) {')
rep('''if out == "" {
		return writeArchive(s, bases, roots, io.Discard, archiveOptions{plan: true})
	}
	err = writeStream(out, func(w io.Writer) error {
		st, err = writeArchive(s, bases, roots, w, archiveOptions{codec: codec})''','''choose:=len(compact)>0&&compact[0]
 if out==""{return writeArchive(s,bases,roots,io.Discard,archiveOptions{plan:true,compactRecords:choose})}
 err=writeStream(out,func(w io.Writer)error{
  st,err=writeArchive(s,bases,roots,w,archiveOptions{codec:codec,compactRecords:choose})''')
rep('''compression := f.String("compression", "lzma", "")
		f.Parse(args[1:])
		codec, ok := archiveCodecs[*compression]''','''compression:=f.String("compression","lzma","")
 compact:=f.Bool("records-catalog-tree",false,"")
 f.Parse(args[1:])
 codec,ok:=archiveCodecs[*compression]''')
rep('''if cfg, ok := online(); ok {
			if len(base) > 0 || *out == "-" {''','''if cfg,ok:=online();ok{
 if *compact{fail(errors.New("compact records archive creation is local only"))}
 if len(base)>0||*out=="-" {''')
rep('createArchive(*dir, from, base, *all, roots, whole, *out, codec) // no file: only the plan','createArchive(*dir,from,base,*all,roots,whole,*out,codec,*compact) // no file: only the plan')
rep('         -plan           write nothing, say what the archive would hold and what of a scope it cannot','         -records-catalog-tree    local, standalone single records root; derive native map from canonical catalogue (new reader)\n         -plan           write nothing, say what the archive would hold and what of a scope it cannot')
# Compact feature text only; default archive bytes stay exact.
rep('for _, m := range []struct {\n\t\ttyp  uint8\n\t\tdata []byte\n\t}{{archMemberText, []byte(archiveReadme)}, {archMemberText, []byte(archiveReader)},','readme,reader:=archiveReadme,archiveReader\n if p.compactRecords {\n  readme=strings.Replace(readme,"First come the records in this file","Feature records-catalog-tree-v1 applies only to one standalone records root with no bases. Its native map nodes\\nare derived from the canonical complete catalogue using the original native root as identity; content records\\nand the root record remain physically present. Older readers refuse this feature. Python verifies physical\\nmembers and exported record values; ZeroS3 additionally reconstructs and checks the exact native map.\\nFirst come the records in this file",1)\n  reader=strings.Replace(reader,"{\\"woven\\", \\"history\\", \\"treemeta\\", \\"settings\\", \\"records\\"}:","{\\"woven\\", \\"history\\", \\"treemeta\\", \\"settings\\", \\"records\\", \\"records-catalog-tree-v1\\"}:",1)\n }\n for _, m := range []struct {\n\t\ttyp  uint8\n\t\tdata []byte\n\t}{{archMemberText, []byte(readme)}, {archMemberText, []byte(reader)},')
Path(sys.argv[2]).write_text(s)
