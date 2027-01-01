from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func pqFlatChunk(');b=s.index('\n// ---- files of position deletes',a);old=s[a:b];x=old
def rep(a,b):
 global x
 assert x.count(a)==1,(a[:100],x.count(a));x=x.replace(a,b)
rep('var out []byte','var out []byte\n\tcodec := int64(repPQCodecNone)')
rep('flush := func() {','flush := func(last bool) {')
rep('body = append(body, vals...)\n\t\th := &tcFields{}','''body = append(body, vals...)
        payload := body
        // Only select a compressed codec when the complete output is one
        // page; later pages cannot force a mistaken chunk-wide choice.
        if last && len(out)==0 && len(body)>=1024 {
            packed:=repSNEncodeFragments(body,repSNEncodeRef)
            if len(body)-len(packed)>=max(32,len(body)/20) {
                codec=int64(repPQCodecSnappy)
                payload=packed
            }
        }
        h := &tcFields{}''')
rep('h.set(3, tcI32, int64(len(body)))','h.set(3, tcI32, int64(len(payload)))')
rep('out = append(append(out, head...), body...)','out = append(append(out, head...), payload...)')
rep('\t\t\tflush()\n\t\t\tbools = 0','\t\t\tflush(row == c.rows-1)\n\t\t\tbools = 0')
rep('\tflush()\n\tm := &tcFields{}','\tflush(true)\n\tm := &tcFields{}')
rep('m.set(4, tcI32, int64(repPQCodecNone))','m.set(4, tcI32, codec)')
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
Path('studies/5055/stock_oracle_test.go').write_text('package main\nimport ("encoding/binary";"math/bits")\n'+old.replace('func pqFlatChunk(','func pqFlatChunkStock5055(',1)+'\n')
