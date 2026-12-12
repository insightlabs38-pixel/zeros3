# MA2012: remote and backup audit portfolio on integrated DF80/DF81

Pinned DF80/DF81 source is `4074ce8cc838b1dfee37962979978d1adcefa1ea`;
baseline engine is `35aa81b3156f777d4d929b35fd3ea93998caff60`.
This combines six exact improvements whose relevant source was
unchanged by DF80 and DF81:

- MA1982 sparse-copy scratch shared per capture/restore.
- MA1987 bounded suffix for bundle verification; no tail for packs.
- MA1988 local verifier scratch, keeping the same read and EOF checks.
- MA1998 constant-time exact index recency.
- MA2007 verified header reuse during index build.
- MA2009 compact exact projection with integer payload starts.

No wire formats, producer signature sums, or recall scheduling
settings are changed. The DF79 grouped recall patch is deliberately
excluded: DF80 changed recall to concurrent stock scheduling and
must be tested directly before combining those paths.

New patched engine Git blob: `cbce7adaebe2f2d8ebf83741be5cc58e93cf72a8`. Use the script in the audit
directory rather than applying six independently stamped patches.
