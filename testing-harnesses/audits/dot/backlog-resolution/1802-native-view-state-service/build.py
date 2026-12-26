from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 if s.count(a)!=1:raise ValueError((a[:100],s.count(a)))
 s=s.replace(a,b)
one('''func (s *Store) ViewState(ctx context.Context, id string) (*ViewStateIdentity, error) {
	if e := ctx.Err(); e != nil {''','''func (s *Store) ViewState(ctx context.Context, id string) (*ViewStateIdentity, error) {
	return s.viewState(ctx,id,nil)
}
func(s *Store) viewState(ctx context.Context,id string,o *owner)(*ViewStateIdentity,error){
	if e := ctx.Err(); e != nil {''')
# exact unique local method region only
a=s.index('func(s *Store) viewState(');b=s.index('// viewCut',a);part=s[a:b];assert part.count('s.views.use(id, nil)')==1;s=s[:a]+part.replace('s.views.use(id, nil)','s.views.use(id, o)')+s[b:]
one('q := parseVolQuery(rawQuery, "view", "path", "offset")','q := parseVolQuery(rawQuery, "view", "path", "offset","state")')
one('''	case err != nil:
	case op == "GET "+zeros3ViewPath && id == "":''','''	case err != nil:
	case q.q.Has("state")&&(op!="GET "+zeros3ViewPath||id==""||q.q.Get("state")!="1"||q.q.Has("path")||q.q.Has("offset")):
		err=viewErr("state=1 needs one view and no other operation")
	case op=="GET "+zeros3ViewPath&&q.q.Get("state")=="1":
		res,err=s.viewState(r.Context(),id,o)
	case op == "GET "+zeros3ViewPath && id == "":''')
one('  list; show VIEW; renew VIEW; end VIEW','  list; show VIEW; renew VIEW; end VIEW; state VIEW (exact normalized revision identity)')
one('''"list": {0, 0}, "show": {1, 1}, "renew": {1, 1}, "end": {1, 1}, "ls": {1, 2}, "cat": {2, 2}, "copy": {1, captureMembers + 1},''','''"list": {0, 0}, "show": {1, 1}, "renew": {1, 1}, "end": {1, 1}, "state": {1,1}, "ls": {1, 2}, "cat": {2, 2}, "copy": {1, captureMembers + 1},''')
one('''		case "show", "renew":
			var r ViewRecord
			if err := viewCall(cfg, http.MethodGet, url.Values{"view": {id}}, nil, &r); err != nil {
				return err
			}
			volPrint(r)
		case "end":''','''		case "show", "renew":
			var r ViewRecord
			if err := viewCall(cfg, http.MethodGet, url.Values{"view": {id}}, nil, &r); err != nil {
				return err
			}
			volPrint(r)
		case "state":
			var r ViewStateIdentity
			if err:=viewCall(cfg,http.MethodGet,url.Values{"view":{id},"state":{"1"}},nil,&r);err!=nil{return err};volPrint(r)
		case "end":''')
Path(sys.argv[2]).write_text(s)
