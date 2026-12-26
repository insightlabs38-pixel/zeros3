import pathlib,sys,subprocess,difflib
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text();o=s
def one(a,b):
 global o
 assert o.count(a)==1,(a[:100],o.count(a));o=o.replace(a,b,1)
anchor='// project uses the footer up.'
helper=(d/'field-projection.txt').read_text()
ref=(d.parent/'1941/regression_test.go').read_text();a=ref.index('func arrowRename1941(');b=ref.index('func TestBacklogReferenceFieldIDProjection1941',a)
helper+=ref[a:b].replace('arrowRename1941','pqArrowRename')
one(anchor,helper+'\n'+anchor)
a='func (m *pqMeta) project(read func(off, n int64) ([]byte, error), columns []string, groups []int) (ranges []ComposeRange, total int64, err error) {'
one(a,a+'''
	return m.projectSelected(read,columns,groups,nil)
}
func (m *pqMeta) projectSelected(read func(off, n int64) ([]byte,error), columns []string, groups []int, targets []string) (ranges []ComposeRange,total int64,err error) {''')
one('for i, name := range names {\n\t\tif c := have[name]; len(columns) == 0 || slices.Contains(columns, name) {','''order := make([]int,0,len(names))
	if targets == nil {
		for i,name := range names {
			if len(columns)==0 || slices.Contains(columns,name) {order=append(order,i)}
		}
	} else {
		for _,name:=range columns {order=append(order,slices.Index(names,name))}
	}
	for j,i := range order {
		name:=names[i]
		c := have[name]
		if targets!=nil {schema[c.from].set(4,tcBinary,[]byte(targets[j]))}''')
# Existing code loops over leaves: targets follows flat leaf order.
one('\t\t\tkept = append(kept, i)\n\t\t}\n\t}', '\t\tkept = append(kept, i)\n\t}')
one('for _, l := range leaves {\n\t\t\tcc := cols[l]','for j, l := range leaves {\n\t\t\tcc := cols[l]')
one('off, ok1 := tcGet[int64](md, 9)\n\t\t\tn, ok2 := tcGet[int64](md, 7)','''if targets!=nil {
				path,ok:=tcGet[*tcList](md,3)
				if !ok || path.t!=tcBinary || len(path.items)!=1 {return damaged()}
				old,ok:=path.items[0].([]byte)
				if !ok || string(old)!=columns[j] {return damaged()}
				path.items[0]=[]byte(targets[j])
			}
			off, ok1 := tcGet[int64](md, 9)
			n, ok2 := tcGet[int64](md, 7)''')
one('switch {\n\t\t\tcase !ok || len(kept) == len(names):\n\t\t\tcase string(key) == "ARROW:schema":','''switch {
			case targets!=nil && (string(key)=="pandas" || string(key)=="geo"):
				return refuse("field-ID projection cannot rename name-dependent %s metadata",key)
			case targets!=nil && string(key)=="ARROW:schema":
				if !ok {return damaged()}
				v,err=pqArrowRename(v,kept,names,targets)
				if err!=nil {return refuse("embedded Arrow schema: %v",err)}
				kv.set(2,tcBinary,v)
			case !ok || len(kept) == len(names):
			case string(key) == "ARROW:schema":''')
# A derived footer must fit the same reader bounds.
one('foot := tcAppendFields(nil, meta)\n\tfoot = append(binary.LittleEndian.AppendUint32(foot, uint32(len(foot))), "PAR1"...)','foot := tcAppendFields(nil, meta)\n\tif targets!=nil && len(foot)>pqFooterMax {return refuse("field-ID projected footer exceeds reader budget")}\n\tfoot = append(binary.LittleEndian.AppendUint32(foot, uint32(len(foot))), "PAR1"...)')
# Reuse pinned compose path, preserve existing call signature and CLI behavior.
one('func datasetColumns(cfg syncClientConfig, src, dst [2]string, columns []string, groups []int, headers map[string]string) (*DatasetResult, error) {','''func datasetColumns(cfg syncClientConfig, src, dst [2]string, columns []string, groups []int, headers map[string]string) (*DatasetResult, error) {
	return datasetColumnsSelected(cfg,src,dst,columns,nil,groups,headers)
}
func datasetColumnsSelected(cfg syncClientConfig, src,dst [2]string, columns []string, fields []pqFieldProjection, groups []int, headers map[string]string) (*DatasetResult,error) {''')
one('ranges, size, err := pqProject(s.size, s.read, columns, groups)','''var ranges []ComposeRange
	var size int64
	if fields==nil {ranges,size,err=pqProject(s.size,s.read,columns,groups)} else {ranges,size,err=pqProjectFields(s.size,s.read,fields,groups)}''')
one('[-columns A,B] [-row-groups 0-3,7]', '[-columns A,B | -field-map FIELDS.json] [-row-groups 0-3,7]')
one('var columns, groups *string\n\tvar ifNone','var columns, groups, fieldMap *string\n\tvar ifNone')
one('groups = f.String("row-groups", "", "row groups to keep, from 0 (empty: all)")','groups = f.String("row-groups", "", "row groups to keep, from 0 (empty: all)")\n\t\tfieldMap=f.String("field-map","","ordered JSON array of {id,name} for flat stable-field-ID projection")')
one('res, err = datasetColumns(cfg, src, dst, names, keep, h)','''var fields []pqFieldProjection
		if *fieldMap!="" {
			if len(names)!=0 {fail(errors.New("choose columns or field-map"))}
			file,e:=os.Open(*fieldMap);fail(e)
			raw,e:=readAllLimited(file,int64(pqFooterMax));file.Close();fail(e)
			dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields()
			fail(dec.Decode(&fields))
			var extra any
			if e=dec.Decode(&extra);e!=io.EOF || len(fields)==0 {fail(errors.New("expected nonempty field-map JSON array"))}
		}
		res, err = datasetColumnsSelected(cfg, src, dst, names,fields, keep, h)''')
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
