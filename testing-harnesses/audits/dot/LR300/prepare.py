import hashlib,pathlib,sys
data=pathlib.Path(sys.argv[1]).read_bytes()
s=data.decode()
s=s.replace('TestLR297RealRetentionGeometry','TestLR300ExtractNativeRetentionRows')
s=s.replace('LR297_CORPUS','LR300_CORPUS')
def ch(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
ch('birth, dead int','birth, dead int\n\tshort bool')
ch('updates := 0','updates := 0\n\t\t\tpriorChanges := map[string]int{}')
ch('''					updates++
					c := newCDCChunker''','''					updates++
					short := priorChanges[f] > 0
					if i != 0 {
						priorChanges[f]++
					}
					c := newCDCChunker''')
ch('r := &lr297Row{h, bytes.Clone(p), i, 4}','r := &lr297Row{sum:h, body:bytes.Clone(p), birth:i, dead:4, short:short}')
ch('''			oracleRows := slices.Clone(rows)''','''			output := os.Getenv("LR300_ROWS")
			if output == "" {
				t.Fatal("native row export path required")
			}
			out, err := os.Create(filepath.Join(output,family.name+".tsv"))
			mustOK(t,err)
			for i,r := range rows {
				_,err=fmt.Fprintf(out, "%d\\t%x\\t%d\\t%d\\t%d\\t%t\\n", i,r.sum,len(r.body),r.birth,r.dead,r.short)
				mustOK(t,err)
			}
			mustOK(t,out.Close())
			oracleRows := slices.Clone(rows)''')
pathlib.Path(sys.argv[2]).write_text(s)
