cd /home/user/zeros3
export DF157_SECS=6 DF157_ROUNDS=2 DF157_SEED=77 OUT=$S/lab/held.jsonl; rm -f $OUT
DF157_DIR=$S/lab DF157_FAMILY=go DF157_MODE=local $S/lab.test -test.v -test.run '^TestDF157LabReads$' | sed 's/.*go:[0-9]*: //'
for m in local domains; do
 bash testing-harnesses/deep-frontier/DF157/code/run.sh py $m "new-idle new-online pin-offline pin-copy new-check" | grep -E 'FAIL|PASS|wrong|lost'
 DF157_DIR=$S/lab DF157_FAMILY=py DF157_MODE=$m $S/lab.test -test.v -test.run '^TestDF157LabReads$' | sed 's/.*go:[0-9]*: //'
done
