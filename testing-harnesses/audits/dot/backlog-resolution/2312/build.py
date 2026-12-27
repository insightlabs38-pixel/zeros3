from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();a=s.index('func bergAvroDecode(');b=s.index('\n// each gives',a)
old=s[a:b].rstrip()
before='''\t\t_, err = repZSParse(bytes.NewReader(b), &w, io.Discard, repZSOptions{repZSLimits: repZSLimits{MaxTotalDecoded: bergBlockMax}})
\t\tout = w.Bytes()'''
after='''        lim:=repZSLimits{MaxTotalDecoded:bergBlockMax}
        // Avro consumes decoded bytes, not model-coded representation units.
        // Keep ordinary parser structural/frame checks; if the cheaper explicit
        // mode encounters any error, use original admission and diagnostics.
        _,err=repZSParse(bytes.NewReader(b),&w,io.Discard,repZSOptions{repZSLimits:lim,NoSeqModel:true})
        if err!=nil{
            w.Reset()
            _,err=repZSParse(bytes.NewReader(b),&w,io.Discard,repZSOptions{repZSLimits:lim})
        }
        out=w.Bytes()'''
assert old.count(before)==1
Path(sys.argv[2]).write_text(s.replace(old,old.replace(before,after)))
Path(sys.argv[3]).write_text('package main\nimport("bytes";"compress/flate";"encoding/binary";"errors";"fmt";"hash/crc32";"io")\n'+old.replace('bergAvroDecode(', 'stockBergAvroDecode2312(',1)+'\n')
