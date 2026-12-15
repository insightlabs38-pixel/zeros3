#!/bin/bash
# plan2.sh: held-out builds (A baseline, B candidate; strong policy; o,g,k) then reads interleaved A B L L B A
# (L only for ZIP families: candidate reader on baseline stores = learned offsets)
cd /home/user/df107
for fam in h-tgz h-sdist h-zst h-jar h-wheel; do for a in a b; do ./build.sh $fam strong ogk $a > /dev/null; done
  printf "%s a=%s b=%s\n" $fam $(du -sB1 --exclude=plan-cache stores/$fam.a | cut -f1) $(du -sB1 --exclude=plan-cache stores/$fam.b | cut -f1); done
export DF107_PASSES=cold,warm,fresh DF107_MAXOPS=48 DF107_SEED=20707
for fam in h-tgz h-sdist h-zst h-jar h-wheel; do
  case $fam in h-wheel) export DF107_CLASSES=r4k,r1m,near,whole,conc4 DF107_MAXSEC=30; arms="A B L L B A";;
    h-jar) export DF107_CLASSES=r1,r4k,r64k,r1m,edge,rep,near,seq,whole,conc4 DF107_MAXSEC=30; arms="A B L L B A";;
    *) export DF107_CLASSES=r1,r4k,r64k,r1m,edge,rep,near,seq,whole,conc4 DF107_MAXSEC=30; arms="A B B A";; esac
  for arm in $arms; do
    case $arm in A) st=$fam.a; bin=a;; B) st=$fam.b; bin=b;; L) st=$fam.a; bin=b;; esac
    n=$(ls raw/reads/$fam.$arm.r*.txt 2>/dev/null | wc -l); n=$((n+1))
    ./read.sh $st $bin $fam.$arm.r$n
    echo "$(date -u +%T) $fam $arm r$n done"
  done
done
