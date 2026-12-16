from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def put(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
put('func repMDparseModelRecipe(rep *repObject) (*repMDmodelRecipe, error) {',
'''func repMDparseModelRecipe(rep *repObject) (*repMDmodelRecipe,error){
    return repMDparseModelRecipeSelected(rep,true,nil)
}
type ma4168Select struct {off,end,first int64; count int}
func repMDparseModelRecipeSelected(rep *repObject,names bool, keep *ma4168Select) (*repMDmodelRecipe, error) {''')
put('r := &repMDmodelRecipe{Ops: make([]repMDmodelOp, 0, n)}',
'''r:=&repMDmodelRecipe{}
if keep==nil { r.Ops=make([]repMDmodelOp,0,n) } else {keep.count=int(n)}''')
put('''		total += op.Size
		r.Ops = append(r.Ops, op)''',
'''        if keep==nil || max(total,keep.off)<min(total+op.Size,keep.end) {
            if keep!=nil && len(r.Ops)==0{keep.first=total}
            r.Ops=append(r.Ops,op)
        }
        total+=op.Size''')
put('r.Names = append(r.Names, repMDmodelName{int(o), string(b[:l])})',
'if names {r.Names=append(r.Names,repMDmodelName{int(o),string(b[:l])})}')
i=s.index('func repMDReadModelRange(')
pre,s=s[:i],s[i:]
j=s.index('func repMDreadMemberRange(')
s,post=s[:j],s[j:]
put('r, err := repMDparseModelRecipe(c.Rep)',
'''mode:=ma4168Mode.Load()
var subset ma4168Select
var keep *ma4168Select
if mode==2 && n<=64<<10 {
    subset=ma4168Select{off:off,end:off+n}
    keep=&subset
}
r,err:=repMDparseModelRecipeSelected(c.Rep,mode==0,keep)''')
put('if err := c.decodeWork().step(int64(len(r.Ops))); err != nil {',
'''pos,count:=int64(0),len(r.Ops)
if keep!=nil {pos,count=keep.first,keep.count}
if err:=c.decodeWork().step(int64(count));err!=nil{''')
put('\n\tpos := int64(0)\n','\n')
b.write_text(pre+s+post)
