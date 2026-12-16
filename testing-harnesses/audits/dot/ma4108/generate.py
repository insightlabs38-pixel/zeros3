from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func repCLDecodeFrom(")
j=s.index("ls = append(ls, repCLlent{f.Str.Off",i)
p=s[i:j]
old="var ls []repCLlent"
assert p.count(old)==1
p=p.replace(old,'''// All blob entries and the string-position marker are known;
    // keep precisely the table slots that feed the layout stream.
    layoutCount:=len(c.Blobs)+1
    for _,slot:=range slots{
        if slot.Sp==repCLSpLayout||slot.Self>=0&&slot.Sp==repCLSpRow{
            layoutCount++
        }
    }
    ls:=make([]repCLlent,0,layoutCount)''')
b.write_text(s[:i]+p+s[j:])
