from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def region(a,b,x,y):
 global s
 i=s.index(a);j=s.index(b,i)
 assert s[i:j].count(x)==1,(x,s[i:j].count(x))
 s=s[:i]+s[i:j].replace(x,y,1)+s[j:]
region('type remoteDiskCache struct','// remoteDiskOpenFiles','\topen   int','\tall remoteDiskFile\n\topen   int')
region('type remoteDiskFile struct','func openRemoteDiskCache','\tlast       int64','\tlast       int64\n\tname string\n\tevPrev,evNext *remoteDiskFile')
region('func openRemoteDiskCache','func (c *remoteDiskCache) bytes','c.lru.next, c.lru.prev = &c.lru, &c.lru','c.lru.next, c.lru.prev = &c.lru, &c.lru\n c.all.evNext,c.all.evPrev=&c.all,&c.all')
region('func (c *remoteDiskCache) close()','// closeHandle','c.files = map[string]*remoteDiskFile{}','c.files = map[string]*remoteDiskFile{}\n c.all.evNext,c.all.evPrev=&c.all,&c.all')
region('func (c *remoteDiskCache) file(','func (c *remoteDiskCache) slot','f.last = c.clock','f.last = c.clock\n c.ma2028Touch(f)')
region('func (c *remoteDiskCache) file(','func (c *remoteDiskCache) slot','c.files[name] = f','c.files[name] = f\n f.name=name\n c.ma2028Touch(f)')
i=s.index('// evictTo removes')
s=s[:i]+'''var ma2028Indexed atomic.Bool

func (c *remoteDiskCache) ma2028Touch(f *remoteDiskFile){
 if f.evPrev!=nil {c.ma2028Drop(f)}
 f.evPrev,f.evNext=&c.all,c.all.evNext
 c.all.evNext.evPrev,c.all.evNext=f,f
}
func (c *remoteDiskCache) ma2028Drop(f *remoteDiskFile){
 if f.evPrev==nil{return}
 f.evPrev.evNext,f.evNext.evPrev=f.evNext,f.evPrev
 f.evPrev,f.evNext=nil,nil
}

'''+s[i:]
a='''		victim, oldest := "", int64(math.MaxInt64)
		for n, f := range c.files {
			if n != keep && f.last < oldest {
				victim, oldest = n, f.last
			}
		}'''
b='''        victim:=""
        if ma2028Indexed.Load(){
            f:=c.all.evPrev
            if f!=&c.all && f.name==keep {f=f.evPrev}
            if f!=&c.all {victim=f.name}
        }else{
            oldest:=int64(math.MaxInt64)
            for n,f:=range c.files{
                if n!=keep && f.last<oldest{victim,oldest=n,f.last}
            }
        }'''
region('func (c *remoteDiskCache) evictTo','// forget deletes',a,b)
region('func (c *remoteDiskCache) evictTo','// forget deletes','delete(c.files, victim)','c.ma2028Drop(f)\n delete(c.files,victim)')
region('func (c *remoteDiskCache) forget','// ---- remote bodies','delete(c.files, name)','c.ma2028Drop(f)\n delete(c.files,name)')
p.write_text(s)
