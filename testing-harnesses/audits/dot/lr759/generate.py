from pathlib import Path
s=Path('lr758/stream_test.go').read_text()
a=s.index('func TestLR758File')
p=s[a:].replace('TestLR758File','TestLR759File').replace('LR758','LR759')
old='case 2:return buffered758(r,4<<20,4,1);case 3:return buffered758(r,4<<20,4,4);case 4:return buffered758(r,8<<20,4,4)'
assert old in p
p=p.replace(old,'case 2:return pipeline759(r,cdcMaxChunkSize,2);case 3:return pipeline759(r,2*cdcMaxChunkSize,2);case 4:return pipeline759(r,2*cdcMaxChunkSize,3)')
Path('lr759/tmp/pipeline_file_test.go').write_text('package main\nimport("compress/gzip";"io";"os";"runtime";"slices";"testing";"time")\n'+p)
