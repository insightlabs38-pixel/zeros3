from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) casEnsureShardDirs('); b=s.index('chunks := filepath.Join(s.root, "chunks")',a)
guard='''if !pubAblate.noDirCache {
  allReady:=true
  for _, f := range files {
   a,b:=f.sum[0],f.sum[1]
   if !s.aaReady(a)||!s.bbReady(a,b){allReady=false;break}
  }
  if allReady{return nil,nil}
 }
 '''
if '--probe' in sys.argv:
 guard='''switch ma1780Arm{
 case 2: return s.ma1779EnsureShardDirs(files)
 case 1: '''+guard+'}\n '
 s+='\nvar ma1780Arm int\n'
p.write_text(s[:b]+guard+s[b:])
