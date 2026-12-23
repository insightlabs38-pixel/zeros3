# Held-out set, fixed before its fetch

Families: the rows `hold` of collections.tsv, chosen from names and HEAD requests only. Wheels and jars (compressed members that may repeat),
three numeric files, three text collections that DF137 already serves, one control. Engine: the commit that adds this file.
Runs: `run.sh OUT hold "base new" FAMILIES` with LAB_DAYS=3 LAB_QUIET=60, once more with LAB_KEEP=2 where a family has four releases or more, and all
families in one store with the optimizer (LAB_OPT=1). Nothing is tuned after the first run; every object is read back and deep-verified by the lab.

Before any of it was run: Maven Central answered 429, so the two jar rows (postgresql, logback) were replaced, unseen, by closure-jar from npm.
