from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('MA694','MA696')
s=s.replace('"sync/atomic"','"sync/atomic"\n"sync"')
s=s.replace('var superseded []string','var superseded []string\n var trace []string\n var traceLock sync.Mutex\n phase:="pre-scope"')
s=s.replace('if active[filepath.Base(p)] {\n\t\t\t\treturn read(p)\n\t\t\t}\n\t\t\treturn os.ReadFile(p)', '''key:=filepath.Base(p)
  var b []byte;var er error
  packed:= active[key]
  if packed {b,er=read(p)}else{b,er=os.ReadFile(p)}
  if er==nil {
   traceLock.Lock()
   trace=append(trace,fmt.Sprintf("%s\\t%s\\t%t",phase,key,packed))
   traceLock.Unlock()
  }
  return b,er''')
s=s.replace('k := filepath.Base(p)\n\t\t\tif active[k] {','''k := filepath.Base(p)
   if active[k] {
    target:=filepath.Join(out,"superseded")
    mustOK(t,os.MkdirAll(target,0700))
    b,e:=os.ReadFile(p);mustOK(t,e)
    mustOK(t,os.WriteFile(filepath.Join(target,k),b,0600))''')
s=s.replace('newPlan, e := s.AuthorityOptimize(t.Context(), pol)','phase="post-prune"\n newPlan, e := s.AuthorityOptimize(t.Context(), pol)')
s=s.replace('warm, e := s.AuthorityOptimize(t.Context(), pol)','phase="warm"\n warm, e := s.AuthorityOptimize(t.Context(), pol)')
s=s.replace('after, e := os.ReadDir(cacheRoot)','if !loose {mustOK(t,os.WriteFile(filepath.Join(out,"trace.tsv"),[]byte(strings.Join(trace,"\\n")+"\\n"),0600))}\n after, e := os.ReadDir(cacheRoot)')
assert 'trace=append' in s and 'filepath.Join(out,"superseded")' in s
Path(argv[2]).write_text(s)
