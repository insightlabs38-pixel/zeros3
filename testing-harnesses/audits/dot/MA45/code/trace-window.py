from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text()
anchor="func (b *authWinBody) cached(k authProgKey, keep bool, fn func() (authWinProg, error)) (authWinProg, error) {"
old=anchor+"\n\tif pr, ok := b.progs[k]; ok {"
new="var ma45ObserveProgramCache func(k authProgKey, order []authProgKey, hit bool)\n\n"+anchor+"""
	pr0, hit := b.progs[k]
	if ma45ObserveProgramCache != nil {
		ma45ObserveProgramCache(k, b.porder, hit)
	}
	if pr, ok := pr0, hit; ok {"""
assert p.count(old)==1
Path(sys.argv[2]).write_text(p.replace(old,new))
