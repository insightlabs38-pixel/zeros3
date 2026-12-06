from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (c *rgPlanCache) get(');b=s.index('// rgPlanCacheOpen',a)
f=s[a:b].replace('''	if err != nil {
		return nil
	}''','''	if err != nil {
		fmt.Printf("L134 g %c %x 0 0\\n",kind,k)
		return nil
	}''',1)
f=f.replace('''		c.st.Corrupt++
		os.Remove(p)
		return nil''','''		c.st.Corrupt++
		os.Remove(p)
		fmt.Printf("L134 g %c %x 0 0\\n",kind,k)
		return nil''',1)
f=f.replace('''	c.use(p)
	return payload''','''	c.use(p)
	fmt.Printf("L134 g %c %x %d 1\\n",kind,k,len(b))
	return payload''',1)
s=s[:a]+f+s[b:]
a=s.index('func (c *rgPlanCache) put(');b=s.index('// touch marks',a)
f=s[a:b].replace('''	c.st.WrittenBytes += int64(len(b))''','''	c.st.WrittenBytes += int64(len(b))
	fmt.Printf("L134 p %c %x %d 1\\n",kind,k,len(b))''',1)
s=s[:a]+f+s[b:]
a=s.index('func (c *rgPlanCache) touch(');b=s.index('func (c *rgPlanCache) use(',a)
f=s[a:b].replace('''	if os.Chtimes(p, now, now) == nil {
		c.use(p)
	}''','''	if os.Chtimes(p, now, now) == nil {
		c.use(p)
		fmt.Printf("L134 t %c %x 0 1\\n",kind,k)
	} else {
		fmt.Printf("L134 t %c %x 0 0\\n",kind,k)
	}''',1)
s=s[:a]+f+s[b:];p.write_text(s)
