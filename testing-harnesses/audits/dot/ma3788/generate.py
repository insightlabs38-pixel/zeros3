from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3776/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('type repReadCache struct')
j=s.index('// repCache returns',i)
p=s[i:j]
def pc(a,b):
 global p
 assert p.count(a)==1,a
 p=p.replace(a,b,1)
pc('rootTicket uint64','rootTicket uint64\n\tfrontDebt int')
pc('c.order = append(c.order, repCacheKey{id: id})','c.appendOrder(repCacheKey{id:id})')
pc('c.order = append(c.order, repCacheKey{id: id, derived: true})','c.appendOrder(repCacheKey{id:id,derived:true})')
pc('c.order = append(c.order, repCacheKey{uuid: r.ManifestUUID, id:id})','c.appendOrder(repCacheKey{uuid:r.ManifestUUID,id:id})')
pc('if !shrink{clear(c.order[len(q):])}','if !shrink{clear(c.order[len(q):])}else{c.frontDebt=0}')
pc('c.rootTicket=0','c.rootTicket=0\n\tc.frontDebt=0')
pc('c.order = c.order[1:]','c.order = c.order[1:]\n\t\tc.frontDebt++')
a='''	}
}

'''
assert p.endswith(a)
p=p[:-len(a)]+'''	}
	if c.frontDebt>=512 && c.frontDebt>cap(c.order) {
		if len(c.order)==0{c.order=nil}else{
			next:=make([]repCacheKey,0,len(c.order)+min(len(c.order),64))
			c.order=append(next,c.order...)
		}
		c.frontDebt=0
	}
}

func (c *repReadCache) appendOrder(k repCacheKey) {
	if len(c.order)==cap(c.order){c.frontDebt=0}
	c.order=append(c.order,k)
}

'''
b.write_text(s[:i]+p+s[j:])
