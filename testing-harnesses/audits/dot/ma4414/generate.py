from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) placeClasses(');j=s.index('\n}',i)+3
f=s[i:j]
stock=f.replace('placeClasses(', 'ma4414PlaceClassesStock(')
cold=f.replace('out := make(map[int32]packClass, len(order))','''// The classifier's sole caller uses a stable unique selection roster.
	if c,g:=s.place,tg.g; !placeClassVerify && c!=nil && g!=nil &&
		g==c.g && g==s.graph && c.st==st && g.flipP!=nil && len(g.flipP)==0 &&
		len(c.tr)==0 && len(tg.tr)==0 && len(c.cls)==len(order) && slices.Equal(c.roster,order) {
		placeClassDeltas.Add(1)
		return c.cls
	}
	out := make(map[int32]packClass, len(order))''').replace('cls: out}', 'cls: out, roster: order}')
s=s[:i]+cold+'\n\n'+stock+s[j:]
x='cls map[int32]packClass\n}'
assert s.count(x)==1
s=s.replace(x,'cls map[int32]packClass\n\troster []int32\n}')
b.write_text(s)
