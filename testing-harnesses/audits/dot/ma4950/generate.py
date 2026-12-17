from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]); s=p.read_text()
a=s.index("func (s *Store) remoteCleanSelect("); b=s.index("\n}\n",a)+3
o=s[a:b]
head='func (s *Store) remoteCleanSelect(st *packState, usages []packUsage, rep *MaintReport) map[int32]bool {\n\tc := s.remoteCleaning()'
new='func ma4950Select(c *remoteCleaning, st *packState, usages []packUsage, rep *MaintReport, now time.Time, stat func(string)(os.FileInfo,error), bound bool) map[int32]bool {'
assert o.count(head)==o.count('\n\tnow := time.Now()')==o.count('os.Stat(p.path)')==1
m=o.replace(head,new).replace('\n\tnow := time.Now()','').replace('os.Stat(p.path)','stat(p.path)')
x=m.index('\n\t\tage := time.Duration(0)');y=m.index('\n\t}\n\tif len(objs)',x)
m=m[:x]+ '\n\t\tif !bound {\n' +m[x:y]+'\n\t\t}'+m[y:]
old='\t\tcl := c.clean(o.size, o.live, o.age)'
replacement='''        cl := false
        if !bound {
            cl = c.clean(o.size, o.live, o.age)
        } else {
            lo := c.clean(o.size, o.live, 0)
            if o.live >= 0 && lo == c.clean(o.size, o.live, time.Duration(1<<63-1)) {
                cl = lo
            } else {
                for _, i := range o.members {
                    age := time.Duration(0)
                    if fi, err := stat(st.packs[i].path); err == nil {
                        age = max(now.Sub(fi.ModTime()), 0)
                    }
                    if o.age < 0 || age < o.age { o.age = age }
                    if o.age == 0 { break }
                }
                cl = c.clean(o.size, o.live, o.age)
            }
        }'''
assert m.count(old)==1
q.write_text(s[:b]+"\n\n"+m.replace(old,replacement)+s[b:])
