from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text()
start=s.index("func (s *Store) reachabilityScanOpts(")
end=s.index("func (r *reachabilityResult) materializeChunkMaps",start)
block=s[start:end]
def edit(old,new):
    global block
    assert block.count(old)==1,old
    block=block.replace(old,new)
edit("\tvar ups []*multipartUpload // multipart steps point here\n", """\tvar ups []*multipartUpload // multipart steps point here
\tvar arena []ma3278Root
\tvar arenaParts []ma3278Part
""")
edit("\t\tuploads = s.snapshotUploads()\n", """\t\tif ma3278Detach.Load(){
            arena,arenaParts=s.ma3278Capture()
        }else{
            uploads = s.snapshotUploads()
        }
""")
edit("\tif len(uploads) > 1 {\n", """\tif len(arena)>0{
        if obs!=nil{
            slices.SortFunc(arena,func(a,b ma3278Root)int{
                return cmp.Or(cmp.Compare(a.bucket,b.bucket),cmp.Compare(a.key,b.key),cmp.Compare(a.id,b.id))
            })
        }
        steps=append(steps,reachStep{kind:stepMultipart,scope:scopeMultipart,aux:-2})
    }
\tif len(uploads) > 1 {
""")
startbody=block.index("\t\t\t\t\t\tres.MultipartRootCount++",block.index("case stepMultipart:"))
endbody=block.index("\n\t\t\t\t\t}",startbody)
common=block[startbody:endbody].replace("up.uploadID","id").replace("up.bucket","bucket").replace("up.key","key")
block=block[:startbody]+"\t\t\t\t\t\tmarkPart(up.bucket,up.key,up.uploadID,p)"+block[endbody:]
merge=block.index("\t\t\tcase stepMultipart:")
# Put the shared validator beside the merge helper's existing closures.
assign="\t\t\t\tvar batch []*multipartUpload"
edit(assign,"""                if st.aux == -2 {
                    for _, u:=range arena{
                        rows:=arenaParts[u.first:u.end]
                        if len(rows)>1{
                            slices.SortFunc(rows,func(a,b ma3278Part)int{return cmp.Compare(a.number,b.number)})
                        }
                        for _,row:=range rows{markPart(u.bucket,u.key,u.id,row.part)}
                    }
                    break
                }
"""+assign)
# markPart is defined before the step loop (after want declaration).
want=block.index("\twant := func(")
depth=0
# Delimit want at its closing indentation, not the inner nested closures.
after=block.index("\n\t}\n",want)+len("\n\t}\n")
block=block[:after]+"\tmarkPart:=func(bucket,key,id string,p *multipartPart){\n"+common+"\n\t}\n"+block[after:]
helper='''
// ma3278Detach selects only the lab's standalone reachability view.
var ma3278Detach atomic.Bool
type ma3278Root struct { bucket,key,id string; first,end int }
type ma3278Part struct { number int; part *multipartPart }
func (s *Store) ma3278Capture() (roots []ma3278Root, parts []ma3278Part) {
    s.mu.Lock()
    defer s.mu.Unlock()
    for _, u:=range s.uploads{
        if len(u.parts)==0{continue}
        first:=len(parts)
        for n,p:=range u.parts{parts=append(parts,ma3278Part{n,p})}
        roots=append(roots,ma3278Root{u.bucket,u.key,u.uploadID,first,len(parts)})
    }
    return
}
'''
out=s[:start]+block+s[end:]
b.write_text(out+"\n"+helper)
