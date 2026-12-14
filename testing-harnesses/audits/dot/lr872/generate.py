from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def sub(x,y):
 global s
 assert s.count(x)==1,x
 s=s.replace(x,y)
sub('func (c *rgPlanCache) get(kind byte, k [32]byte) []byte {','''var lr872Trace func(string, byte, [32]byte, int)

func (c *rgPlanCache) get(kind byte, k [32]byte) []byte {
    if lr872Trace!=nil{lr872Trace("get",kind,k,0)}''')
sub('''	if len(payload) > rgPlanCacheEntry-64 || !c.room(kind, int64(len(payload)+45)) {''','''    if lr872Trace!=nil{lr872Trace("put",kind,k,len(payload)+45)}
	if len(payload) > rgPlanCacheEntry-64 || !c.room(kind, int64(len(payload)+45)) {''')
sub('''func (c *rgPlanCache) touch(kind byte, k [32]byte) {''','''func (c *rgPlanCache) touch(kind byte, k [32]byte) {
    if lr872Trace!=nil{lr872Trace("touch",kind,k,0)}''')
b.write_text(s)
