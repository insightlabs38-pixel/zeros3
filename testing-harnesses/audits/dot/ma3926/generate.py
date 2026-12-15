from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (p *metadataPageRows) append(');j=s.index('func (p *metadataPageRows) encode(',i)
p=s[i:j]
x='''	shared := 0
	for shared < min(len(p.last), len(key)) && p.last[shared] == key[shared] {
		shared++
	}'''
assert p.count(x)==1
p=p.replace(x,'''    shared:=0
    switch ma3926Mode {
    case 1:
        shared=dwDcore_commonPrefix(p.last,key)
    case 2:
        n:=min(len(p.last),len(key))
        for shared<min(n,8)&&p.last[shared]==key[shared]{shared++}
        if shared==8 && n>=24 {shared+=dwDcore_commonPrefix(p.last[shared:],key[shared:])} else {
            for shared<n&&p.last[shared]==key[shared]{shared++}
        }
    default:
        for shared<min(len(p.last),len(key))&&p.last[shared]==key[shared]{shared++}
    }''')
b.write_text(s[:i]+p+s[j:])
