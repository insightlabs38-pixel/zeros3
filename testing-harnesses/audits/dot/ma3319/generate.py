from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q="type syncDiscoveryResponse struct {"
assert s.count(q)==1
s=s.replace(q,q+'\n    AuthorityClassification bool `json:"native_authority_classification,omitempty"`')
q="type nativeBatchObject struct {"
assert s.count(q)==1
s=s.replace(q,q+'\n    Classification bool `json:"authority_classification,omitempty"`')
q='query := url.Values{"bucket": {item.Bucket}, "key": {item.Key}, "retained-version": {item.RetainedVersion}}'
assert s.count(q)==1
s=s.replace(q,q+'''
            if ma3319Projection.Load()&&item.Classification&&item.RetainedVersion==""{
                query.Set("native-authority-classification","1")
            }''')
q='d.CommitSnapshotWitness = true'
assert s.count(q)==1
s=s.replace(q,q+"\n    d.AuthorityClassification=ma3319Projection.Load()")
i=s.index("func (srv *Server) handleSyncDescribeObject(")
j=s.index("// rootRef",i)
t=s[i:j]
q="chunks := make([]syncChunkDescriptor, len(man.Chunks))"
assert t.count(q)==1
t=t.replace(q,'''if ma3319Projection.Load()&&version==""&&r.URL.Query().Get("native-authority-classification")=="1"{
        authoritative:=false
        if srv.store.authMay(){
            if id,e:=decodeHexSHA256(man.ObjectSHA256);e==nil{
                rec,e:=srv.store.authLoad(id)
                authoritative=e==nil&&rec!=nil&&rec.Size==man.TotalLength
            }
        }
        writeSyncJSON(w,http.StatusOK,ma3319Class{
            Projection:"authority-v1",Protocol:zeros3SyncProtocolVersion,CDC:zeros3SyncCDCFormat,Hash:zeros3SyncHashAlgorithm,
            Bucket:bucket,Key:key,Authoritative:&authoritative,
        })
        return
    }
    '''+q)
s=s[:i]+t+s[j:]
i=s.index("func partitionAuthoritySources(")
j=s.index("// authReplLookahead",i)
t=s[i:j]
q="items, err := nativeBatchItems(cfg.Source, nativeBatchDescribe, request)"
assert t.count(q)==1
t=t.replace(q,'''projected:=ma3319Projection.Load()&&src.AuthorityClassification
        var facts []bool
        var items []nativeBatchItem
        var err error
        if projected{
            for i:=range request{request[i].Classification=true}
            items,err=nativeBatchItems(cfg.Source,nativeBatchDescribe,request)
            if err==nil{
                facts,projected=ma3319ReadClass(items,request)
            } else if !errors.Is(err,errNativeBatchSize){
                projected=false
            }
        }
        if !projected{
            for i:=range request{request[i].Classification=false}
            items,err=nativeBatchItems(cfg.Source,nativeBatchDescribe,request)
        }''')
q='''if desc, derr := nativeObjectDescription(items[i], request[i]); derr == nil && !desc.Authoritative {
\t\t\t\t\tplain = append(plain, obj)
\t\t\t\t\tcontinue
\t\t\t\t}'''
assert t.count(q)==1
t=t.replace(q,'''plainObject:=false
                if projected{
                    plainObject=items[i].Status==http.StatusOK&&!facts[i]
                }else{
                    desc,e:=nativeObjectDescription(items[i],request[i])
                    plainObject=e==nil&&!desc.Authoritative
                }
                if plainObject{plain=append(plain,obj);continue}''')
s=s[:i]+t+s[j:]
s+='''
var ma3319Projection atomic.Bool
type ma3319Class struct{
    Projection string `json:"projection"`
    Protocol int `json:"protocol"`
    CDC string `json:"cdc"`
    Hash string `json:"hash"`
    Bucket string `json:"bucket"`
    Key string `json:"key"`
    Authoritative *bool `json:"authoritative"`
}
func ma3319ReadClass(items []nativeBatchItem, req []nativeBatchObject)([]bool,bool){
    if len(items)!=len(req){return nil,false}
    out:=make([]bool,len(items))
    for i,it:=range items {
        if it.Status!=http.StatusOK{continue}
        var d ma3319Class
        if json.Unmarshal(it.Body,&d)!=nil || d.Projection!="authority-v1" ||
            d.Bucket!=req[i].Bucket || d.Key!=req[i].Key || req[i].RetainedVersion!="" ||
            validateSyncProtocolFields(d.Protocol,d.CDC,d.Hash)!=nil || d.Authoritative==nil{
            return nil,false
        }
        out[i]=*d.Authoritative
    }
    return out,true
}
'''
b.write_text(s)
