from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func ma3014FusedBuild("); b=s.index("// stringMapsEqual reports",a)
q=s[a:b]
i=q.index('var off int64')
j=q.index('var uniqueA, uniqueB, shared int',i)
q=q[:i]+'''var off int64
	onlyOne:=false
	start:=0
	if ma3022SingleDigest.Load() && sameChunks && n>=128 {
		first:=a.Chunks[0].SHA256
		if a.Chunks[n/2].SHA256==first && a.Chunks[n-1].SHA256==first {
			for start<n {
				x,y:=a.Chunks[start],b.Chunks[start]
				if x.SHA256!=first || x!=y {break}
				off+=x.Length
				start++
			}
			onlyOne=start==n
		}
	}
	for i:=start;i<n;i++ {
		x,y:=a.Chunks[i],b.Chunks[i]
		if x.SHA256!=y.SHA256 {diverged=true;sameChunks=false;break}
		if x!=y {sameChunks=false}
		off+=x.Length
	}
	'''+q[j:]
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])
