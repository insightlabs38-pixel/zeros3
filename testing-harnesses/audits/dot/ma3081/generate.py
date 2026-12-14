from pathlib import Path
import hashlib,sys
b=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=b.decode()
def once(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
once("func (s *Store) submitRootCommits(reqs []*rootCommitReq) {","var ma3081Arm atomic.Uint32 // test only\n\nfunc (s *Store) submitRootCommits(reqs []*rootCommitReq) {")
once('''r := reqs[0]
	for _, req := range reqs {
		req.done = make(chan struct{})
	}''','''r := reqs[0]
    compact:=ma3081Arm.Load()&1!=0
    if compact {
        r.done=make(chan struct{})
    } else {
        for _,req:=range reqs{req.done=make(chan struct{})}
    }''')
once('''for _, req := range batch {
			close(req.done)
		}''','''for _, req := range batch {
            if !compact || req.done!=nil {close(req.done)}
        }''')
start=s.index("func (srv *Server) handleDeleteObjects(")
end=s.index("\n// parseListObjectsV2Query",start)
head,part,tail=s[:start],s[start:end],s[end:]
a='''for _, o := range req.Objects {
		if o.Key == nil || *o.Key == "" {
			writeS3Error(w, "MalformedXML", "every Object in the Delete request needs a Key", res)
			return
		}
	}'''
b='''packed:=ma3081Arm.Load()&2!=0
    eligible:=0
    for _, o := range req.Objects {
        if o.Key == nil || *o.Key == "" {
            writeS3Error(w, "MalformedXML", "every Object in the Delete request needs a Key", res)
            return
        }
        if packed && (o.VersionID=="" || o.VersionID=="null"){eligible++}
    }'''
assert part.count(a)==1;part=part.replace(a,b)
a='''mutations := make([]*rootCommitReq, 0, len(req.Objects))
	for _, o := range req.Objects {
		if o.VersionID == "" || o.VersionID == "null" {
			mutations = append(mutations, &rootCommitReq{bucket: bucket, key: *o.Key, deleteRoot: true})
		}
	}'''
b='''capRows:=len(req.Objects)
    var rows []rootCommitReq
    if packed{rows=make([]rootCommitReq,eligible);capRows=eligible}
    mutations := make([]*rootCommitReq, 0, capRows)
    for _,o:=range req.Objects{
        if o.VersionID!=""&&o.VersionID!="null"{continue}
        if packed {
            p:=&rows[len(mutations)]
            *p=rootCommitReq{bucket:bucket,key:*o.Key,deleteRoot:true}
            mutations=append(mutations,p)
        } else {
            mutations=append(mutations,&rootCommitReq{bucket:bucket,key:*o.Key,deleteRoot:true})
        }
    }'''
assert part.count(a)==1;part=part.replace(a,b)
Path(sys.argv[2]).write_text(head+part+tail)
