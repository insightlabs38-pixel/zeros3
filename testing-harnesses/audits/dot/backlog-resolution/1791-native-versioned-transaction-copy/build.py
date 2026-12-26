from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 if s.count(a)!=1: raise ValueError((a[:100],s.count(a)))
 s=s.replace(a,b)
one('''type transactionPut struct {
	e    *objectEntry
	man  manifestV1
	recs []segRecord
}''','''type transactionPut struct {
	e    *objectEntry
	man  manifestV1
	recs []segRecord
	source *objectEntry // exact captured source of a versioned COPY
}
const hookTransactionCopyStaged = "transaction-copy-staged"
// stageVersionCopy prepares a new immutable manifest without reingesting its
// payload. It checks the same native availability as CopyObject. The source
// identity is still checked when the transaction plan is resolved.
func (s *Store) stageVersionCopy(c *TransactionChange,dry bool)(*transactionPut,error){
	b,k,e:=transactionName(c.Copy,false);if e!=nil{return nil,e}
	src,e:=s.lookupSource(b,k,"");if e!=nil{return nil,e}
	if c.IfMatch!=""&&!strings.EqualFold(strings.Trim(c.IfMatch,`"`),src.etag){return nil,fmt.Errorf("%w: copy source changed",errTransactionCond)}
	m,e:=s.readVerifiedManifest(src.manifestUUID,src.manifestSHA256);if e!=nil{return nil,e}
	if handled,e:=s.authAvailable(m);e!=nil{return nil,e}else if !handled{
		for _,r:=range m.Chunks{sum,e:=decodeHexSHA256(r.SHA256);if e!=nil{return nil,e};n,e:=s.casStat(sum);if e!=nil{return nil,e};if n!=r.Length{return nil,fmt.Errorf("transaction: copy source chunk length changed")}}
	}
	m.ManifestUUID=newUUIDv7();m.VersionID=m.ManifestUUID;m.CreatedAt=time.Now().UTC()
	p:=&transactionPut{man:m,source:src}
	id,sum:=m.ManifestUUID,src.manifestSHA256
	if !dry{id,sum,e=s.publishManifest(m);if e!=nil{return nil,e}}
	p.e=&objectEntry{manifestUUID:id,manifestSHA256:sum,size:m.TotalLength,etag:m.ETag,contentType:m.ContentType}
	return p,nil
}''')
# Source check after resolving exact source in transaction planning.
one('''		if c.Move != "" {
			from = k
			p.remove(k)
		}
		return p.write(bucket, key, k.cur, from)''','''		if c.Move != "" {
			from = k
			p.remove(k)
		}
		if c.Copy!="" && put!=nil && put.source!=nil {
			if !p.s.keepsVersions(bucket){return txnErr("copy target versioning changed while staged; retry")}
			if put.source.manifestUUID!=k.cur.manifestUUID||put.source.manifestSHA256!=k.cur.manifestSHA256{return fmt.Errorf("%w: prepared copy source changed",errTransactionCond)}
			if err:=p.write(bucket,key,put.e,nil);err!=nil{return err}
			p.keys[nsKey(bucket,key)].directPut=true // fresh explicit manifest, not an alias
			return nil
		}
		return p.write(bucket, key, k.cur, from)''')
one('''		if c.Put == "" {
			continue
		}
		if req.DryRun {''','''		if c.Copy!="" {
			b,_,_:=transactionName(c.To,false)
			if s.keepsVersions(b) {
				puts[i],err=s.stageVersionCopy(c,req.DryRun)
				if err!=nil{return res,err}
				if !req.DryRun {res.Objects=append(res.Objects,TransactionObject{Object:c.To,ETag:puts[i].e.etag,VersionID:puts[i].e.manifestUUID,Size:puts[i].e.size})}
				fireTestHook(hookTransactionCopyStaged)
			}
		}
		if c.Put == "" {
			continue
		}
		if req.DryRun {''')
one('''			b, k, _ := transactionName(req.Do[i].Put, false)
			s.maybeBuildRep(p.man)
			s.repAfterCommit(b, k, p.man)''','''			if p.source!=nil {
				b,k,_:=transactionName(req.Do[i].To,false)
				if s.repMode()!=repModeOff&&!s.repCloneRoot(p.source.manifestUUID,p.man){s.maybeBuildRep(p.man)}
				if !repHasRootFile(s,p.man.ManifestUUID){s.repAfterCommit(b,k,p.man)}
			} else {
				b, k, _ := transactionName(req.Do[i].Put, false)
				s.maybeBuildRep(p.man)
				s.repAfterCommit(b, k, p.man)
			}''')
Path(sys.argv[2]).write_text(s)
