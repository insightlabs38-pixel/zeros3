# MA2809: exact batch scratch does not pass the pack publication gate

Exact owner, byte-identical owner placebo and independent scratch
candidate on copies of the real persisted archive locator.
Publish fresh packs with 0%, ~30% and 100% already-present
chunk IDs. The new pack and entire on-disk encoding matched
within all 54 trials. Post-reopen checks verified 13,824 physical
payload references and 648 signed reads; first triplets also
deep-verified. Source locator/pack inputs unchanged.

At 100% existing records, scratch removed ~194 KB of temporary
publication allocation (13.2%); near 30% it removed ~54 KB (4.5%).
The all-new shape saved nothing and failed the CPU gate: 1.507×
in six losses versus placebo 1.126×. Existing-record timing was
mixed relative to placebo despite the allocation savings.
Do not promote the broad batching change from MA2807.

A narrower experiment can leave the full point/multi-row scanner
unchanged and reuse scratch only after repeated singleton fingerprint
spans are encountered. It must retest the actual all-new publication
control, not just lookup timing on already-present data.
