from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('// sqliteRecipe is a parsed');b=s.index('func (rc *sqliteRecipe) page(',a);r=s[a:b]
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('nodes            [][32]byte','nodes []repMember')
edit('func parseSQLiteRecipe(head []byte, nodes [][32]byte)','func parseSQLiteRecipe(head []byte, nodes []repMember)')
edit('''	nodes := make([][32]byte, 0, len(c.Rep.Members))
	for i := range c.Rep.Members {''','''	// The representation and its validated member roster are immutable.
	for i := range c.Rep.Members {''')
edit('''		nodes = append(nodes, c.Rep.Members[i].SHA)
	}
	return parseSQLiteRecipe(c.Rep.Recipe, nodes)''','''	}
	return parseSQLiteRecipe(c.Rep.Recipe, c.Rep.Members)''')
edit('c.get(rc.nodes[k])','c.get(rc.nodes[k].SHA)')
(p/'source'/'zeros3.go').write_text(s[:a]+r+s[b:])
