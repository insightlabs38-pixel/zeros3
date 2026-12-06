"""Resolve seven known conflicts between exact MA221 and closed DF46."""
from pathlib import Path
import re,sys
s=Path(sys.argv[1]).read_text()
rx=r'^<<<<<<< selected-MA221\n(.*?)^\|\|\|\|\|\|\| closed-DF45\n(.*?)^=======\n(.*?)^>>>>>>> closed-DF46\n'
choices=list(re.finditer(rx,s,re.S|re.M))
assert len(choices)==7
keep=[]
for k,m in enumerate(choices):
    a,old,b=m.groups()
    if k==0:
        assert 'newNativeDictWith' in a and 'if keep != nil' in b
        keep.append(a+b[b.index('\tif keep != nil'):])
    elif k in (1,2,3):
        keep.append(a)
    elif k==4:
        assert 'splitColdCarry' in a and 'coldCarryEnabled' in b
        keep.append(a+b)
    elif k==5:
        assert 'classifyRebalancePack152' in a
        keep.append(a.replace('\treturn c\n','\treturn c, lead\n',1))
    elif k==6:
        assert 'c, action, to, err' in a and 'c, lead, err' in b
        keep.append('\t\tc, lead, action, to, err := s.classifyRebalancePackLead152(st, idx, tg, loose, opt, meta)\n')
for m,z in reversed(list(zip(choices,keep))):
    s=s[:m.start()]+z+s[m.end():]
def once(x,y):
    global s
    assert s.count(x)==1,(x,s.count(x))
    s=s.replace(x,y,1)
i=s.index('func (s *Store) stageRecordsParallelH(')
j=s.index('\nfunc ',i+5)
a,x,z=s[:i],s[i:j],s[j:]
x=x.replace('c.blockLog, c.blk, c.preset, c.native = tmpl.blockLog, tmpl.blk, tmpl.preset, tmpl.native','c.blockLog, c.blk, c.preset, c.native, c.carry = tmpl.blockLog, tmpl.blk, tmpl.preset, tmpl.native, tmpl.carry')
x=x.replace('c.blk, c.dfor, c.preset, c.native = nil, nil, false, false','c.blk, c.dfor, c.preset, c.native, c.carry = nil, nil, false, false, nil')
x=x.replace('\t\tencode := func(r *stagedRecord,', '''		transport := func(r *stagedRecord, sum [32]byte, c *packCompressor) bool {
			if c != nil && c.native {
				if payload, logical, ok := c.carry.transport(sum, c.blk, c.blockLog); ok {
					r.payload, r.codec, r.logical = payload, packCodecNative, logical
					return true
				}
			}
			return false
		}
		encode := func(r *stagedRecord,''')
x=x.replace('data, e := read(batch[lo+k].sum)','sum := batch[lo+k].sum\n\t\t\t\tif transport(&out[k], sum, c) { return }\n\t\t\t\tdata, e := read(sum)')
x=x.replace('data, e := readWithHandle(batch[lo+k].sum, w.handle)','sum := batch[lo+k].sum\n\t\t\t\tif transport(&out[k], sum, w.comp) { return }\n\t\t\t\tdata, e := readWithHandle(sum, w.handle)')
assert x.count('if transport(&out[k]')==2
s=a+x+z
once('return s.classifyPackEntries152(st, idx, tg, loose, entries), nil',
     'c, lead := s.classifyPackEntries152(st, idx, tg, loose, entries, meta)\n\treturn c, lead, nil')
once('loose map[[32]byte]int64, entries []packEntry) packClass {',
     'loose map[[32]byte]int64, entries []packEntry, meta func([32]byte) bool) (packClass, [32]byte) {')
head='func (s *Store) classifyRebalancePack152(st *packState, idx int32, tg *tierTargets, loose map[[32]byte]int64, opt rebalanceOptions) (packClass, string, tier, error) {'
once(head,head+'''
	c, _, action, to, err := s.classifyRebalancePackLead152(st, idx, tg, loose, opt, nil)
	return c, action, to, err
}

func (s *Store) classifyRebalancePackLead152(st *packState, idx int32, tg *tierTargets, loose map[[32]byte]int64, opt rebalanceOptions, meta func([32]byte) bool) (packClass,[32]byte,string,tier,error) {''')
i=s.index('func (s *Store) classifyRebalancePackLead152(')
j=s.index('\n// designated',i)
a,x,z=s[:i],s[i:j],s[j:]
x=x.replace('c, err := s.classifyPack(st, idx, tg, loose)','c, lead, err := s.classifyPackLead(st, idx, tg, loose, meta)')
x=x.replace('return packClass{}, "", 0,','return packClass{}, [32]byte{}, "", 0,')
x=x.replace('return c, action, to, nil','return c, lead, action, to, nil')
x=x.replace('c := s.classifyPackEntries152(st, idx, tg, loose, entries)','c, lead := s.classifyPackEntries152(st, idx, tg, loose, entries, meta)')
x=x.replace('return c, "deferred",','return c, lead, "deferred",')
x=x.replace('return c, "recode",','return c, lead, "recode",')
s=a+x+z
assert not re.search(r'^(<{7}|\|{7}|={7}|>{7})',s,re.M)
Path(sys.argv[2]).write_text(s)
