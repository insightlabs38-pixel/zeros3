from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
i=s.index('func parseSQLiteRecipe('); j=s.index('\nfunc (rc *sqliteRecipe) pagesIn',i)
f=s[i:j]
if '\ntype ' in f: raise ValueError('unexpected definition range')
f=f.replace('func parseSQLiteRecipe(head []byte, nodes [][32]byte)', 'func parseSQLiteRecipeView(head []byte, count int)')
f=f.replace(', nodes: nodes','').replace('len(nodes)','count')
x='''type sqliteMembersView struct {
	*sqliteRecipe
	members []repMember
}

func sqliteOfMembers(c *repCall)(sqliteMembersView,error){
	for i,m:=range c.Rep.Members{
		if m.Role!=repStored{return sqliteMembersView{},repCorrupt("SQLite member %d is not a stored node",i)}
	}
	r,err:=parseSQLiteRecipeView(c.Rep.Recipe,len(c.Rep.Members))
	return sqliteMembersView{r,c.Rep.Members},err
}

func (rc sqliteMembersView) loadNode(c *repCall,k int64)([]sqliteEntry,error){
	nb,err:=c.get(rc.members[k].SHA)
	if err!=nil{return nil,err}
	return parseSQLiteNode(nb,rc.pagesIn(k))
}
'''
a=s.index('func sqliteReadRange(');b=s.index('\n// encodeSQLite',a)
r=s[a:b].replace('func sqliteReadRange(', 'func sqliteMemberViewRange(').replace('sqliteOf(c)','sqliteOfMembers(c)')
q.write_text(s[:b]+'\n'+f+x+r+s[b:])
