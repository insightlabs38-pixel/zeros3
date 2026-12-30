import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text();here=pathlib.Path(__file__).parent
old=(here/'stock.go.txt').read_text();assert s.count(old)==1
hook='''\tstarted4957 := time.Now()
'''+old+'''\tif rgShellObserve4957!=nil {
        rgShellObserve4957(g,nd,o.bases,ps,int64(len(b)),time.Since(started4957))
    }
'''
p.write_text(s.replace(old,hook)+ '\n'+(here/'candidate.go.txt').read_text()+'''
var rgShellObserve4957 func(*rgGraph,*rgNode,[]int32,[]authPiece,int64,time.Duration)
''')
