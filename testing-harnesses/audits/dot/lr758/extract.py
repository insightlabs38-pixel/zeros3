from pathlib import Path
import subprocess,sys
s=Path(sys.argv[1]).read_text()
p=Path(sys.argv[2])
subprocess.run(['python3','lr735/generate.py',sys.argv[1],str(p)],check=True)
a=s.index('// cdcChunker turns'); b=s.index('// =============================================================================\n// 4. Content-addressed',a)
p.write_text(p.read_text().replace('import (','import ("sync";"math/bits";',1).replace('func main()','func originalScannerMain()')+'\nvar ingestAblate struct{noChunkPool bool}\n'+s[a:b])
