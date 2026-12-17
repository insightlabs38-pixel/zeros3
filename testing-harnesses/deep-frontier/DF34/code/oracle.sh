W=/tmp/claude-0/-home-user-zeros3/ba8d7770-6857-5228-a317-f073d647a05c/scratchpad/w
for s in dev holdout holdout2; do for v in base n9; do
  rm -rf $W/stores/o; cp -a $W/stores/$s $W/stores/o
  e=""; [ $v = base ] && e="DF34_NOROOT=1"
  env $e DF34_ORACLE_LIMIT=65536 DF34_STORE=$W/stores/o DF34_OUT=$W/raw/oracle.jsonl DF34_LABEL=$s:$v $W/bin/o.test -test.run '^TestDF34Oracle$' -test.timeout 0 2>&1 | tail -2
done; done; rm -rf $W/stores/o; echo DONE
