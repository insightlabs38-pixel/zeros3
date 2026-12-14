from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("type reachOpts struct {")
s=s[:i]+s[i:].replace("type reachOpts struct {","""type reachOpts struct {
    statsHistory func(bucket,key string,size int64)
    statsUpload func(bucket,key string,size int64)
""",1)
i=s.index("func (s *Store) reachabilityScanOpts(");j=s.index("type digestTable struct",i)
r=s[i:j]
needle='''for _, o := range histObjs {
		steps = append(steps, reachStep{kind: stepManifest, scope: scopeHistory, bucket: o.bucket, key: o.key, key2: o.entry.versionID, uuid: o.entry.manifestUUID, sha: o.entry.manifestSHA256})
	}'''
assert r.count(needle)==1
r=r.replace(needle,'''for _, item := range histObjs {
        if o.statsHistory!=nil{o.statsHistory(item.bucket,item.key,item.entry.size)}
		steps = append(steps, reachStep{kind: stepManifest, scope: scopeHistory, bucket: item.bucket, key: item.key, key2: item.entry.versionID, uuid: item.entry.manifestUUID, sha: item.entry.manifestSHA256})
	}''')
i0=r.index("case stepMultipart:")
i1=r.index("case stepManifest:",i0)
sub=r[i0:i1]
sub=sub.replace("up := ups[st.aux]","up := ups[st.aux]\n                var statsBytes int64")
sub=sub.replace("p := up.parts[pn]","p := up.parts[pn]\n                    if o.statsUpload!=nil{statsBytes+=p.size}")
assert sub.endswith("\t\t\t")
sub=sub[:-3]+"                if o.statsUpload!=nil{o.statsUpload(up.bucket,up.key,statsBytes)}\n\t\t\t"
r=r[:i0]+sub+r[i1:]
s=s[:i]+r+s[j:]
i=s.index("func (s *Store) computeStats(");j=s.index("\nfunc ",i+10)
r=s[i:j]
r=r.replace("rr, err := s.reachabilityScanOpts(reachOpts{","opts:=reachOpts{",1)
needle="\n\t}})\n\tif err != nil {"
assert r.count(needle)==1
r=r.replace(needle,'''
    }}
    fused:=ma3243Fast.Load()&&s.writerLock==nil
    if fused{
        opts.statsHistory=func(bucket,key string,size int64){
            if sel.matches(bucket,key){res.HistoricalVersionCount++;res.HistoricalVersionLogicalBytes+=size}
        }
        opts.statsUpload=func(bucket,key string,size int64){
            if sel.matches(bucket,key){res.ActiveMultipartUploadCount++;res.ActiveMultipartLogicalBytes+=size}
        }
    }
    rr,err:=s.reachabilityScanOpts(opts)
    if err!=nil{
''')
a0=r.index("\n\thist, err := s.snapshotHistory()")
b0=r.index("\n\tres.VersionCount",a0)
r=r[:a0]+"\n    if !fused{"+r[a0:b0]+"\n    }"+r[b0:]
s=s[:i]+"var ma3243Fast atomic.Bool\n\n"+r+s[j:]
b.write_text(s)
