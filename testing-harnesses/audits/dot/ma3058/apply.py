from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index("func xdEncodeFramed(");j=s.index("// xdRecode",i)
r=s[i:j]
def edit(x,y):
 global r
 assert r.count(x)==1,(x,r.count(x))
 r=r.replace(x,y)
edit("func xdEncodeFramed(", "var ma3058Reserve int\n\nfunc xdEncodeFramed(")
edit("\tver := byte(xdVersion)","\tver := byte(xdVersion)\n\tvar payloadBytes uint64\n\treserve:=ma3058Reserve!=0 && len(frames)>=4")
edit("\t\tfor _, op := range fops {","\t\tif reserve {payloadBytes+=uint64(len(payloads[i]))}\n\t\tfor _, op := range fops {")
edit("\tfor _, p := range payloads {","""	if reserve && payloadBytes<=uint64(int(^uint(0)>>1)-len(h)) {
		extra:=int(payloadBytes)
		if ma3058Reserve==1 {
			h=slices.Grow(h,extra)
		} else if cap(h)-len(h)<extra {
			next:=make([]byte,len(h),len(h)+extra)
			copy(next,h)
			h=next
		}
	}
	for _, p := range payloads {""")
b.write_text(s[:i]+r+s[j:])
