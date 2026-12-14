from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def replace(a,b):
    global s
    assert s.count(a)==1, a
    s=s.replace(a,b,1)
a='''	vops        map[int32]map[int32][]dwDcoreOp    // plain programs discovery verified (target -> base), reused by the encoder'''
replace(a,a+'''
    ma3124VProg map[int32]map[int32][]rgProgOp''')
a='''	g.vops = map[int32]map[int32][]dwDcoreOp{}'''
replace(a,a+'''
    if ma3124Mode.Load()!=0{g.ma3124VProg=map[int32]map[int32][]rgProgOp{}}''')
assert s.count('delete(g.vops, v)')==4
s=s.replace('delete(g.vops, v)','delete(g.vops, v)\n        delete(g.ma3124VProg,v)')
a='''type rgPreEst struct {
	est int64
	ops []dwDcoreOp
}'''
replace(a,'''var ma3124Mode atomic.Uint32
var ma3124Raw,ma3124Compact,ma3124Miss atomic.Int64

type rgPreEst struct {
	est int64
	ops []dwDcoreOp
    prog []rgProgOp
}''')
a='''	var triBytes atomic.Int64
	triEst := make([][]int64, len(bases))'''
replace(a,'''	var triBytes atomic.Int64
    var verifyBytes atomic.Int64
    verifyCap:=rgPredictBytes
    if ma3124Mode.Load()==2 {verifyCap=16}
    reserve:=func(n int64)bool{
        for {
            used:=verifyBytes.Load()
            if n>verifyCap-used{return false}
            if verifyBytes.CompareAndSwap(used,used+n){return true}
        }
    }
	triEst := make([][]int64, len(bases))''')
a='''			ops := x.Match(target)
			res[i][k], ok[i][k] = rgPreEst{dwDcoreEstimateProgram(ops, dwDcoreEstimateOpts{}).Est, ops}, true'''
replace(a,'''			ops := x.Match(target)
            pe:=rgPreEst{est:dwDcoreEstimateProgram(ops,dwDcoreEstimateOpts{}).Est}
            if ma3124Mode.Load()==0{
                pe.ops=ops
                ma3124Raw.Add(int64(cap(ops))*56)
            }else if n:=int64(len(ops))*16;len(ops)>0&&reserve(n){
                pe.prog=rgCompact(ops)
                if pe.prog!=nil{ma3124Compact.Add(n)}else{verifyBytes.Add(-n);ma3124Miss.Add(1)}
            }else if len(ops)>0{ma3124Miss.Add(1)}
			res[i][k], ok[i][k] = pe, true''')
a='''				if pe, ok := g.preEst[[2]int32{v, u}]; ok && loc == 0 && need == nil {
					ops = pe.ops // pass 2: the verify program of pass 1 (read only while workers run)
				} else {
					ops = x.MatchLocal(target, loc)
				}'''
replace(a,'''				if pe, ok := g.preEst[[2]int32{v, u}]; ok && loc == 0 && need == nil {
                    if pe.prog!=nil{
                        if triP[i]==nil{triP[i]=make([][]rgProgOp,len(tri[i]))}
                        triP[i][k*len(locs)+l]=pe.prog
                        triEst[i][k]=pe.est
                        continue
                    }
                    if pe.ops!=nil{ops=pe.ops}else{ops=x.MatchLocal(target,loc)}
				} else {
					ops = x.MatchLocal(target, loc)
				}''')
replace('''		triP[i] = make([][]rgProgOp, len(tri[i]))
		var n int64''','''		if triP[i]==nil{triP[i]=make([][]rgProgOp,len(tri[i]))}
		var n int64''')
replace('''					g.preProg[rgPreKey{v, u, int32(l)}] = triP[i][k*len(locs)+l]
					continue''','''					g.preProg[rgPreKey{v, u, int32(l)}] = triP[i][k*len(locs)+l]
                    if l==0{g.preFor[v]=append(g.preFor[v],u)}
					continue''')
replace('rgPreEst{triEst[i][k], ops}','rgPreEst{est:triEst[i][k],ops:ops}')
a='''			if g.vops[v] == nil {
				g.vops[v] = map[int32][]dwDcoreOp{}
			}
			g.vops[v][u] = pe.ops'''
replace(a,'''            if pe.prog!=nil{
                if g.ma3124VProg[v]==nil{g.ma3124VProg[v]=map[int32][]rgProgOp{}}
                g.ma3124VProg[v][u]=pe.prog
            }else if pe.ops!=nil{
                if g.vops[v]==nil{g.vops[v]=map[int32][]dwDcoreOp{}}
                g.vops[v][u]=pe.ops
            }''')
replace('''		if j.sub != 'm' || len(g.preOps) == 0 {''','''		if j.sub != 'm' || (len(g.preOps)==0 && (ma3124Mode.Load()==0||len(g.preProg)==0)) {''')
a='''		j.tr = make([]rgTrial, len(g.pol.Locality))
		for l, p := range preP[i] {'''
replace(a,'''		j.tr = make([]rgTrial, len(g.pol.Locality))
        if j.sub=='m' {
            if p:=g.ma3124VProg[v][j.bases[0]];p!=nil{
                for l,loc:=range g.pol.Locality{
                    if loc==0{
                        if pre[i]==nil{pre[i]=make([][]dwDcoreOp,len(g.pol.Locality))}
                        if pre[i][l]==nil{pre[i][l]=rgProgOps(p,target,xs)}
                    }
                }
            }
        }
		for l, p := range preP[i] {''')
a='''				ops, ok := g.vops[v][u]
				if !ok || loc != 0 {'''
replace(a,'''				ops, ok := g.vops[v][u]
                if !ok && loc==0{
                    if p:=g.ma3124VProg[v][u];p!=nil{
                        ops=rgProgOps(p,target,[][]byte{b})
                        ok=ops!=nil
                    }
                }
				if !ok || loc != 0 {''')
Path(sys.argv[2]).write_text(s)
