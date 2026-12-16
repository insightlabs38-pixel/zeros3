from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) placeRedo(');j=s.index('\n}',i)+3
o=s[i:j]
stock=o.replace('placeRedo(', 'ma4432PlaceRedoStock(')
x=' || len(st.packs) < len(c.st.packs) || !slices.Equal(st.gone, c.st.gone)'
assert o.count(x)==1
f=o.replace(x,'')
p=f.index('\n\tfor i := range c.st.packs')
q=f.index('\n\told :=',p)
r=f.index('\n\tsums :=',q)
z=f.index('\n\tfor sum := range g.flipP',r)
f=f[:p]+'''
	sums := map[[32]byte]struct{}{}
	if st != c.st {
		if len(st.packs)<len(c.st.packs)||!slices.Equal(st.gone,c.st.gone){return nil,false}'''+f[p:r]+f[r:z].replace('\n\tsums := map[[32]byte]struct{}{}','')+'''
	}
'''.rstrip()+f[z:]
b.write_text(s[:i]+f+'\n\n'+stock+s[j:])
