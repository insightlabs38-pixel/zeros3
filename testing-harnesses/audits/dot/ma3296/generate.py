from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
old='''subject := fmt.Sprintf("multipart:%s/part%d", up.uploadID, p.partNumber)
                    valid := p.chunks[:0:0]
                    for i, c := range p.chunks {
                        if _, herr := decodeHexSHA256(c.SHA256); herr != nil {
                            res.addIssue("invalid", subject, fmt.Sprintf("part chunk %d has a malformed sha256: %s", i, c.SHA256))
                            continue
                        }
                        valid = append(valid, c)
                    }
                    want(scopeMultipart, up.bucket, up.key, nil, valid, true)'''
old='\n'.join('\t'*((len(v)-len(v.lstrip()))//4)+v.lstrip() for v in old.splitlines())
new='''var subject string
                    if !ma3296Lazy.Load(){subject=fmt.Sprintf("multipart:%s/part%d", up.uploadID, p.partNumber)}
                    inline:=obs==nil && ma3296OnePass.Load()
                    valid := p.chunks[:0:0]
                    for i,c:=range p.chunks{
                        d,herr:=decodeHexSHA256(c.SHA256)
                        if herr!=nil {
                            if subject==""{subject=fmt.Sprintf("multipart:%s/part%d",up.uploadID,p.partNumber)}
                            res.addIssue("invalid",subject,fmt.Sprintf("part chunk %d has a malformed sha256: %s",i,c.SHA256))
                            continue
                        }
                        if inline {
                            tbl.put(d,c.Length)
                            if res.directChunks!=nil{res.directChunks.put(d,c.Length)}
                        }else{
                            valid=append(valid,c)
                        }
                    }
                    if !inline{want(scopeMultipart,up.bucket,up.key,nil,valid,true)}'''
assert s.count(old)==1
b.write_text(s.replace(old,new)+"\nvar ma3296Lazy, ma3296OnePass atomic.Bool\n")
