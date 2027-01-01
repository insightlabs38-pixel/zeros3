from pathlib import Path
import sys
p=Path(sys.argv[1]);alltext=p.read_text();a=alltext.index('// 16zx2. Views:');z=alltext.index('// 16zx3. Stages:',a);head,tail=alltext[:a],alltext[z:];s=alltext[a:z]
def sub(a,b):
 global s
 assert s.count(a)==1,a[:100]
 s=s.replace(a,b,1)
a=s.index('func (s *Store) viewRecords(');z=s.index('// ViewRecordsScan',a)
f=s[a:z].replace('(ViewMember, *RecordsReader, func(), error)', '(ViewMember, string, *RecordsReader, func(), error)').replace('return ViewMember{}, nil, nil,','return ViewMember{}, "", nil, nil,').replace('return m, rd, done, nil','return m, x.lease.Record.Cut, rd, done, nil')
s=s[:a]+f+s[z:]
assert s.count('m, rd, done, err := s.viewRecords(id, name, o)')==2
s=s.replace('m, rd, done, err := s.viewRecords(id, name, o)','m, _, rd, done, err := s.viewRecords(id, name, o)')
sub('// ViewRead is a range of a file of a view.', '''// viewScanReply exposes the same existing JSON scan replies through a named
// immutable collection member of a view, not through a caller-supplied root ID.
func(s *Store) viewScanReply(ctx context.Context,id,name,mode string,o *owner,args url.Values)(any,error){
	if id==""||name==""{return nil,viewErr("a record scan needs a view and member")}
	var op string
	var allowed []string
	switch mode{
	case "typed":op="GET typed/scan";allowed=[]string{"q"}
	case "records":op="GET scan";allowed=[]string{"from","to","prefix","after","reverse","limit","values"}
	default:return nil,viewErr("scan is typed or records")
	}
	q:=url.Values{}
	for k,v:=range args{
		if k=="view"||k=="member"||k=="scan"{continue}
		if !slices.Contains(allowed,k){return nil,viewErr("parameter %q is not a %s scan option",k,mode)}
		q[k]=slices.Clone(v)
	}
	m,cut,rd,done,err:=s.viewRecords(id,name,o)
	if err!=nil{return nil,err}
	defer done()
	defer rd.Close()
	q.Set("id",m.ID);q.Set("gen",strconv.FormatUint(m.Generation,10))
	result,err:=s.recordsOp(ctx,op,q.Encode(),nil)
	if err!=nil{return nil,err}
	return struct{
		View,Cut string
		Member ViewMember `json:"member"`
		Reply any `json:"reply"`
	}{id,cut,m,result},nil
}

// ViewRead is a range of a file of a view.''')
sub('q := parseVolQuery(rawQuery, "view", "path", "offset", "member", "after")','''args:=[]string{"view","path","offset","member","after"}
	if rawPath==zeros3ViewPath&&r.Method==http.MethodGet{
		args=append(args,"scan","q","from","to","prefix","reverse","limit","values")
	}
	q := parseVolQuery(rawQuery,args...)''')
sub('case op == "GET "+zeros3ViewPath && id == "":','''case op == "GET "+zeros3ViewPath && q.q.Has("scan"):
		res,err=s.viewScanReply(r.Context(),id,q.q.Get("member"),q.q.Get("scan"),o,q.q)
		if err!=nil{writeRecordsError(w,err);return}
	case op == "GET "+zeros3ViewPath && (q.q.Has("q")||q.q.Has("from")||q.q.Has("to")||q.q.Has("prefix")||q.q.Has("reverse")||q.q.Has("limit")||q.q.Has("values")):
		err=viewErr("scan parameters require scan=typed or scan=records")
	case op == "GET "+zeros3ViewPath && id == "":''')
# Explicit JSON names for cut metadata.
s=s.replace('View,Cut string\n\t\tMember ViewMember','View string `json:"view"`\n\t\tCut string `json:"cut"`\n\t\tMember ViewMember')
p.write_text(head+s+tail)
