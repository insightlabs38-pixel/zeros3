from pathlib import Path
import subprocess,sys
source,target=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(root/"ma3221/generate.py"),str(source),str(target)],check=True)
s=target.read_text()
a=s.index("func (s *Store) expireMultipart(")
b=s.index("func (o MaintOptions) encoding()",a)
section=s[a:b]
i=section.index("    if ma3221Group.Load()")
j=section.index("\n\texpired := 0",i)
section=section[:i]+'''    candidates:=s.eligibleMultipartExpiry(rule,now,maxMultipartExpiryPerPass)
    // J2 has an existing sealed physical group envelope. Leave J1
    // recovery semantics and very small bursts on their serial path.
    if s.journal.group!=nil && len(candidates)>=8 {
        return s.expireMultipartGrouped(ctx,candidates)
    }
'''+section[j:]
old="\tfor _, up := range s.eligibleMultipartExpiry(rule, now, maxMultipartExpiryPerPass) {"
assert section.count(old)==1
section=section.replace(old,"\tfor _, up := range candidates {")
section=section.replace("var ma3221Group atomic.Bool\n\n","").replace("ma3221ExpireCandidates(","expireMultipartGrouped(")
old='''            if n==0{return nil}
            _,err:=func()(uint64,error){'''
assert section.count(old)==1
section=section.replace(old,'''            if n==0{return nil}
            // Honor cancellation up to the durability boundary. An
            // append already in flight must finish with its old guarantees.
            if err:=ctx.Err();err!=nil{return err}
            _,err:=func()(uint64,error){''')
assert "ma3221" not in section
target.write_text(s[:a]+section+s[b:])
