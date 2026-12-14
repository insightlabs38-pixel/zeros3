from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start=s.index("func (s *Store) reachabilityScanOpts(")
end=s.index("func (r *reachabilityResult) materializeChunkMaps",start)
head,body,tail=s[:start],s[start:end],s[end:]
old='''	for _, up := range uploads {
		ups = append(ups, up)
		steps = append(steps, reachStep{kind: stepMultipart, scope: scopeMultipart, aux: int32(len(ups) - 1)})
	}'''
assert body.count(old)==1
body=body.replace(old,'''    if ma3248Run.Load() && len(uploads)>1 {
        ups=uploads
        // In enumeration order, multipart is one consecutive run.
        steps=append(steps,reachStep{kind:stepMultipart,scope:scopeMultipart,aux:-1})
    } else {
'''+old+'\n    }')
i=body.index("\t\t\tcase stepMultipart:")
j=body.index("\t\t\tcase stepManifest:",i)
old=body[i:j]
assert old.count("up := ups[st.aux]")==1
body=body[:i]+old.replace("up := ups[st.aux]",'''var batch []*multipartUpload
                if st.aux<0{batch=ups}else{batch=ups[st.aux:st.aux+1]}
                for _,up:=range batch {''')+"            }\n"+body[j:]
b.write_text(head+"var ma3248Run atomic.Bool\n\n"+body+tail)
