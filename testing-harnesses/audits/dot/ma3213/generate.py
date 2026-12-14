from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
start=s.index('// authAvailable reports whether')
end=s.index('type authVLoc struct',start)
body=s[start:end]
needle='''	if r, lerr := s.authLoad(sha); lerr != nil || r == nil {
		return false, nil
	}
	var res reachabilityResult'''
insert='''	r, lerr := s.authLoad(sha)
    if lerr != nil || r == nil { return false, nil }
    if ma3213Direct.Load() && r.Form == authFormPin && r.Depth == 0 && len(r.Bases) == 0 {
        // This is the point proof's own read, not the earlier routing probe.
        fresh,err:=s.authLoad(sha)
        if err!=nil{return true,err}
        if fresh==nil{return true,fmt.Errorf("%w: %x",errAuthMissing,sha[:6])}
        if fresh.Form==authFormPin && fresh.Depth==0 && len(fresh.Bases)==0 {
            if fresh.Size!=man.TotalLength{return true,errAuthMismatch}
            ma3213FastUses.Add(1)
            for _,p:=range fresh.Pieces{
                if n,err:=s.casStat(p.SHA);err!=nil||n!=p.Len{
                    return true,fmt.Errorf("component %x unavailable",p.SHA[:6])
                }
            }
            return true,nil
        }
        // A different form now decides the body; use the existing full walk.
    }
	var res reachabilityResult'''
assert body.count(needle)==1
body=body.replace(needle,insert)
s=s[:start]+'''var ma3213Direct atomic.Bool
var ma3213FastUses atomic.Int64

'''+body+s[end:]
b.write_text(s)
