# interleaved A/B read runs: round 1 in list order, round 2 reversed (store copies, page cache dropped per class)
export DF109_CLASSES=r4k,r64k,r1m,edge,whole DF109_MAXOPS=48 DF109_PASSES=cold,warm DF109_DROP=1
L="ho.arc.b:b ho.exearc.e:f dev.arc.b:b dev.exearc.e:f"
R=$(echo $L | tr ' ' '\n' | tac | tr '\n' ' ')
for x in $L; do ./read.sh ${x%%:*} ${x##*:} ${x%%:*}.f1; done
for x in $R; do ./read.sh ${x%%:*} ${x##*:} ${x%%:*}.f2; done
echo RDONE > reads2.done
