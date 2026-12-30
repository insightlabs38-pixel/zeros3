import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
rep('core, caseFile             *FileTreeFileReader','core, caseFile             *fastaGroupedWireReader')
rep('func fastaViewWire(ctx context.Context, r *FileTreeFileReader, expected [32]byte) error {\n\th := sha256.New()', '''func fastaViewWire(ctx context.Context, r *FileTreeFileReader, expected [32]byte) error {
\treturn fastaViewWireAt(ctx, r, r.Info.Size, expected)
}

func fastaViewWireAt(ctx context.Context, r io.ReaderAt, size int64, expected [32]byte) error {
\th := sha256.New()''')
a=s.index('func fastaViewWireAt');b=s.index('func fastaViewVar',a)
s=s[:a]+s[a:b].replace('r.Info.Size','size')+s[b:]
oldhead='func (s *Store) FileTreeOpenFASTARecord(ctx context.Context, id string, gen uint64, corePath, casePath string, root, coreWireSHA, caseWireSHA, canonicalSHA, originalSHA [32]byte, lim FASTARecordViewLimits) (v *FASTARecordView, err error) {'
rep(oldhead,'''func (s *Store) FileTreeOpenFASTARecord(ctx context.Context, id string, gen uint64, corePath, casePath string, root, coreWireSHA, caseWireSHA, canonicalSHA, originalSHA [32]byte, lim FASTARecordViewLimits) (v *FASTARecordView, err error) {
\treturn s.fileTreeOpenFASTARecordRange(ctx, id, gen, corePath, casePath, 0, 0, 0, 0, root, coreWireSHA, caseWireSHA, canonicalSHA, originalSHA, lim)
}

func (s *Store) fileTreeOpenFASTARecordRange(ctx context.Context, id string, gen uint64, corePath, casePath string, coreOff, coreBytes, caseOff, caseBytes int64, root, coreWireSHA, caseWireSHA, canonicalSHA, originalSHA [32]byte, lim FASTARecordViewLimits) (v *FASTARecordView, err error) {''')
rep('if (casePath == "") != (caseWireSHA == ([32]byte{})) {', 'if (casePath == "") != (caseWireSHA == ([32]byte{})) || casePath == "" && (caseOff != 0 || caseBytes != 0) {')
rep('core, e := rd.Open(corePath)','core, e := fastaGroupedOpen(rd, corePath, coreOff, coreBytes)')
rep('fastaViewWire(ctx, core, coreWireSHA)','fastaViewWireAt(ctx, core, core.Info.Size, coreWireSHA)')
rep('if casePath == corePath {\n\t\t\treturn fail("case path")\n\t\t}\n\t\tf, e := rd.Open(casePath)', '''if casePath == corePath && (coreBytes == 0 || caseBytes == 0 || coreOff == caseOff) {
\t\t\treturn fail("case path")
\t\t}
\t\tf, e := fastaGroupedOpen(rd, casePath, caseOff, caseBytes)''')
rep('fastaViewWire(ctx, f, caseWireSHA)','fastaViewWireAt(ctx, f, f.Info.Size, caseWireSHA)')
rep('CorePath, CasePath                                  string\n\tCoreWireSHA', '''CorePath, CasePath                                  string
\tCoreOffset, CoreBytes, CaseOffset, CaseBytes         int64 `json:",omitempty"`
\tCoreWireSHA''')
rep('s.FileTreeOpenFASTARecord(ctx, id, gen, r.CorePath, r.CasePath, root, r.CoreWireSHA, r.CaseWireSHA, r.CanonicalSHA, r.OriginalSHA, l)', 's.fileTreeOpenFASTARecordRange(ctx, id, gen, r.CorePath, r.CasePath, r.CoreOffset, r.CoreBytes, r.CaseOffset, r.CaseBytes, root, r.CoreWireSHA, r.CaseWireSHA, r.CanonicalSHA, r.OriginalSHA, l)')
rep('''\tfor _, r := range layout.Records {
\t\tif r.CorePath != fmt.Sprintf("/core-%x", r.CoreWireSHA)''','''\tfor _, r := range layout.Records {
\t\tif fastaGroupedRecordRanges(r) { return encodeFASTAGroupedLayout(layout) }
\t}
\tfor _, r := range layout.Records {
\t\tif r.CorePath != fmt.Sprintf("/core-%x", r.CoreWireSHA)''')
rep('if len(b) < 4 || string(b[:4]) != "FAL2" {','if len(b) >= 4 && string(b[:4]) == "FAG1" { return decodeFASTAGroupedLayout(b, maxRecords, maxRuns) }\n\tif len(b) < 4 || string(b[:4]) != "FAL2" {')
head='func (s *Store) FileTreeImportExactFASTA(ctx context.Context, sources []FASTAFileImportSource, lim FASTAFileImportLimits) (out FASTAFileImportReceipt, err error) {'
rep(head,'''func (s *Store) FileTreeImportExactFASTA(ctx context.Context, sources []FASTAFileImportSource, lim FASTAFileImportLimits) (out FASTAFileImportReceipt, err error) {
\treturn s.fileTreeImportExactFASTA(ctx, sources, lim, false)
}

// FileTreeImportExactFASTAGrouped stages small exact record members in bounded
// native files, preserving large standalone members and original file layouts.
func (s *Store) FileTreeImportExactFASTAGrouped(ctx context.Context, sources []FASTAFileImportSource, lim FASTAFileImportLimits) (out FASTAFileImportReceipt, err error) {
\treturn s.fileTreeImportExactFASTA(ctx, sources, lim, true)
}

func (s *Store) fileTreeImportExactFASTA(ctx context.Context, sources []FASTAFileImportSource, lim FASTAFileImportLimits, grouped bool) (out FASTAFileImportReceipt, err error) {''')
a=s.index('\tseen := map[string]bool{}',s.index('func (s *Store) fileTreeImportExactFASTA('));b=s.index('\n\tcatalog := FASTAFileImportCatalog',a)
s=s[:a]+'''\tseen := map[string]fastaGroupedMember{}
\tvar encoded, layoutBytes int64
\trecords, runs := 0, 0
\tput := func(path string, data []byte) error {
\t\top := FileTreeOp{Op: "put", Path: path, Data: data}
\t\treturn w.Apply(&op)
\t}
\tvar group []byte
\tgroupID:=0
\tgroupPath:=func()string{return fmt.Sprintf("/fasta-group-%08d",groupID)}
\tflush:=func()error{
\t\tif len(group)==0{return nil}
\t\tif e:=put(groupPath(),group);e!=nil{return e}
\t\tgroup=nil;groupID++;return nil
\t}
\tobject := func(kind string, data []byte) (fastaGroupedMember, error) {
\t\th := sha256.Sum256(data)
\t\tp := fmt.Sprintf("/%s-%x", kind, h)
\t\tif m,ok:=seen[p];ok{return m,nil}
\t\tif int64(len(data)) > lim.TotalEncodedBytes-encoded {
\t\t\treturn fastaGroupedMember{}, fmt.Errorf("FASTA import: encoded byte budget")
\t\t}
\t\tm:=fastaGroupedMember{Path:p,SHA:h}
\t\tif grouped&&len(data)>0&&len(data)<=65536{
\t\t\tif len(data)>65536-len(group){if e:=flush();e!=nil{return m,e}}
\t\t\tm.Path,m.Offset,m.Bytes=groupPath(),int64(len(group)),int64(len(data))
\t\t\tgroup=append(group,data...)
\t\t}else if e := put(p, data); e != nil {return m,e}
\t\tseen[p] = m
\t\tencoded += int64(len(data))
\t\treturn m,nil
\t}'''+s[b:]
rep('''\t\t\tr.CorePath, r.CoreWireSHA, e = object("core", enc.Core)
\t\t\tif e != nil {
\t\t\t\treturn e
\t\t\t}
\t\t\tif len(enc.Case) > 0 {
\t\t\t\tr.CasePath, r.CaseWireSHA, e = object("case", enc.Case)
\t\t\t\tif e != nil {
\t\t\t\t\treturn e
\t\t\t\t}
\t\t\t}''','''\t\t\tc,e:=object("core",enc.Core)
\t\t\tif e!=nil{return e}
\t\t\tr.CorePath,r.CoreOffset,r.CoreBytes,r.CoreWireSHA=c.Path,c.Offset,c.Bytes,c.SHA
\t\t\tif len(enc.Case)>0{
\t\t\t\tc,e=object("case",enc.Case)
\t\t\t\tif e!=nil{return e}
\t\t\t\tr.CasePath,r.CaseOffset,r.CaseBytes,r.CaseWireSHA=c.Path,c.Offset,c.Bytes,c.SHA
\t\t\t}''')
rep('''\tb, e := json.Marshal(catalog)
\tif e != nil {''','''\tif e:=flush();e!=nil{return out,e}
\tb, e := json.Marshal(catalog)
\tif e != nil {''')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
