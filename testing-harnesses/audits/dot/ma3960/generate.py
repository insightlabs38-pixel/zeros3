from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('type projectionTree struct');j=s.index('type projectionCursor struct',i)
p=s[i:j]
p=p.replace('rows     int','''rows     int
    ma3960Sparse bool
    ma3960Sums [namespaceProjectionDepth+1]map[int][32]byte''')
p=p.replace('leaves: make(map[int][]projectionRow)}','leaves: make(map[int][]projectionRow),ma3960Sparse:ma3960Mode!=0&&len(rows)<=128}')
x='''for level := range t.levels {
		t.levels[level] = make([][32]byte, 1<<(4*level))
	}'''
assert p.count(x)==1
p=p.replace(x,'''if !t.ma3960Sparse{t.ma3960Dense()}''')
p=p.replace('t.levels[namespaceProjectionDepth][n] = projectionLeaf(entries)','t.ma3960Set(namespaceProjectionDepth,n,projectionLeaf(entries))')
x='''down := t.levels[level+1]
		for n := range t.levels[level] {
			t.levels[level][n] = projectionBranch(level, (*[namespaceProjectionWidth][32]byte)(down[n*namespaceProjectionWidth:]))
		}'''
assert p.count(x)==1
p=p.replace(x,'''if t.ma3960Sparse {
        for child:=range t.ma3960Sums[level+1]{
          parent:=child/namespaceProjectionWidth
          if _,ok:=t.ma3960Sums[level][parent];ok{continue}
          children:=t.ma3960Children(level+1,parent*namespaceProjectionWidth)
          t.ma3960Set(level,parent,projectionBranch(level,&children))
        }
      }else{
      '''+x+'''
      }''')
x='func (t *projectionTree) root() [32]byte { return t.levels[0][0] }'
assert p.count(x)==1
p=p.replace(x,'''func (t *projectionTree) root() [32]byte {
    if t.ma3960Sparse{return t.ma3960Sums[0][0]}
    return t.levels[0][0]
}
func (t *projectionTree) ma3960Set(level,id int,sum [32]byte) {
    if !t.ma3960Sparse{t.levels[level][id]=sum;return}
    if sum==[32]byte{}{delete(t.ma3960Sums[level],id);return}
    if t.ma3960Sums[level]==nil{t.ma3960Sums[level]=make(map[int][32]byte)}
    t.ma3960Sums[level][id]=sum
}
func (t *projectionTree) ma3960Children(level,start int)(out [namespaceProjectionWidth][32]byte){
    if !t.ma3960Sparse {return *(*[namespaceProjectionWidth][32]byte)(t.levels[level][start:])}
    for i:=range out{out[i]=t.ma3960Sums[level][start+i]}
    return
}
func (t *projectionTree) ma3960Dense(){
    for level:=range t.levels{
      t.levels[level]=make([][32]byte,1<<(4*level))
      for id,sum:=range t.ma3960Sums[level]{t.levels[level][id]=sum}
      t.ma3960Sums[level]=nil
    }
    t.ma3960Sparse=false
}''')
x='lvl := namespaceProjectionDepth\n\tchanged :='
assert p.count(x)==1
p=p.replace(x,'''lvl := namespaceProjectionDepth
    if commit && t.ma3960Sparse && len(leaves)+len(t.ma3960Sums[lvl])>128 {
      after:=len(t.ma3960Sums[lvl])
      for id,rows:=range leaves{
        _,exists:=t.ma3960Sums[lvl][id]
        if !exists&&len(rows)>0 {after++} else if exists&&len(rows)==0 {after--}
      }
      if after>128{t.ma3960Dense()}
    }
    changed :=''')
p=p.replace('t.levels[lvl][id] = sum','t.ma3960Set(lvl,id,sum)').replace('children := *(*[namespaceProjectionWidth][32]byte)(t.levels[lvl][start:])','children := t.ma3960Children(lvl,start)')
s=s[:i]+p+s[j:]
i=s.index('func projectionQuery(');j=s.index('func (srv *Server) handleNamespaceProjection(',i)
p=s[i:j]
p=p.replace('projectionIDs(&r, len(t.levels[level]))','projectionIDs(&r, 1<<(4*level))')
x='children := t.levels[level+1][id*namespaceProjectionWidth : (id+1)*namespaceProjectionWidth]'
assert p.count(x)==1
p=p.replace(x,'''if t.ma3960Sparse{
          children:=t.ma3960Children(level+1,id*namespaceProjectionWidth)
          for _,child:=range children{out=append(out,child[:width]...)}
          continue
        }
        '''+x)
b.write_text(s[:i]+p+s[j:])
