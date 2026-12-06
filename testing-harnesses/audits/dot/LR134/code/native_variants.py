from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) newPlanCache(');b=s.index('// key binds',a)
f=s[a:b].replace('''	exeIdent := os.Getenv''','''	if n,e:=strconv.ParseInt(os.Getenv("LR134_BUDGET"),10,64);e==nil&&n>0{c.budget=n}
	exeIdent := os.Getenv''',1);s=s[:a]+f+s[b:]
a=s.index('func (c *rgPlanCache) get(');b=s.index('// rgPlanCacheOpen',a)
f=s[a:b].replace('''	now := time.Now()
	_ = os.Chtimes(p, now, now) // recency for eviction
	c.use(p)''','''	first:=c.use(p)
	if lr134Mode!="first"||first {
		now:=time.Now()
		_ = os.Chtimes(p,now,now)
		lr134Times.Add(1)
	}''',1)
s=s[:a]+f+s[b:]
a=s.index('func (c *rgPlanCache) touch(');b=s.index('type rgPlanEnt',a)
f=s[a:b].replace('''	p, now := c.path(kind, k), time.Now()
	if os.Chtimes(p, now, now) == nil {
		c.use(p)
	}''','''	p:=c.path(kind,k)
	if lr134Mode=="first"{
		c.mu.Lock();was:=c.used[filepath.Base(p)];c.mu.Unlock()
		if was{return}
	}
	now:=time.Now()
	lr134Times.Add(1)
	if os.Chtimes(p,now,now)==nil {c.use(p)}''',1)
f=f.replace('func (c *rgPlanCache) use(path string) {','''var lr134Mode string
var lr134Times atomic.Int64

func (c *rgPlanCache) use(path string) bool {''',1)
f=f.replace('''	c.used[filepath.Base(path)] = true
	c.mu.Unlock()''','''	name:=filepath.Base(path); first:=!c.used[name]
	c.used[name]=true
	c.mu.Unlock()
	return first''',1)
s=s[:a]+f+s[b:]
a=s.index('func (c *rgPlanCache) room(');b=s.index('// rgPlanCacheRefuse',a);f=s[a:b]
old='''		for i, e := range c.old {'''
new='''		eligible:=func(e rgPlanEnt) bool{
			ek:=byte(0)
			if len(e.name)==65{ek=e.name[0]}
			return !e.gone&&!c.used[e.name]&&e.t.Before(c.start)&&rgPlanCacheRank(ek)<rgPlanCacheRank(kind)
		}
		var order []int
		if lr134Mode=="value" {
			for i,e:=range c.old { if eligible(e){order=append(order,i)} }
			weight:=func(name string) float64{
				if len(name)!=65{return 1}
				switch name[0] {case 'P':return 50;case 'S':return 16;case 'D':return 4;case 'E':return 3;case 'R':return 7}
				return 2
			}
			slices.SortFunc(order,func(i,j int)int{
				a,b:=c.old[i],c.old[j]
				return cmp.Or(cmp.Compare(weight(a.name)/float64(max(a.size,1)),weight(b.name)/float64(max(b.size,1))),cmp.Compare(i,j))
			})
		}
		nr:=len(c.old);if lr134Mode=="value"{nr=len(order)}
		for pos:=0;pos<nr;pos++ {
			i:=pos
			if lr134Mode=="value"{i=order[pos]}
			e:=c.old[i]'''
assert old in f;f=f.replace(old,new,1);s=s[:a]+f+s[b:];p.write_text(s)
