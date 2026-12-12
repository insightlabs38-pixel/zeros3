from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (b *remoteBody) readIndex(');b=s.index('// spanReadable reports',a);q=s[a:b]
old='''if i := slices.Index(c.order, k); i >= 0 {
			c.order = append(slices.Delete(c.order, i, i+1), k)
		}'''
assert q.count(old)==1
q=q.replace(old,'''n:=len(c.order)
        mode:=ma2189Mode.Load()
        switch {
        case mode!=0 && n>0 && c.order[n-1]==k:
            // Already most-recent. No order search or slice motion.
        case mode==2 && n>1 && c.order[n-2]==k:
            c.order[n-2],c.order[n-1]=c.order[n-1],k
        default:
            if i:=slices.Index(c.order,k);i>=0 {
                c.order=append(slices.Delete(c.order,i,i+1),k)
            }
        }''')
p.write_text(s[:a]+q+s[b:]+'\nvar ma2189Mode atomic.Int32\n')
