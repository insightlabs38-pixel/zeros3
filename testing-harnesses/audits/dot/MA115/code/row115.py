from pathlib import Path
import re,sys
mode,src,out=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (c *repCLCtx) key(')
b=s.index('// Port source:',a)
key=s[a:b]
parts='''type repCLKeyPart struct {
	data []byte
	id repIXIdentity
	n uint32
	kind uint8 // 0 raw, 1 length-prefixed string, 2 identity, 3 little-endian scalar
}

func repCLRawPart(b []byte) repCLKeyPart {return repCLKeyPart{data:b}}
func repCLIDPart(i repIXIdentity) repCLKeyPart{return repCLKeyPart{id:i,kind:2}}
func repCLU32Part(n uint32) repCLKeyPart{return repCLKeyPart{n:n,kind:3}}

func (c *repCLCtx) strPart(t int,r uint32,ci int) repCLKeyPart {
	return repCLKeyPart{data:c.strAt(c.col(t,r,ci)),kind:1}
}
func (c *repCLCtx) blobPart(t int,r uint32,ci int) repCLKeyPart {
	return repCLIDPart(c.blobIdentity(c.col(t,r,ci)))
}
func (c *repCLCtx) refPart(set uint8,v uint32) repCLKeyPart {
	t,r,ok:=repCLRowOf(set,v)
	if !ok {
		c.fail("reference %#x outside set %d",v,set)
		return repCLIDPart(repCLnullID)
	}
	if t<0 { return repCLIDPart(repCLnullID) }
	return repCLIDPart(c.id(t,r))
}
func (c *repCLCtx) codedPart(fam int,t int,r uint32,ci int)repCLKeyPart {
	return c.refPart(uint8(repCLSetCoded0+fam),c.col(t,r,ci))
}
func (c *repCLCtx) simplePart(target int,t int,r uint32,ci int)repCLKeyPart {
	return c.refPart(uint8(target),c.col(t,r,ci))
}

// Hash the original tag and byte stream, without allocating one encoded slice
// per field. Identity and numeric fields are fixed-width by value.
func repCLHashKey(tag byte,parts ...repCLKeyPart) repIXIdentity {
	h:=sha256.New()
	h.Write([]byte{tag})
	var scratch [binary.MaxVarintLen64]byte
	for i:=range parts{
		p:=&parts[i]
		switch p.kind {
		case 0: h.Write(p.data)
		case 1:
			h.Write(binary.AppendUvarint(scratch[:0],uint64(len(p.data))))
			h.Write(p.data)
		case 2: h.Write(p.id[:])
		case 3:
			binary.LittleEndian.PutUint32(scratch[:4],p.n)
			h.Write(scratch[:4])
		}
	}
	var out repIXIdentity
	h.Sum(out[:0])
	return out
}

'''
def split_args(s):
 stack=0;lo=0;out=[]
 for j,ch in enumerate(s):
  if ch in '([':stack+=1
  elif ch in ')]':stack-=1
  elif ch==',' and stack==0:
   out.append(s[lo:j].strip());lo=j+1
 out.append(s[lo:].strip())
 assert stack==0
 return out
assert mode in ('strpart','keypart')
def convert(x):
 k,*args=split_args(x[1])
 assert k=='tag'
 out=[k]
 for arg in args:
  if arg.startswith('c.strCol('):
   out.append(arg.replace('c.strCol','c.strPart',1))
  elif mode=='keypart' and arg.startswith(('c.blobCol(', 'c.simpleKey(', 'c.codedKey(', 'repCLu32(')):
   out.append(arg.replace('c.blobCol','c.blobPart',1).replace('c.codedKey','c.codedPart',1).replace('c.simpleKey','c.simplePart',1).replace('repCLu32','repCLU32Part',1))
  elif mode=='keypart' and arg=='o[:]':
   out.append('repCLIDPart(o)')
  elif mode=='keypart' and arg=='enc':
   out.append('enc')
  else:
   out.append('repCLRawPart('+arg+')')
 return 'return repCLHashKey('+', '.join(out)+')'
key,n=re.subn(r'return repIXHash\(([^\n]*)\)',convert,key)
assert n>=18 and 'repIXHash' not in key
if mode=='keypart':
 key=key.replace('var enc []byte','var enc repCLKeyPart').replace('enc = id[:]','enc = repCLIDPart(id)')
Path(out).write_text(s[:a]+parts+key+s[b:])
