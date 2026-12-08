from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('// get returns an entry\'s payload, or nil.')
b=s.index('func (c *rgPlanCache) use(path string)',a)
t=s[a:b]
pairs=[('_ = os.Chtimes(p, now, now) // recency for eviction','_ = planStamp684(p, now, true) // recency for eviction'),
       ('if os.Chtimes(p, now, now) == nil {','if planStamp684(p,now,false) == nil {')]
for x,y in pairs:
 assert t.count(x)==1
 t=t.replace(x,y)
hook='''var testPlanStamp684 func(string,time.Time,bool) error
func planStamp684(p string,now time.Time,hit bool)error{
   if testPlanStamp684!=nil{return testPlanStamp684(p,now,hit)}
   return os.Chtimes(p,now,now)
}

'''
Path(argv[2]).write_text(s[:a]+hook+t+s[b:])
