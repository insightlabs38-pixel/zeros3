from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (e *rgEval) state(');b=s.index('// OptimizeChange is',a);q=s[a:b]
sig='func (e *rgEval) state(name string, whole bool) OptimizeState {'
assert q.count(sig)==1
q=q.replace(sig,sig+'''
    return e.ma2176State(name,whole,nil)
}

func (e *rgEval) ma2176State(name string, whole bool, memo *ma2176Memo) OptimizeState {
    var prev *rgEval
    if memo!=nil {
        prev=memo.prev
        clear(memo.status)
        memo.prev=e
    }''')
old='''if e.req[v] == 0 {
			continue'''
assert q.count(old)==1
q=q.replace(old,'''if e.req[v] == 0 {
            if memo!=nil {memo.rows[v].ok=false}
			continue''')
old='''ps := rgProbes(nd.size)
		var c4, c64, r4, d4 float64
		for k, p := range ps {
			rs := g.readStats(e, v, p[0], p[1])
			if k < 8 {
				c4, r4, d4 = c4+rs.US/8, r4+float64(rs.Records)/8, d4+float64(rs.Decoded)/8
			} else {
				c64 += rs.US / 4
			}
		}'''
assert q.count(old)==1
q=q.replace(old,'''var c4,c64,r4,d4 float64
        if memo!=nil && prev!=nil && memo.rows[v].ok && memo.same(e,prev,v,0) {
            old:=memo.rows[v]
            c4,c64,r4,d4=old.c4,old.c64,old.records,old.decoded
            ma2176Hits.Add(1)
        } else {
            ps:=rgProbes(nd.size)
            for k,p:=range ps {
                rs:=g.readStats(e,v,p[0],p[1])
                if k<8 {
                    c4,r4,d4=c4+rs.US/8,r4+float64(rs.Records)/8,d4+float64(rs.Decoded)/8
                } else {
                    c64+=rs.US/4
                }
            }
            if memo!=nil {memo.rows[v]=ma2176ProbeRow{c4,c64,r4,d4,true}}
        }''')
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) AuthorityOptimize(');b=s.index('const authorityMemo',a);q=s[a:b]
old='rep.Current = cur.state("current", true)'
assert q.count(old)==1
q=q.replace(old,'''var probeMemo *ma2176Memo
    if ma2176Mode.Load()!=0 && len(g.nodes)<=8192 {
        probeMemo=&ma2176Memo{rows:make([]ma2176ProbeRow,len(g.nodes)),status:make([]byte,len(g.nodes))}
    }
    rep.Current=cur.ma2176State("current",true,probeMemo)''')
q=q.replace('rep.Local=loc.state("local",true)','rep.Local=loc.ma2176State("local",true,probeMemo)')
q=q.replace('rep.Planned=e.state(pol.Algorithm,true)','rep.Planned=e.ma2176State(pol.Algorithm,true,probeMemo)')
assert q.count('probeMemo')==5
p.write_text(s[:a]+q+s[b:]+'''
type ma2176ProbeRow struct { c4,c64,records,decoded float64; ok bool }
type ma2176Memo struct {prev *rgEval; rows []ma2176ProbeRow; status []byte}
var ma2176Mode atomic.Int32
var ma2176Hits atomic.Int64
func (m *ma2176Memo) same(e,prev *rgEval,v int32,depth int)bool {
    if e.g!=prev.g || depth>authHardDepth+1 || len(e.sel)!=len(prev.sel) || e.sel[v]<0 || e.sel[v]!=prev.sel[v] {return false}
    switch m.status[v] {case 1,3:return false;case 2:return true}
    m.status[v]=1
    for _,b:=range e.opt(v).bases {
        if !m.same(e,prev,b,depth+1) {m.status[v]=3;return false}
    }
    m.status[v]=2
    return true
}
''')
