from pathlib import Path
import sys,difflib
base=Path(sys.argv[1]).read_text()
a='''\tdefer resp.Body.Close()
\tbody, err := io.ReadAll(io.LimitReader(resp.Body, maxManifestBin+1))
\tif err != nil {
\t\treturn nil, fmt.Errorf("repair: reading peer manifest response: %w", err)
\t}
\tif resp.StatusCode != http.StatusOK {
\t\treturn nil, fmt.Errorf("repair: peer manifest fetch failed: status %d: %s", resp.StatusCode, body[:min(len(body), 512)])
\t}
'''
assert base.count(a)==1
b='''\tdefer resp.Body.Close()
\tif resp.StatusCode != http.StatusOK {
\t\t// Only this prefix can reach the error report. Do not allocate a
\t\t// manifest-sized buffer for an unsuccessful response.
\t\tbody, err := io.ReadAll(io.LimitReader(resp.Body, 512))
\t\tif err != nil {
\t\t\treturn nil, fmt.Errorf("repair: reading peer manifest response: %w", err)
\t\t}
\t\treturn nil, fmt.Errorf("repair: peer manifest fetch failed: status %d: %s", resp.StatusCode, body)
\t}
\tif resp.ContentLength > maxManifestBin {
\t\treturn nil, fmt.Errorf("repair: peer response for manifest %s exceeds the maximum manifest size -- rejected before publication", uuid)
\t}
\tbody, err := io.ReadAll(io.LimitReader(resp.Body, maxManifestBin+1))
\tif err != nil {
\t\treturn nil, fmt.Errorf("repair: reading peer manifest response: %w", err)
\t}
'''
s=base.replace(a,b)
Path('studies/2738/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
a=base.index('func fetchRepairManifest(');b=base.index('// repairConfig configures',a)
p=base[a:b].replace('func fetchRepairManifest(', 'func fetchRepairManifestStock2738(')
Path('studies/2738/stock_oracle_test.go').write_text('package main\nimport("context";"crypto/sha256";"encoding/hex";"fmt";"io";"net/http";"net/url";"strings";"time")\n'+p)
