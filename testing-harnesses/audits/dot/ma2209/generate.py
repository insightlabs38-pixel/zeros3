from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// put stores page idx');z=s.index('// drop clears page',a)
q=s[a:z]
old='buf := make([]byte, len(data)+8)'
assert q.count(old)==1
q=q.replace(old,'''var buf []byte
 if len(data) <= remoteDiskScratchBytes {
  var scratch *[remoteDiskScratchBytes+8]byte
  select {
  case scratch = <-remoteDiskScratch:
  default:
   scratch = new([remoteDiskScratchBytes+8]byte)
  }
  defer func() {
   select {
   case remoteDiskScratch <- scratch:
   default:
   }
  }()
  buf = scratch[:len(data)+8]
 } else {
  buf = make([]byte, len(data)+8)
 }''')
extra='''// Remote cache page writes are synchronous. Reuse their framing scratch
// without retaining more than four idle buffers; a burst never waits here.
const remoteDiskScratchBytes = 16 << 10
var remoteDiskScratch = make(chan *[remoteDiskScratchBytes+8]byte, 4)

'''
p.write_text(s[:a]+extra+q+s[z:])
