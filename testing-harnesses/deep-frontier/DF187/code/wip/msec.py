# msec.py OURS BASE THEIRS SEC NEWSEC OUT: merges theirs into ours with its new section SEC moved as NEWSEC before section 17
import sys,subprocess,re
o,b,th,sec,new,out=sys.argv[1:]
L="// "+"="*77+"\n"
t=open(th).read()
i=t.index(L+"// %s. "%sec); j=t.index(L+"// 17. Lifecycle")
body=t[i:j].replace("// %s. "%sec,"// %s. "%new,1)
body=re.sub(r"\bsection %s\b"%sec,"section "+new,body)
rest=t[:i]+t[j:]
rest=re.sub(r"\bsection %s\b"%sec,"section "+new,rest)
open(out+".th","w").write(rest)
r=subprocess.run(["git","merge-file","-p","-L","ours","-L","base","-L","theirs",o,b,out+".th"],capture_output=True,text=True)
m=r.stdout
print("conflicts",r.returncode, "section lines",body.count("\n"))
k=m.index(L+"// 17. Lifecycle")
m=m[:k]+body+m[k:]
open(out,"w").write(m)
