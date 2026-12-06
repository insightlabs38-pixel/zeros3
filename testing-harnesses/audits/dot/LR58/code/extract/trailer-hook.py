from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('type repSScursor struct');end=s.index('\n}',i);s=s[:end]+'\n\tlr58Trailer func(int64)(uint64,error)'+s[end:]
a='''if c.rec.Form.trailersInRecipe() {
		if c.rix >= int64(len(c.rec.Trailers)) {
			return nil, 0, nil, repSSrecipeErr("trailer index")
		}
		trailer = c.rec.Trailers[c.rix]
	}'''
b='''if c.rec.Form.trailersInRecipe() {
		if c.lr58Trailer!=nil {
			if trailer,err=c.lr58Trailer(c.rix);err!=nil{return nil,0,nil,err}
		} else {
			if c.rix >= int64(len(c.rec.Trailers)) {return nil,0,nil,repSSrecipeErr("trailer index")}
			trailer=c.rec.Trailers[c.rix]
		}
	}'''
assert s.count(a)==1;s=s.replace(a,b,1)
i=s.index('type lr58Access struct');end=s.index('\n}',i);s=s[:end]+'\n\ttrailer func(int64)(uint64,error)'+s[end:]
a='''cur := &repSScursor{rec: rec, get: get, lim: lim, S: rec.Form.streams(), st: &st}
	var bw'''
b='''cur := &repSScursor{rec: rec, get: get, lim: lim, S: rec.Form.streams(), st: &st}
	if access!=nil {cur.lr58Trailer=access.trailer}
	var bw'''
assert s.count(a)==1;s=s.replace(a,b,1)
p.write_text(s)
