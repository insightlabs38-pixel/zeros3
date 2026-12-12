from pathlib import Path
import sys
native=Path(sys.argv[1]).read_text()
start=native.index('func (g *rgGraph) partition()')
end=native.index('// markSurvivors',start)
stock=native[start:end].replace('func (g *rgGraph) partition()', 'func (g *rgGraph) ma2403StockPartition()')
a=Path(sys.argv[2]).read_text()
a=a[a.index('func ma2400Graph'):a.index('func TestMA2400PartitionExactOrder')].replace('ma2400','ma2403')
s='''package main
import ("bytes"; "maps"; "math/rand"; "reflect"; "slices"; "testing")

'''+stock+a+'''
func TestMA2403ExactPartitionSlab(t *testing.T) {
 for _, n:=range []int{0,1,127,4097,65536}{
  for _,family:=range []int{1,8,127,65536}{
   for _,skew:=range []bool{false,true}{
    for _,joint:=range []bool{false,true}{
      g:=ma2403Graph(n,family,skew);g.pol.JointPlacement=joint
      g.ma2403StockPartition()
      want,ids,layout:=g.parts,slices.Clone(g.partOf),slices.Clone(g.layoutOrder)
      g.partition()
      if !reflect.DeepEqual(want,g.parts)||!slices.Equal(ids,g.partOf)||!slices.Equal(layout,g.layoutOrder){
         t.Fatal("partition order and membership must remain exact",n,family,skew,joint)
      }
      if !joint {
         if n<=127&&!reflect.DeepEqual(want,ma2403Reference(g)){t.Fatal("BFS result differs",n,family,skew)}
         for _,m:=range g.parts{if cap(m)!=len(m){t.Fatal("member slab has shared spare capacity")}}
      }
    }
   }
  }
 }
}
'''
Path(sys.argv[3]).write_text(s)
