from pathlib import Path
import subprocess,sys
out=Path(sys.argv[1]);subprocess.run(['python','studies/5187/portable_smoke.py','replay5171/zeros3.go',str(out)],check=True);s=out.read_text();s=s[:s.index('func main(){')].replace('"io";','"io";"hash";"errors";');n=Path('studies/5206/native.inc').read_text();n=n[:n.index('func runRecordsSketchAppend')];main=Path('studies/5205/extension.inc').read_text();main=main[main.index('func main(){'):];main=main.replace('x,e:=encodeSuffix5205(complete[0],complete[1],1024)','var xb bytes.Buffer;e:=WriteRecordsInventorySketchSuffix(&xb,bytes.NewReader(complete[0]),bytes.NewReader(complete[1]),1024,10000);x:=xb.Bytes()').replace('y,e:=encodeSuffix5205(complete[1],complete[2],1024)','var yb bytes.Buffer;e=WriteRecordsInventorySketchSuffix(&yb,bytes.NewReader(complete[1]),bytes.NewReader(complete[2]),1024,10000);y:=yb.Bytes()')
# Keep the same exact 10 actual pairs and original source receipt, adapt reference calls to streaming API.
base='''func applySuffix5205(old,ext []byte,cap int)([]byte,error){var w bytes.Buffer;e:=AppendRecordsInventorySketchSuffix(&w,bytes.NewReader(old),bytes.NewReader(ext),cap,10000);return w.Bytes(),e}
func encodeSuffix5205(old,now []byte,cap int)([]byte,error){var w bytes.Buffer;e:=WriteRecordsInventorySketchSuffix(&w,bytes.NewReader(old),bytes.NewReader(now),cap,10000);return w.Bytes(),e}
const appendMagic5205=recordsSketchAppendMagic
type suffixHeader5205=recordsSketchAppendHeader
''';out.write_text(s+n+base+main)
