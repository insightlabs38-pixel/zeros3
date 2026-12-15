from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/'ma3752/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
lo=s.index("type repReadCache struct")
hi=s.index("// repCache returns",lo)
p=s[lo:hi]
def pc(x,y,n=1):
 global p
 assert p.count(x)==n,x
 p=p.replace(x,y)
pc("rootTicket uint64","rootTicket uint64\n\tfrontDebt int")
pc("c.order = append(c.order, repCacheKey{id: id})","c.ma3768Queue(repCacheKey{id:id})")
pc("c.order = append(c.order, repCacheKey{id: id, derived: true})","c.ma3768Queue(repCacheKey{id:id,derived:true})")
pc("c.order = append(c.order, repCacheKey{uuid: r.ManifestUUID, id:id})","c.ma3768Queue(repCacheKey{uuid:r.ManifestUUID,id:id})")
pc("c.order=q","c.order=q\n\tc.frontDebt=0")
pc("c.rootTicket=0","c.rootTicket=0\n\tc.frontDebt=0")
pc("c.order = c.order[1:]","c.order = c.order[1:]\n\t\tif ma3768On {c.frontDebt++}")
x='''	}
}

'''
assert p.endswith(x)
p=p[:-len(x)]+'''	}
	if ma3768On && c.frontDebt>=512 && c.frontDebt>cap(c.order) {
		if len(c.order)==0{c.order=nil}else{
			next:=make([]repCacheKey,0,len(c.order)+min(len(c.order),64))
			c.order=append(next,c.order...)
		}
		c.frontDebt=0
	}
}

func (c *repReadCache) ma3768Queue(k repCacheKey) {
	if ma3768On&&len(c.order)==cap(c.order){c.frontDebt=0}
	c.order=append(c.order,k)
}

'''
b.write_text(s[:lo]+p+s[hi:])
