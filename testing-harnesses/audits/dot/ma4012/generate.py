from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func repMCstreamTable(")
j=s.index("// repIsCLRImage",i)
p=s[i:j]
def only(a,b):
    global p
    assert p.count(a)==1,a
    p=p.replace(a,b)
only("tb, lens[i], total = tb[k:], int64(v), total+int64(v)","""tb, lens[i], total = tb[k:], int64(v), total+int64(v)
        if ma4012Cumulative { lens[i]=total }""")
only("""	offs := make([]int64, len(lens)+1)
	for i, n := range lens {
		offs[i+1] = offs[i] + n
	}
	get := func(i int) ([]byte, error) { return data[offs[i]:offs[i+1]:offs[i+1]], nil }""","""	var get func(int)([]byte,error)
    if ma4012Cumulative {
       get=func(i int)([]byte,error){
         lo:=int64(0)
         if i>0{lo=lens[i-1]}
         hi:=lens[i]
         return data[lo:hi:hi],nil
       }
    }else{
       offs := make([]int64, len(lens)+1)
       for i, n := range lens {
         offs[i+1] = offs[i] + n
       }
       get = func(i int) ([]byte, error) { return data[offs[i]:offs[i+1]:offs[i+1]], nil }
    }""")
b.write_text(s[:i]+p+s[j:])
