#!/usr/bin/env bash
# Interleaved A/B of two compiled test binaries (DF57 script, reused unchanged by DF58).
#   ab.sh INCUMBENT.test CANDIDATE.test ROUNDS 'BENCH_REGEX' [BENCHTIME]
# Each round runs A then B (order alternates per round) with -count 1, so host
# drift lands on both arms. Output: raw benchmark lines tagged arm=A|B, then
# per-benchmark medians and B/A ratios (benchstat-free, standard tools only).
set -euo pipefail
A=$1 B=$2 N=$3 RE=$4 T=${5:-1s}
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
out=$(mktemp)
for i in $(seq 1 "$N"); do
  if (( i % 2 )); then order="A B"; else order="B A"; fi
  for arm in $order; do
    bin=$A; [[ $arm == B ]] && bin=$B
    "$bin" -test.run '^$' -test.bench "$RE" -test.benchmem -test.benchtime "$T" -test.count 1 2>/dev/null |
      awk -v arm=$arm '/^Benchmark/{print "arm=" arm, $0}' | tee -a "$out"
  done
done
echo "# medians (ns/op, B/op, allocs/op) and B/A"
awk '{name=$2; sub(/-[0-9]+$/,"",name); arm=$1;
      for(i=3;i<=NF;i++){ if($i=="ns/op")ns=$(i-1); if($i=="B/op")bb=$(i-1); if($i=="allocs/op")al=$(i-1)}
      k=name SUBSEP arm; n[k]++; NS[k,n[k]]=ns; BB[k]=bb; AL[k]=al; names[name]=1}
  function med(k,  m,i,j,t,a){m=n[k]; for(i=1;i<=m;i++)a[i]=NS[k,i];
      for(i=1;i<=m;i++)for(j=i+1;j<=m;j++)if(a[j]<a[i]){t=a[i];a[i]=a[j];a[j]=t}
      return (m%2)?a[(m+1)/2]:(a[m/2]+a[m/2+1])/2}
  END{for(nm in names){ka=nm SUBSEP "arm=A"; kb=nm SUBSEP "arm=B"; if(!(ka in n)||!(kb in n))continue;
      ma=med(ka); mb=med(kb); printf "%-40s A %12.0f B %12.0f  B/A %.3f  B/op %s->%s  allocs %s->%s  n=%d\n", nm, ma, mb, mb/ma, BB[ka], BB[kb], AL[ka], AL[kb], n[ka]}}' "$out" | sort
rm -f "$out"
