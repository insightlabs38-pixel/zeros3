from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
probe=len(sys.argv)>3 and sys.argv[3]=='probe'
a='func nativeObjectDescriptionWithRosters(item nativeBatchItem, requested nativeBatchObject, rosters [][]syncChunkDescriptor) (syncObjectDescriptor, error) {'
one(a,'''type nativeApprovedRoster struct{logical int64; err error}

func nativeApproveSourceRosters(rosters [][]syncChunkDescriptor) []nativeApprovedRoster {
	out:=make([]nativeApprovedRoster,len(rosters))
	for i,list:=range rosters {
		x:=&out[i]
		for _,c:=range list {
			_,norm,e:=normalizedSyncDigest(c.SHA256,c.Length)
			if e!=nil||c.SHA256!=norm {
				x.err=errors.New("invalid shared source roster chunk")
				break
			}
			x.logical+=c.Length
		}
	}
	return out
}

'''+('var ma2657UseApproved bool\n\n' if probe else '')+a+'''
	return nativeObjectDescriptionUsingApproved(item,requested,rosters,nil)
}
func nativeObjectDescriptionUsingApproved(item nativeBatchItem, requested nativeBatchObject, rosters [][]syncChunkDescriptor, approved []nativeApprovedRoster) (syncObjectDescriptor, error) {''')
one('		desc.Chunks = rosters[desc.NativeRoster-1]','''		slot:=desc.NativeRoster-1
		desc.Chunks = rosters[slot]
		if approved!=nil {
			if slot>=len(approved){return desc,errors.New("incomplete shared source roster validation")}
			p:=approved[slot]
			if p.err!=nil{return desc,p.err}
			if p.logical!=desc.Size{return desc,errors.New("shared source roster lengths disagree with object size")}
			return desc,nil
		}''')
i=s.index('func planNativeReplWindow(');j=s.index('// runNativeReplWindow',i)
m=s[i:j]
insert='	var approved []nativeApprovedRoster\n'
insert+=('	if ma2657UseApproved && len(rosters)>0 {' if probe else '	if len(rosters)>0 {')
insert+='approved=nativeApproveSourceRosters(rosters)}\n'
assert m.count('	for i, item := range from {')==1
m=m.replace('	for i, item := range from {',insert+'	for i, item := range from {')
old='nativeObjectDescriptionWithRosters(item, source[i], rosters)'
assert m.count(old)==1
m=m.replace(old,'nativeObjectDescriptionUsingApproved(item, source[i], rosters,approved)')
Path(sys.argv[2]).write_text(s[:i]+m+s[j:])
