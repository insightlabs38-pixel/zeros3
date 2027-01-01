from pathlib import Path
import sys
p=Path(sys.argv[1]);alltext=p.read_text();a=alltext.index("// 16zx2. Views:");z=alltext.index("// 16zx3. Stages:",a);head,tail=alltext[:a],alltext[z:];s=alltext[a:z]
def sub(a,b):
 global s
 assert s.count(a)==1,a[:100]
 s=s.replace(a,b,1)
sub('viewSelectVersion = 2 // of the file of a view with a selection, which older builds would not show','viewSelectVersion = 2 // of the file of a view with a selection, which older builds would not show\n\tviewRecordsVersion = 3 // views containing record collections; older builds must not infer a file root')
sub('Kind       string `json:"kind"` // snapshot, volume or tree','Kind       string `json:"kind"` // snapshot, volume, tree or records')
sub('Files      int64  `json:"files,omitempty"`\n\tBytes      int64  `json:"bytes,omitempty"`\n\t// Select','Files      int64  `json:"files,omitempty"`\n\tBytes      int64  `json:"bytes,omitempty"`\n\tRecords int64 `json:"records,omitempty"`\n\tRows int64 `json:"rows,omitempty"`\n\t// Select')
sub('if m.Path = m.Name + "/"; m.Kind == "volume" {\n\t\tm.Path = m.Name + ".img"\n\t}', 'if m.Path = m.Name + "/"; m.Kind == "volume" {\n\t\tm.Path = m.Name + ".img"\n\t} else if m.Kind == "records" {\n\t\tm.Path = "" // read through the record interfaces, not a virtual S3 file\n\t}')
sub('case "volume", "tree":\n\t\t\tok = ok && m.Bucket == "" && m.Prefix == ""','case "volume", "tree", "records":\n\t\t\tok = ok && m.Bucket == "" && m.Prefix == ""')
sub('m.Files, m.Bytes = 0, 0\n\t\tm.setPath()', 'm.Files, m.Bytes, m.Records, m.Rows = 0, 0, 0, 0\n\t\tm.setPath()')
sub('var live []CaptureMember\n\tvar at []int\n\tfor i := range rec.Members {','''var live []CaptureMember
	var at []int
	if slices.ContainsFunc(rec.Members,func(m ViewMember)bool{return m.Kind=="records"}) {
		x.lease.Version = viewRecordsVersion
	}
	for i := range rec.Members {''')
sub('map[string]error{"snapshot": errNoSuchSnapshot, "volume": errNoSuchVolume, "tree": errNoSuchFileTree} {','map[string]error{"snapshot": errNoSuchSnapshot, "volume": errNoSuchVolume, "tree": errNoSuchFileTree, "records":errNoSuchRecords} {')
sub('map[string]error{"volume": errNoSuchVolume, "tree": errNoSuchFileTree}[m.Kind]','map[string]error{"volume": errNoSuchVolume, "tree": errNoSuchFileTree,"records":errNoSuchRecords}[m.Kind]')
sub('if rec.Members[i].Select != nil {\n\t\t\treturn viewErr("member %s shows a selection already", name)','if rec.Members[i].Kind == "records" { return viewErr("member %s is a record collection, not a file selection",name) }\n\t\tif rec.Members[i].Select != nil {\n\t\t\treturn viewErr("member %s shows a selection already", name)')
sub('x.lease.Version = viewSelectVersion\n\t\tif q.From != "" {','x.lease.Version = max(x.lease.Version,viewSelectVersion)\n\t\tif q.From != "" {')
sub('errors.Is(err, errNoSuchFileTree) {\n\t\t\treturn err\n\t\t} else if err != nil {\n\t\t\treturn fmt.Errorf("%w: %w", errVolumeConflict, err)', 'errors.Is(err, errNoSuchFileTree) || errors.Is(err,errNoSuchRecords) {\n\t\t\treturn err\n\t\t} else if err != nil {\n\t\t\treturn fmt.Errorf("%w: %w", errVolumeConflict, err)')
sub('if m.Kind == "tree" {\n\t\t\tk = fileTreeKind\n\t\t}\n\t\tr, err := s.typedRoot(k, m.ID, m.Generation)','if m.Kind == "tree" {\n\t\t\tk = fileTreeKind\n\t\t} else if m.Kind == "records" {\n\t\t\tk = recordKind\n\t\t}\n\t\tr, err := s.typedRoot(k, m.ID, m.Generation)')
sub('m.Generation, m.Commitment = r.gen, hex.EncodeToString(r.commit[:])\n\tif r.tree != nil {','m.Generation, m.Commitment = r.gen, hex.EncodeToString(r.commit[:])\n\tif r.rec != nil {\n\t\tm.Records,m.Rows,m.Bytes = r.rec.Records,r.rec.Rows,r.rec.ValueBytes\n\t} else if r.tree != nil {')
sub('l.Version != viewVersion && l.Version != viewSelectVersion || l.Record.View','l.Version != viewVersion && l.Version != viewSelectVersion && l.Version != viewRecordsVersion || l.Version != viewRecordsVersion && slices.ContainsFunc(l.Record.Members,func(m ViewMember)bool{return m.Kind=="records"}) || l.Record.View')
sub('for _, m := range x.lease.Record.Members {\n\t\tx.by[m.Path] = &viewRoot','for _, m := range x.lease.Record.Members {\n\t\tif m.Kind == "records" { continue }\n\t\tx.by[m.Path] = &viewRoot')
sub('defer keepView(cfg, &rec)()\n\tres.View, res.Cut, res.Out','''for _, m := range rec.Members {
		if m.Kind=="records" && (len(only)==0 || slices.Contains(only,m.Name)) {
			return res,fmt.Errorf("view: member %s is a record collection; copy files with an explicit member list, export records separately",m.Name)
		}
	}
	defer keepView(cfg, &rec)()
	res.View, res.Cut, res.Out''')
