"""Convert the native cost/trace logs to a stable joined TSV."""
import csv
import json
from pathlib import Path
import sys

root = Path(sys.argv[1])
out=csv.writer(sys.stdout,dialect='excel-tab',lineterminator='\n')
out.writerow(('variant','kind','shape','budget','n','logical_body_B','logical_calls','full_output_B','resident_B','hit','join','evict','sum_ns'))
for source in sorted(root.glob('trace-*.txt')):
    name=source.stem[len('trace-'):]
    for kind in ('zip-stored','zip-deflate','exe','gofmt','gzip'):
        if name.endswith('-'+kind):
            name=name[:-(len(kind)+1)]
            break
    for line in source.read_text().splitlines():
        loc=line.find('{"')
        if loc<0:
            continue
        r=json.loads(line[loc:])
        assert r['type']=='trace', r
        assert r.get('resident_B',0)<=r['budget'],r
        out.writerow([name,r['kind'],r['shape'],r['budget'],r['n'],r['body_B'],r['calls'],r.get('decoded_B',0),r.get('resident_B',0),r.get('hits',0),r.get('joins',0),r.get('evictions',0),r['ns']])
