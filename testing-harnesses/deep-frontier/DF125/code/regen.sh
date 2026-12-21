#!/bin/bash
# regen.sh: Source/Test map line numbers from the section text of the last committed (valid) maps, then the producer digest.
set -e; cd /home/user/zeros3
python3 - <<'P'
import re,subprocess
bar=re.compile(r'^//\s*=+\s*$'); row=re.compile(r'^(//\s+)(\d+)(\s+\S.*)$')
for fn in ('zeros3.go','zeros3_test.go'):
    old=subprocess.run(['git','show','HEAD:'+fn],capture_output=True,text=True,check=True).stdout.split('\n')
    new=open(fn).read().split('\n')
    s=next(i for i,l in enumerate(new) if re.match(r'^//\s*(Source|Test) map\s*$',l)); at=0; n=0
    os_=next(i for i,l in enumerate(old) if re.match(r'^//\s*(Source|Test) map\s*$',l))
    olds={}
    for l in old[os_+1:os_+400]:
        m=row.match(l)
        if m: olds[m[3].strip()]=int(m[2])
        elif bar.match(l) and olds: break
    i=s+1
    while not (bar.match(new[i]) and n):
        m=row.match(new[i])
        if m:
            text=old[olds[m[3].strip()]-1]
            j=next(k for k in range(at,len(new)) if new[k]==text and k>i-400 and (n==0 or bar.match(new[k-1])))
            at=j+1; num=str(j+1).rjust(len(m[2])) ; new[i]=m[1][:len(m[1])+len(m[2])-len(num)]+num+m[3]; n+=1
        i+=1
    open(fn,'w').write('\n'.join(new)); print(fn,n)
P
gofmt -l zeros3.go zeros3_test.go
(cd testing-harnesses && go run ./harness/toc_check -file ../zeros3.go | tail -3 && go run ./harness/toc_check -file ../zeros3_test.go | tail -1)
ZEROS3_PRODUCER_UPDATE=1 go test -count=1 -run '^TestDF45ProducerIdentity$' . >/dev/null
go test -count=1 -run '^TestDF45ProducerIdentity$' .