site='// ---- native requests ---------------------------------------------------------------------\n\n// ViewRead is a range of a file of a view.'
sub(site,'''// ---- native requests ---------------------------------------------------------------------

// viewRecords opens the collection of this immutable cut, while holding the view.
// The caller must close the reader before releasing the use.
func (s *Store) viewRecords(id,name string,o *owner) (ViewMember,*RecordsReader,func(),error) {
	x,done,err:=s.views.use(id,o)
	if err!=nil {return ViewMember{},nil,nil,err}
	for _,m:=range x.lease.Record.Members {
		if m.Name!=name || m.Kind!="records" {continue}
		rd,err:=s.RecordsOpen(m.ID,m.Generation)
		if err!=nil {done();return ViewMember{},nil,nil,err}
		if hex.EncodeToString(rd.root.commit[:])!=m.Commitment {rd.Close();done();return ViewMember{},nil,nil,errVolumeConflict}
		return m,rd,done,nil
	}
	done()
	return ViewMember{},nil,nil,viewErr("no record member %q",name)
}

// ViewRecordsScan reads native records of one named member at the cut, using
// the ordinary record-scan semantics and borrowed callback values.
func (s *Store) ViewRecordsScan(id,name string,o *owner,q RecordsScan,fn func(Record)error) (ViewMember,string,error) {
	if fn==nil{return ViewMember{},"",viewErr("records scan needs a callback")}
	m,rd,done,err:=s.viewRecords(id,name,o)
	if err!=nil{return m,"",err}
	defer done()
	defer rd.Close()
	next,err:=rd.Scan(q,fn)
	return m,next,err
}

// ViewTypedScan reads typed rows of a named member at precisely the same cut
// as the view's other members. The existing scan token binds the generation.
func (s *Store) ViewTypedScan(id,name string,o *owner,q TypedScan,fn func(*TypedRow)error) (ViewMember,TypedScanned,error) {
	if fn==nil{return ViewMember{},TypedScanned{},viewErr("typed scan needs a callback")}
	m,rd,done,err:=s.viewRecords(id,name,o)
	if err!=nil{return m,TypedScanned{},err}
	defer done()
	defer rd.Close()
	tr,err:=typedReaderOf(rd)
	if err!=nil{return m,TypedScanned{},err}
	st,err:=tr.Scan(q,fn)
	return m,st,err
}

// ViewRead is a range of a file of a view.''')
p.write_text(head+s+tail)
