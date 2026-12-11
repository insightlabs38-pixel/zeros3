from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr492/src/lr492_online_pacing_test.go').read_text()
t=s[s.index('func lr492Corpus('):].replace('lr492Corpus','lr495Corpus').replace('LR492_INPUT','LR495_INPUT')
(p/'src/lr495_corpus_test.go').write_text('''package main
import(
 "archive/tar"
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "testing"
)
'''+t)
