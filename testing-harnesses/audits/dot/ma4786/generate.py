from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(t,a,b):
 if t.count(a)!=1:raise ValueError(a)
 return t.replace(a,b,1)
a=s.index('func (s *Store) submitRootCommits(')
z=s.index('\n// txnGroupMaxBytes',a)
t=s[a:z]
t=one(t,'''for _, req := range reqs {
		req.done = make(chan struct{})
	}''','''// A submission is indivisible at rootGroupCut. Only its first
    // waiter consumes completion, after the leader fills all results.
    for _,req:=range reqs[1:] {req.done=nil}
    r.done=make(chan struct{})''')
t=one(t,'close(req.done)','if req.done!=nil{close(req.done)}')
s=s[:a]+t+s[z:]
a=s.index('func (srv *Server) handleDeleteObjects(')
z=s.index('\n// parseListObjectsV2Query',a)
t=s[a:z]
valid='''for _, o := range req.Objects {
		if o.Key == nil || *o.Key == "" {
			writeS3Error(w, "MalformedXML", "every Object in the Delete request needs a Key", res)
			return
		}
	}'''
t=one(t,valid,'''eligible := 0
    for _, o := range req.Objects {
        if o.Key == nil || *o.Key == "" {
            writeS3Error(w, "MalformedXML", "every Object in the Delete request needs a Key", res)
            return
        }
        if o.VersionID==""||o.VersionID=="null" {eligible++}
    }''')
old='''mutations := make([]*rootCommitReq, 0, len(req.Objects))
	for _, o := range req.Objects {
		if o.VersionID == "" || o.VersionID == "null" {
			mutations = append(mutations, &rootCommitReq{bucket: bucket, key: *o.Key, deleteRoot: true})
		}
	}'''
t=one(t,old,'''mutations := make([]*rootCommitReq, 0, eligible)
    var records []rootCommitReq
    if eligible>1{records=make([]rootCommitReq,eligible)}
	for _, o := range req.Objects {
		if o.VersionID == "" || o.VersionID == "null" {
          if records!=nil{
           r:=&records[len(mutations)]; r.bucket,r.key,r.deleteRoot=bucket,*o.Key,true
           mutations=append(mutations,r)
          }else{mutations=append(mutations,&rootCommitReq{bucket:bucket,key:*o.Key,deleteRoot:true})}
		}
	}''')
t=one(t,'writeXML(w, http.StatusOK, out)','''if len(out.Deleted)+len(out.Errors)>=16{
       size:=64
       for _,r:=range out.Deleted{size+=34+len(r.Key)}
       for _,r:=range out.Errors{size+=65+len(r.Key)+len(r.Code)+len(r.Message)}
       writeXMLBody(w,http.StatusOK,out.appendXML(make([]byte,0,size)))
    }else{
       writeXML(w,http.StatusOK,out)
    }''')
Path(sys.argv[2]).write_text(s[:a]+t+s[z:])
