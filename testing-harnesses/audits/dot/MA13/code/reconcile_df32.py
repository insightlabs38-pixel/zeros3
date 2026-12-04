"""Confirm reviewed and next source slices still refer to the same declarations."""
import csv,hashlib,re,subprocess,sys
old='133703d6d8a8d7c6c6eccf4218b88877ae15ab36'
new='923d85ad260e35c603cdb0a66255267dc7682605'
def source(sha):
    return subprocess.check_output(['git','-C',sys.argv[1],'show',sha+':zeros3.go']).splitlines(keepends=True)
def sha(b):
    return hashlib.sha256(b).hexdigest()
old_src,new_src=map(source,(old,new))
with open(sys.argv[2]) as f:
    items=list(csv.DictReader(f,delimiter='\t'))
print('unit\tQ1_range\tDF32_range\tQ1_hash\tDF32_hash\tclassification')
for row in items[:14]:
    a,b=map(int,(row['start_line'],row['end_line']))
    k=a+(a>68); q=b+1
    previous=b''.join(old_src[a-1:b]); current=b''.join(new_src[k-1:q])
    mode='IDENTICAL'
    if a==1:
        def normalized_prefix(inp):
            return re.sub(rb'^// +\d+ +.*\n',b'',inp.replace(b'\t"runtime/metrics"\n',b''),flags=re.M)
        assert normalized_prefix(previous)==normalized_prefix(current)
        mode='PURE_IMPORT_AND_TOC_ONLY'
    else:
        assert previous==current, row['unit']
    print(row['unit'],f'{a}:{b}',f'{k}:{q}',sha(previous),sha(current),mode,sep='\t')
