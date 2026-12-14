from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
begin=s.index("func (s *Store) reachabilityScanOpts(")
s=s[:begin]+"var ma3240Fast atomic.Bool\n\n"+s[begin:]
i=s.index("case stepMultipart:",begin)
j=s.index("\n\t\t\tcase stepManifest:",i)
part=s[i:j]
needle="\t\t\t\t\tres.MultipartRootCount++\n"
assert part.count(needle)==1
inject='''                    if ma3240Fast.Load()&&obs==nil{
                        var subject string
                        for i,c:=range p.chunks {
                            sum,herr:=decodeHexSHA256(c.SHA256)
                            if herr!=nil{
                                if subject==""{subject=fmt.Sprintf("multipart:%s/part%d",up.uploadID,p.partNumber)}
                                res.addIssue("invalid",subject,fmt.Sprintf("part chunk %d has a malformed sha256: %s",i,c.SHA256))
                                continue
                            }
                            tbl.put(sum,c.Length)
                            if res.directChunks!=nil{res.directChunks.put(sum,c.Length)}
                        }
                        continue
                    }
'''
b.write_text(s[:i]+part.replace(needle,needle+inject)+s[j:])
