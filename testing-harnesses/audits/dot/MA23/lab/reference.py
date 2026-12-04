from pathlib import Path
s=Path('base.go.txt').read_text()
def fn(a,b):
    i=s.index(a);j=s.index('\n}',i)+2
    return s[i:j].replace(a,b,1)
parts=[fn('func buildSyncPlan','func ma23StockPlan'),fn('func encodeBulkDescriptors','func ma23StockDesc'),fn('func fetchBulkChunks','func ma23StockFetch').replace('encodeBulkDescriptors(bulkKindFetch','ma23StockDesc(bulkKindFetch')]
Path('reference_test.go').write_text('package main\nimport("bytes";"context";"encoding/hex";"fmt";"io";"net/http";"strings")\n'+'\n'.join(parts)+'\n')
