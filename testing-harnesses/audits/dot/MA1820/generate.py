from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) carryLivePacksOnce(');b=s.index('func repackStore(',a)
x=s[a:b]
o='''var need []tieredChunk
	type tierBatches'''
assert x.count(o)==1
x=x.replace(o,'''// Test-only: this prototype is enabled only on the wrapper's
 // established exclusive offline raw stage path. Probe once after sealing.
 var emptyWide bool
 if ma1820Fast&&enc.privateStageFDs&&dest==nil{
  if d,e:=os.Open(filepath.Join(s.root,"chunks"));e==nil{
   names,e:=d.Readdirnames(1)
   emptyWide=len(names)==0&&e==io.EOF
   d.Close()
  }
 }
 var need []tieredChunk
	type tierBatches''')
o='''var err error
				if dest == nil {
					_, err = s.casReadH(req[i].sum, skip, h)'''
assert x.count(o)==1
x=x.replace(o,'''if emptyWide{
     var locs [4]packLoc
     elsewhere:=false
     for _,l:=range s.packSnap().appendLocs(locs[:0],req[i].sum){
      if !skip[l.pack]{elsewhere=true;break}
     }
     if !elsewhere{ma1820Skipped.Add(1);return}
    }
    var err error
				if dest == nil {
					_, err = s.casReadH(req[i].sum, skip, h)''')
s=s[:a]+x+s[b:]
s+='\nvar ma1820Fast bool\nvar ma1820Skipped atomic.Int64\n'
p.write_text(s)
