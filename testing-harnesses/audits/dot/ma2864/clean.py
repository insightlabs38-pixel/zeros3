from pathlib import Path
import sys
source=Path(sys.argv[1]).read_text()
experiment=Path(sys.argv[2]).read_text()
a=source.index('func (rs *locRunSet) bind(files')
b=source.index('// build derives runs',a)
code=source[a:b]
f=code.index('\tbyKey :=')
g=code.index('\tvar runs',f)
h=code.index('\ttype acct',g)
code=code[:f]+code[g:h]+'''	if locRunFenceWorth(files,runs) {
		if lookup:=locRunFileFence(files);lookup!=nil {
			return rs.bindFencedRuns(files,runs,lookup)
		}
	}
'''+code[f:g]+code[h:]
a1=experiment.index('func ma2857Nibble(');b1=experiment.index('func ma2857Lookup(',a1)
pre=experiment[a1:b1].replace('ma2857Nibble','locRunFenceNibble').replace('ma2857Bucket','locRunFenceBucket')
a1=b1;b1=experiment.index('func (rs *locRunSet) ma2857Bind(',a1)
look=experiment[a1:b1]
i=look.index('\tfor i,f:=range files')
# First occurrence is inside the old map factory; keep only validation onwards.
i=look.index('\n\tfor i,f:=range files',i)+1
k=look.index('\tvar fence',i)
j=look.index('\treturn func(k locPackKey)(int,bool){',k)
struct='''// locRunFenceWorth screens scratch cost; run rows still determine
// actual coverage. Small and sparse inventories keep the existing maps.
func locRunFenceWorth(files []packInventoryFile,runs []*locRun)bool{
	if len(files)<4096||len(files)>=packIdxMask{return false}
	left:=len(files)
	for _,r:=range runs{
		if len(r.packs)>=left{return true}
		left-=len(r.packs)
	}
	return false
}

func locRunFileFence(files []packInventoryFile)func(locPackKey)(int,bool){
'''+look[i:k].replace('return base()','return nil')+'''	fence:=make([]uint32,int(numTiers)*(1<<12)+1)
	j:=0
	for i,f:=range files{
		p,_:=locRunFenceBucket(f.t,strings.TrimSuffix(f.name,packFileSuffix))
		for j<=p { fence[j]=uint32(i);j++ }
	}
	for j<len(fence){fence[j]=uint32(len(files));j++}
'''+look[j:]
struct=struct.replace('ma2857Bucket','locRunFenceBucket')
struct=struct.replace('lo,hi:=0,len(files)\n\t\tif len(fence)>0{\n\t\t\tp,ok:=locRunFenceBucket(k.t,k.id)\n\t\t\tif !ok {return 0,false}\n\t\t\tlo,hi=int(fence[p]),int(fence[p+1])\n\t\t}', 'p,ok:=locRunFenceBucket(k.t,k.id)\n\t\tif !ok{return 0,false}\n\t\tlo,hi:=int(fence[p]),int(fence[p+1])')
assert 'base()' not in struct and 'bits==' not in struct and 'ma2857' not in struct
a1=b1;b1=experiment.index('// build derives runs',a1)
tail=experiment[a1:b1]
i=tail.index('\ttype acct')
tail='''// bindFencedRuns uses one account per inventory ordinal. As in bind,
// first appearance in usable runs controls the published pack numbering.
func (rs *locRunSet) bindFencedRuns(files []packInventoryFile,runs []*locRun,lookup func(locPackKey)(int,bool))(*packState,[]packInventoryFile,error){
'''+tail[i:]
assert 'ma2857' not in tail
Path(sys.argv[3]).write_text(source[:a]+code+pre+struct+tail+source[b:])
