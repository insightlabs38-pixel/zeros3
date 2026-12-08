from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('type rgPlanCache struct')
b=s.index('// rgPlanCacheTrim',a)
t=s[a:b]
def e(o,n):
 global t
 assert t.count(o)==1,(o,t.count(o))
 t=t.replace(o,n)
e('\told     []rgPlanEnt','\told     []rgPlanEnt\n\troomStart [7]int // permanently ineligible prefix by incoming rank')
e('c.scanned, c.old, c.total = true, nil, 0','c.scanned, c.old, c.total = true, nil, 0\n\tclear(c.roomStart[:])')
e('''\t\tvar victims []int
\t\tfor i, e := range c.old {''','''\t\tvar victims []int
        rank := rgPlanCacheRank(kind)
        for i := c.roomStart[rank]; i < len(c.old); i++ {
            e := c.old[i]''')
e('''rgPlanCacheRank(ek) >= rgPlanCacheRank(kind) {
\t\t\t\tcontinue
\t\t\t}''','''rgPlanCacheRank(ek) >= rank {
                // gone, used, scan-time timestamps and rank cannot become
                // eligible again before the next scan.
                if len(victims)==0 {
                    c.roomStart[rank]=i+1
                }
                continue
            }''')
Path(argv[2]).write_text(s[:a]+t+s[b:])
