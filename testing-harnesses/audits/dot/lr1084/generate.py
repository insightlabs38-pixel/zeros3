from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
s=s.replace("widths=[128,512]","widths=[512]").replace("for k in (2,3,4,5,6,8,12,16,24,32):","for k in (0,1,4,5,6,8,16,32,512):")
s=s.replace("all_rows=8192","all_rows=int(os.environ.get('LR1084_ROWS','8192'))")
s=s.replace("vx.io.write(table,str(p))","if os.environ.get('LR1084_COMPACT'): vx.io.VortexWriteOptions.compact().write(table,str(p))\n    else: vx.io.write(table,str(p))")
b.write_text(s)
