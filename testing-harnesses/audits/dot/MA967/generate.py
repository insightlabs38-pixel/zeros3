from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('type sqliteRecipe struct');b=s.index('// ---- CAR kind',a);r=s[a:b]
def edit(a,b):
 global r
 assert r.count(a)==1,a
 r=r.replace(a,b)
edit('nodes            [][32]byte','nodes [][32]byte\n memberView []repMember')
edit('func parseSQLiteRecipe(head []byte, nodes [][32]byte) (*sqliteRecipe, error) {','''func parseSQLiteRecipe(head []byte,nodes [][32]byte)(*sqliteRecipe,error){
 rc,e:=sqliteRecipeCount(head,len(nodes))
 if rc!=nil{rc.nodes=nodes}
 return rc,e
}
func sqliteRecipeCount(head []byte,nodeCount int) (*sqliteRecipe,error) {''')
edit('pages: int64(size / ps), nodes: nodes','pages: int64(size / ps)')
edit('int64(len(nodes)) != want {\n\t\treturn nil, repCorrupt("SQLite lists %d nodes, geometry implies %d", len(nodes), want)','int64(nodeCount) != want {\n return nil,repCorrupt("SQLite lists %d nodes, geometry implies %d",nodeCount,want)')
edit('out := make([]sqliteEntry, 0, want)\n\tpos := 0\n\tfor int64(len(out)) < want {','''return parseSQLiteNodeRange(nb,want,0,want)
}
func parseSQLiteNodeRange(nb []byte,want,lo,hi int64)([]sqliteEntry,error){
 out:=make([]sqliteEntry,0,hi-lo)
 pos:=0
 for i:=int64(0);i<want;i++{''')
edit('len(out), want)', 'i, want)')
edit('copy(e.id[:], nb[pos:])\n\t\tpos += 32\n\t\tout = append(out, e)','if lo<=i && i<hi {copy(e.id[:],nb[pos:]);out=append(out,e)}\n pos+=32')
edit('nodes := make([][32]byte, 0, len(c.Rep.Members))','var nodes [][32]byte\n borrow:=ma967Mode.Load()&1!=0\n if !borrow{nodes=make([][32]byte,0,len(c.Rep.Members))}')
edit('nodes = append(nodes, c.Rep.Members[i].SHA)','if !borrow{nodes=append(nodes,c.Rep.Members[i].SHA)}')
edit('return parseSQLiteRecipe(c.Rep.Recipe, nodes)','if !borrow{return parseSQLiteRecipe(c.Rep.Recipe,nodes)}\n rc,e:=sqliteRecipeCount(c.Rep.Recipe,len(c.Rep.Members));if rc!=nil {rc.memberView=c.Rep.Members};return rc,e')
edit('func (rc *sqliteRecipe) loadNode(c *repCall, k int64) ([]sqliteEntry, error) {\n\tnb, err := c.get(rc.nodes[k])','''func (rc *sqliteRecipe) nodeCount()int {if rc.memberView!=nil{return len(rc.memberView)};return len(rc.nodes)}
func (rc *sqliteRecipe) loadNode(c *repCall,k int64)([]sqliteEntry,error){
  return rc.loadNodeRange(c,k,0,rc.pagesIn(k))
}
func (rc *sqliteRecipe) loadNodeRange(c *repCall,k,lo,hi int64)([]sqliteEntry,error){
 var id [32]byte
 if rc.memberView!=nil{id=rc.memberView[k].SHA}else{id=rc.nodes[k]}
 nb,err:=c.get(id)''')
edit('ents, err := parseSQLiteNode(nb, rc.pagesIn(k))','ents,err:=parseSQLiteNodeRange(nb,rc.pagesIn(k),lo,hi)')
assert r.count('len(rc.nodes)); k++')==2
r=r.replace('len(rc.nodes)); k++','rc.nodeCount()); k++')
edit('''		ents, err := rc.loadNode(c, k)
		if err != nil {
			return err
		}
		last := min((end-1)/ps, rc.pages-1, (k+1)*int64(rc.fanout)-1)
		c.prefetch(entryIDs(ents[pg-k*int64(rc.fanout) : last-k*int64(rc.fanout)+1]))
		for ; pg <= last && pos < end; pg++ {
			data, err := rc.page(c, ents[pg-k*int64(rc.fanout)], pg)''','''		last:=min((end-1)/ps,rc.pages-1,(k+1)*int64(rc.fanout)-1)
    lo:=pg-k*int64(rc.fanout)
    hi:=last-k*int64(rc.fanout)+1
    nodeBase:=k*int64(rc.fanout)
    mode:=ma967Mode.Load()
    var ents []sqliteEntry
    if mode&2!=0&&hi-lo<=8{
      ents,err=rc.loadNodeRange(c,k,lo,hi)
      nodeBase=pg
    }else{
      ents,err=rc.loadNode(c,k)
      ents=ents[lo:hi]
      nodeBase=pg
    }
    if err!=nil{return err}
    if mode&4==0||len(ents)>1{c.prefetch(entryIDs(ents))}
    for ;pg<=last&&pos<end;pg++{
      data,err:=rc.page(c,ents[pg-nodeBase],pg)''')
# Guard slicing after failed node proof in both branches.
edit('ents=ents[lo:hi]','if err==nil {ents=ents[lo:hi]}')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
