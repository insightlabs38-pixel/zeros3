from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:])
s=subprocess.check_output(['gofmt',str(a)],text=True).split("func TestMA3191WarmGraph")[0]
s=s.replace('\n\t"testing"', '\n\t"testing"\n\t"net/http"')
c.write_text(s+b.read_text())
