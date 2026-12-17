from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
i=s.index("func (s *Store) reachabilityScanOpts")
j=s.index("\n// chunkFailure",i)
m=s[i:j]
needle='''	var histObjs []historyNamespaceObject
	if o.mark != nil {'''
new='''	var histObjs []historyNamespaceObject
	var groups [][]*historyVersionEntry
	var historyRows int
	grouped := compactReachHistoryMA4918.Load() && o.obs == nil && o.mark == nil && o.graph == nil && o.memo == nil
	if grouped {
		histObjs, groups, historyRows, err = s.captureReachHistoryMA4918()
	} else if o.mark != nil {'''
assert m.count(needle)==1
m=m.replace(needle,new)
m=m.replace("n := len(snapIssues) + len(histObjs)","if !grouped { historyRows = len(histObjs) }\n\tn := len(snapIssues) + historyRows")
old='''	for _, o := range histObjs {
		steps = append(steps, reachStep{kind: stepManifest, scope: scopeHistory, bucket: o.bucket, key: o.key, key2: o.entry.versionID, uuid: o.entry.manifestUUID, sha: o.entry.manifestSHA256})
	}
	histObjs = nil'''
new='''	gi := 0
	for _, o := range histObjs {
		if grouped && o.entry == nil {
			for _, entry := range groups[gi] {
				steps = append(steps, reachStep{kind: stepManifest, scope: scopeHistory, bucket: o.bucket, key: o.key, key2: entry.versionID, uuid: entry.manifestUUID, sha: entry.manifestSHA256})
			}
			gi++
		} else {
			steps = append(steps, reachStep{kind: stepManifest, scope: scopeHistory, bucket: o.bucket, key: o.key, key2: o.entry.versionID, uuid: o.entry.manifestUUID, sha: o.entry.manifestSHA256})
		}
	}
	histObjs,groups = nil,nil'''
assert m.count(old)==1
s=s[:i]+m.replace(old,new)+s[j:]
s+="""

var compactReachHistoryMA4918 atomic.Bool

// Single-version rows keep the same entry representation; a nil marker for
// a multi-version row consumes the next group, in identical namespace order.
// Appenders write after the captured slice's length and prune replaces lists.
func (s *Store) captureReachHistoryMA4918() ([]historyNamespaceObject,[][]*historyVersionEntry,int,error) {
    s.mu.Lock()
    v,release,err:=s.nsHistoryView("")
    s.mu.Unlock()
    if err!=nil{return nil,nil,0,err}
    defer release()
    var rows []historyNamespaceObject
    var groups [][]*historyVersionEntry
    n:=0
    for v.next(){
        list,err:=v.value()
        if err!=nil{return nil,nil,0,s.nsFailed(err)}
        if len(list)==0 {continue}
        b,k,_:=strings.Cut(string(v.key),"\x00")
        e:=list[0]
        if len(list)>1{
            groups=append(groups,list)
            e=nil
        }
        rows=append(rows,historyNamespaceObject{bucket:b,key:k,entry:e})
        n+=len(list)
    }
    return rows,groups,n,s.nsFailed(v.err)
}
"""
q.write_text(s.replace(chr(0),"\\x00"))
