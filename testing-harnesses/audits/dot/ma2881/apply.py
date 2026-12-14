from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func locRunFenceWorth(')
b=s.index('{',a)+1
s=s[:b]+'\n\tif !ma2881Enabled.Load(){return false}\n'+s[b:]
s=s[:a]+'var ma2881Enabled atomic.Bool\n\n'+s[a:]
Path(sys.argv[2]).write_text(s)
