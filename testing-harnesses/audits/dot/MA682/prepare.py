from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('// get returns an entry\'s payload, or nil.')
b=s.index('// rgPlanCacheOpen',a)
q=s[a:b]
old='''\tf, err := os.Open(p)
\tif err != nil {
\t\treturn nil
\t}
\tb, err := io.ReadAll(io.LimitReader(f, rgPlanCacheEntry+1))
\tf.Close()
'''
assert q.count(old)==1
q=q.replace(old,'''\tvar b []byte
    var err error
    if testPlanEntry682!=nil {
       b,err=testPlanEntry682(p)
       if os.IsNotExist(err){return nil}
    } else {
       f,openErr:=os.Open(p)
       if openErr!=nil{return nil}
       b,err=io.ReadAll(io.LimitReader(f,rgPlanCacheEntry+1))
       f.Close()
    }
''')
Path(argv[2]).write_text(s[:a]+'var testPlanEntry682 func(string)([]byte,error)\n\n'+q+s[b:])
