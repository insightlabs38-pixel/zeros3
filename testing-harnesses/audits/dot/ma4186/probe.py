from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("TestMA4174CrossVersionCLR","TestMA4186CoalescedCLR").replace("MA4174 family=","MA4186 family=").replace("MA4174 exact:","MA4186 exact:")
def once(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
once('\tvar cur int\n\tvar prev int64', '\tvar cur, scan int\n\tvar prev int64')
once('func ma4174Match(t *testing.T, old, new []ma4158Body, control []xdOp, target []byte, normalize bool)',
     'func ma4174Match(t *testing.T, old, new []ma4158Body, control []xdOp, target []byte, normalize,overlayOnly bool)')
once('''		ops = ma4174Clip(ops, control, prev, r.body.Off, &cur, target)
		baseline := ma4174Clip(nil, control, r.body.Off, r.body.End, &cur, target)''',
     '''        if !overlayOnly {ops=ma4174Clip(ops,control,prev,r.body.Off,&cur,target)}
        baseline := ma4174Clip(nil, control, r.body.Off, r.body.End, &scan, target)''')
once('''		ops = append(ops, next...)
		prev = r.body.End''',
     '''        if !overlayOnly||ma4174Price(next)<ma4174Price(baseline){
              if overlayOnly{ops=ma4174Clip(ops,control,prev,r.body.Off,&cur,target)}
              ops=append(ops,next...)
              prev=r.body.End
            }''')
once('[]string{"generic", "clipped-control", "raw-method", "normalized-method"}',
     '[]string{"generic","generic-join","clipped-join","raw-overlay","norm-overlay","norm-overlay-join"}')
once('''				if opt == "clipped-control" {
					o = ma4174ClipOnly(control, newRows, newer)
				} else if opt != "generic" {
					o, f, m = ma4174Match(t, oldRows, newRows, control, newer, opt == "normalized-method")
				}''',
     '''                switch opt{
                case "generic-join":
                   o=ma4186Join(o,newer)
                case "clipped-join":
                   o=ma4186Join(ma4174ClipOnly(control,newRows,newer),newer)
                case "raw-overlay","norm-overlay","norm-overlay-join":
                   o,f,m=ma4174Match(t,oldRows,newRows,control,newer,opt!="raw-overlay",true)
                   if opt=="norm-overlay-join"{o=ma4186Join(o,newer)}
                }''')
s+='''
func ma4186Join(v []xdOp,target []byte)[]xdOp{
 out:=make([]xdOp,0,len(v))
 for _,cur:=range v{
  if len(out)>0{
    prev:=&out[len(out)-1]
    if len(prev.res)==0&&len(cur.res)==0&&prev.tpos+prev.n==cur.tpos && prev.base==cur.base &&
      (prev.base<0||prev.off+prev.n==cur.off){
        prev.n+=cur.n
        if prev.base<0{prev.lit=target[prev.tpos:prev.tpos+prev.n]}
        continue
    }
  }
  out=append(out,cur)
 }
 return out
}
'''
b.write_text(s)
