from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
s=s.replace('auditGCReport(apply, rr, nil)','auditGCReport(apply, rr, nil,nil)')
s=s.replace('auditGCReport(apply bool, rr reachabilityResult, usage func() []packUsage)','auditGCReport(apply bool, rr reachabilityResult, usage func() []packUsage, loose *fileScanTotals)')
o='scanErr = walk(filepath.Join(store.root, "manifests")'
assert s.count(o)==1
s=s.replace(o,'''if loose != nil {
		loose.totalCount=res.ChunksScanned
		loose.totalBytes=res.ReachablePayloadBytes+res.ReclaimablePayloadBytes
	}
	'''+o)
s=s.replace('auditTierStatus(rr, nil)','auditTierStatus(rr, nil,nil)')
s=s.replace('auditTierStatus(rr reachabilityResult, usage func() []packUsage)','auditTierStatus(rr reachabilityResult, usage func() []packUsage, loose *fileScanTotals)')
a=s.index('func (s *Store) auditTierStatus');b=s.index('	var usages',a)
q=s[a:b]
i=q.index('	scan, err')
q=q[:i]+'''	if loose==nil {
		scan,err:=walkFileBytes(filepath.Join(s.root,"chunks"),func(string)bool{return false})
		if err!=nil{return res,err}
		loose=&scan
	}
	res.LooseChunks,res.LooseBytes=loose.totalCount,loose.totalBytes
'''
p.write_text(s[:a]+q+s[b:])
