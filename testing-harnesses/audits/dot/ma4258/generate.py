from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("if ma4176FooterWidth.Load() == -80")
j=s.index("if mode := ma4176FooterWidth.Load();",i)
p=s[i:j]
p=p.replace("if ma4176FooterWidth.Load() == -80 &&","if mode:=ma4176FooterWidth.Load(); (mode==-80 || mode==-96) &&",1)
p=p.replace("prefix := body - tail",'''lead:=int64(0)
    if mode==-96 {lead=(64<<10)-8-tail}
    prefix := body - tail - lead''',1)
p=p.replace("if err := add(off, tail);",'''if lead>0 {
          if err:=add(off,lead);err!=nil{return err}
          off+=lead
        }
        if err := add(off, tail);''',1)
b.write_text(s[:i]+p+s[j:])
