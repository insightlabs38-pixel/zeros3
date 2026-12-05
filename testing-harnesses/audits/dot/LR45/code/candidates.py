from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mods=set(sys.argv[3].split(','))
a=s.index('func (x *dwDcoreWIndex) bestNear')
b=s.index('// WStats reports',a)
f=s[a:b]
old='''			f := v.forward(o, t[i:])
			if f >= x.p.Window {
				bk := min(int64(i-lo), o)
				b := v.backward(o, t[i-int(bk):i])
				sc := f + b
				if loc > 0 && (hint < 0 || o-hint > dwDcoreNearRadius || hint-o > dwDcoreNearRadius) {
					sc -= loc
				}'''
new='''			penalty := 0
			if loc > 0 && (hint < 0 || o-hint > dwDcoreNearRadius || hint-o > dwDcoreNearRadius) {
				penalty = loc
			}
			bk := min(int64(i-lo), o)
			// A later equal score loses by the original first-wins rule.
			// Bound the most that either side can match before faulting a page.
			maxForward := min(int64(len(t)-i), x.size-o)
			if maxForward < int64(x.p.Window) || maxForward+bk-int64(penalty) <= int64(score) {
				slot = (slot + 1) & x.tmask
				continue
			}
			f := v.forward(o, t[i:])
			if f >= x.p.Window {
				b := v.backward(o, t[i-int(bk):i])
				sc := f + b - penalty'''
if 'left' in mods:
 new=new.replace('if f >= x.p.Window {','if f >= x.p.Window && int64(f)+bk-int64(penalty) > int64(score) {')
if 'bound' in mods or 'left' in mods:
 assert f.count(old)==1
 f=f.replace(old,new)
s=s[:a]+f+s[b:]
if 'neartie' in mods:
 a=s.index('func (x *dwDcoreWIndex) near')
 b=s.index('func (x *dwDcoreWIndex) bestNear',a)
 f=s[a:b]
 old='''	for _, o := range [2]int64{a, r} {
		if o < 0 || o >= x.size || o == off && n > 0 {'''
 new='''	for k, o := range [2]int64{a, r} {
		if o < 0 || o >= x.size || (k != 0 && o == a) || (o == off && n > 0) {'''
 assert f.count(old)==1
 s=s[:a]+f.replace(old,new)+s[b:]
if 'lru' in mods:
 # Deliberately isolated replacement-policy ablation. Unlike the selected
 # exact score variant it changes page reuse but may not change matches.
 a=s.index('func (v *dwDcore_pageView) page')
 b=s.index('// forward returns',a)
 f=s[a:b]
 old='''	if p, ok := v.pages[n]; ok {
		return p
	}'''
 new='''	if p, ok := v.pages[n]; ok {
		for i,o:=range v.order {
			if o==n {copy(v.order[i:],v.order[i+1:]);v.order[len(v.order)-1]=n;break}
		}
		return p
	}'''
 assert f.count(old)==1
 s=s[:a]+f.replace(old,new)+s[b:]
if 'alias' in mods:
 a=s.index('type dwDcore_pageView struct')
 b=s.index('// forward returns',a)
 f=s[a:b]
 old="""	Reads int64 // bytes read from the base
	err   error
}"""
 new="""	Reads int64 // bytes read from the base
	err   error
	aliases []dwDcoreWAlias
}

// dwDcoreWAlias aliases whole equal-size pages in a verified immutable base.
// The optional lab provider must certify equality of complete source pages.
type dwDcoreWAlias struct{ start,end,canonical int64 }
type dwDcoreWAliasProvider interface{
	windowPageAliases(pageSize int64) []dwDcoreWAlias
}"""
 assert f.count(old)==1
 f=f.replace(old,new)
 old='func (v *dwDcore_pageView) page(n int64) []byte {'
 new="""func (v *dwDcore_pageView) page(n int64) []byte {
	if len(v.aliases)!=0 {
		i:=sort.Search(len(v.aliases),func(i int)bool{return v.aliases[i].end>n})
		if i<len(v.aliases) && n>=v.aliases[i].start {
			n=v.aliases[i].canonical + n-v.aliases[i].start
		}
	}"""
 assert f.count(old)==1
 s=s[:a]+f.replace(old,new)+s[b:]
 a=s.index('func dwDcoreWEncode(')
 b=s.index('func dwDcore_writeTable(',a)
 f=s[a:b]
 old='	var wg sync.WaitGroup'
 new="""	var aliases []dwDcoreWAlias
	if certified,ok:=base.(dwDcoreWAliasProvider);ok {
		aliases=certified.windowPageAliases(int64(wp.PageSize))
	}
	var wg sync.WaitGroup"""
 assert f.count(old)==1
 f=f.replace(old,new)
 old='			v := dwDcore_newPageView(base, bsize, wp.PageSize, wp.CachePages)'
 assert f.count(old)==1
 s=s[:a]+f.replace(old,old+'\n\t\t\tv.aliases=aliases')+s[b:]
Path(sys.argv[2]).write_text(s)
