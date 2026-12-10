# MA973: the exact optional ZIP composition qualifies

One stack against pristine DF64: MA969 back cap plus direct small stored guard, MA965 start prefill, MA962 STORED-only workers, MA960 derived cache charging. Original constituent patches remain available separately. Zero-fuzz hunk replay stripped only old producer stamps, regenerated one stamp, and proved byte-identical reapplication.

The scoped race suite passed 118 existing exact signed range/whole checks, plus 48 signed cache checks and native whole/verification controls. The composed cache fixture confirms accounting and equal reads at three budgets; it does not recreate MA960's larger eviction-pressure workload. DF45 producer identity, DF64 descriptor and Linux amd64/arm64 standalone builds passed. Patch SHA-256: 90eea4ed1abc9eebccbb3853e16a0340e8b3b4fe6cbfcafbb704b4e6182cb822.

No complete-root-suite run and no combined performance claim. Use only the selected changes a workload actually needs. This is a tested audit patch, not an applied production change.
