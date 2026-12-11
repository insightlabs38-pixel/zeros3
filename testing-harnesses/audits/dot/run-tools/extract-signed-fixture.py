"""Pull exact stock fixture helpers into a standalone source panel."""
from pathlib import Path
import re,sys
root=Path(sys.argv[1]);dst=Path(sys.argv[2])
names={
 'zeros3_test.go':('PutObject','PutObjectChecked','mustOK','testHexSHA256','testHMAC','testCanonicalEncode','testPercentDecode','testCanonicalURI','testCanonicalQuery','testSigner','signOpts','signTestRequest','newTestServerAndSignerFor'),
 'zeros3_b4_test.go':('b4Body',),
 'zeros3_df56_test.go':('df56Writer',)
}
out=['package main','''import("bytes";"crypto/hmac";"crypto/sha256";"encoding/hex";"fmt";"math/rand/v2";"net/http";"sort";"strconv";"strings";"testing";"time")''']
for f,syms in names.items():
 s=(root/f).read_text()
 for sym in syms:
  m=re.search(r'^(?:func(?: \(s \*Store\))?|type) '+sym+r'\b.*?^}',s,re.M|re.S)
  assert m,sym
  out.append(m[0])
dst.write_text('\n\n'.join(out)+'\n')
