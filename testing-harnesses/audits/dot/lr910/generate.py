from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3344/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
q="lazy:=ma3344Mode.Load()==2"
assert s.count(q)==1
s=s.replace(q,"lazy:=ma3344Mode.Load()>=2")
q="""    if lazy{
        for i:=range jobs{if !read(&jobs[i]){return}}
    }"""
assert s.count(q)==1
s=s.replace(q,"""    if ma3344Mode.Load()==3{
        for i:=0;i<len(jobs);{
            f:=d.hdr.frames[jobs[i].i]
            end:=f.poff+f.plen
            j:=i+1
            for j<len(jobs){
                g:=d.hdr.frames[jobs[j].i]
                if g.poff!=end||g.plen>lr910MaxGroup-(end-f.poff){break}
                end+=g.plen
                j++
            }
            if j==i+1{
                if !read(&jobs[i]){return}
            } else {
                if lr910FailGroup.Load(){lr910Declined.Add(1);return}
                raw:=make([]byte,end-f.poff)
                ma3344Reads.Add(1)
                n,err:=d.blob.ReadAt(raw,f.poff)
                if n!=len(raw)||(err!=nil&&err!=io.EOF){return}
                for k:=i;k<j;k++{
                    g:=d.hdr.frames[jobs[k].i]
                    a,b:=g.poff-f.poff,g.poff-f.poff+g.plen
                    jobs[k].buf=raw[a:b:b]
                }
            }
            i=j
        }
    } else if lazy {
        for i:=range jobs{if !read(&jobs[i]){return}}
    }""")
s+="\nconst lr910MaxGroup int64=64<<10\nvar lr910FailGroup atomic.Bool\nvar lr910Declined atomic.Int64\n"
b.write_text(s)
