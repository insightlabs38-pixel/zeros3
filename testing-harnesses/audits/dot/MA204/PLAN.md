# MA204: Carry-forward compatibility with closed DF45

DF45's closed implementation is 04e574d75f2e31a0f1464b2a0b60e07f5e52aa6a.
DF46 was only active at the observed tip and is not the recheck baseline.
Compare frozen DF44 and latest closed DF45 by declaration, then combine the
exact audit overlay and closed source in a scratch three-way merge.
No overlapping changed function bodies was seen, but the regenerated
closure identity guard detects indirect dependencies. The MA202 combined
source already fails that guard even though the merge is textual-clean.
Compare MA203, run the official generator only in scratch, and qualify
exact combined code. Preserve closure-only regeneration and instructions
without modifying research/next or updating the frozen DF44 patch ledger.
