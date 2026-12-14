from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''func (g *rgGraph) warmPass(m *authMigrator, prm dwDcoreParams, tables *dwDcoreTables, bases []int32, need, trial map[int32][]int32) {
	locs := g.pol.Locality'''
b='''var ma3123Mode atomic.Uint32
var ma3123Raw, ma3123Packed, ma3123Rejected atomic.Int64

func (g *rgGraph) warmPass(m *authMigrator, prm dwDcoreParams, tables *dwDcoreTables, bases []int32, need, trial map[int32][]int32) {
	locs := g.pol.Locality
    compactFirst:=need!=nil&&ma3123Mode.Load()!=0
    firstLimit:=rgPredictBytes
    if ma3123Mode.Load()==2{firstLimit=16}
    var firstBytes atomic.Int64
    reserve:=func(n int64)bool{
        for {
            used:=firstBytes.Load()
            if n>firstLimit-used{return false}
            if firstBytes.CompareAndSwap(used,used+n){return true}
        }
    }'''
assert s.count(a)==1;s=s.replace(a,b)
a='''		tri[i], triEst[i] = make([][]dwDcoreOp, len(trial[u])*len(locs)), make([]int64, len(trial[u]))
		for k, v := range trial[u] {'''
b='''		tri[i], triEst[i] = make([][]dwDcoreOp, len(trial[u])*len(locs)), make([]int64, len(trial[u]))
        if compactFirst{triP[i]=make([][]rgProgOp,len(tri[i]))}
		for k, v := range trial[u] {'''
assert s.count(a)==1;s=s.replace(a,b)
a='''				tri[i][k*len(locs)+l] = ops
				if loc == 0 {'''
b='''                if need!=nil && loc!=0 && len(ops)>0{
                    if compactFirst {
                        n:=int64(len(ops))*16
                        if reserve(n) {
                            if p:=rgCompact(ops);p!=nil{
                                triP[i][k*len(locs)+l]=p
                                ma3123Packed.Add(n)
                            }else{
                                firstBytes.Add(-n)
                                ma3123Rejected.Add(1)
                            }
                        }else{ma3123Rejected.Add(1)}
                        continue
                    }
                    ma3123Raw.Add(int64(cap(ops))*56)
                }
				tri[i][k*len(locs)+l] = ops
				if loc == 0 {'''
assert s.count(a)==1;s=s.replace(a,b)
a='''					g.preProg[rgPreKey{v, u, int32(l)}] = triP[i][k*len(locs)+l]
					continue'''
b='''					g.preProg[rgPreKey{v, u, int32(l)}] = triP[i][k*len(locs)+l]
                    if compactFirst && l==0{g.preFor[v]=append(g.preFor[v],u)}
					continue'''
assert s.count(a)==1;s=s.replace(a,b)
a='''		if j.sub != 'm' || len(g.preOps) == 0 {'''
b='''		if j.sub != 'm' || (len(g.preOps) == 0 && (ma3123Mode.Load()==0||len(g.preProg)==0)) {'''
assert s.count(a)==1;s=s.replace(a,b)
# With a short custom locality list, slot zero can be rejected while a
# later, smaller trial fits. Count once per pair for target-end cleanup.
a='''		for k, v := range trial[u] {
			for l, loc := range locs {
				if triP[i] != nil && triP[i][k*len(locs)+l] != nil {
					g.preProg[rgPreKey{v, u, int32(l)}] = triP[i][k*len(locs)+l]
                    if compactFirst && l==0{g.preFor[v]=append(g.preFor[v],u)}
					continue'''
b='''		for k, v := range trial[u] {
            cleanup:=false
			for l, loc := range locs {
				if triP[i] != nil && triP[i][k*len(locs)+l] != nil {
					g.preProg[rgPreKey{v, u, int32(l)}] = triP[i][k*len(locs)+l]
                    if compactFirst && !cleanup{g.preFor[v]=append(g.preFor[v],u);cleanup=true}
					continue'''
assert s.count(a)==1;s=s.replace(a,b)
a='''				if l == 0 {
					g.preFor[v] = append(g.preFor[v], u)
				}'''
b='''				if l == 0 {
					g.preFor[v] = append(g.preFor[v], u)
                    cleanup=true
				}'''
assert s.count(a)==1;s=s.replace(a,b)
Path(sys.argv[2]).write_text(s)
