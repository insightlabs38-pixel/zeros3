# MA3382: attach to the integrated DF104/DF105 owner read-only

Closure `b82b981af56f90bbc8201e3eb055948b738b2ffa` attests tested
`5dfb69ed5c0cff51b2413b8e82ab2a0bdd9655d2`; engine
`379e2843c58b26c3a97af3799f458a923bb302ab` and 373 exact root inputs
were checked from GitHub's tree. Nine compiled inputs differ from DF103.
The integration owner's fast and authority lanes passed; no broad race or
full-root suite was reported. The audit separately targets owner tests
plus the reconciled old part-page replay, selected race cases and both
Linux builds. DF103 stamps and receipts remain pinned; qualify transfers
before recommending any prior code on the current owner.

## Independent gate result
Eleven ordinary groups, eight selected race groups and Linux amd64
and arm64 builds passed. The ordinary gate includes the exact import
cut matrix and the namespace cut/reopen checks. The existing FB10
reconciliation check verified 265 part references and completed the
16 MiB object in both modes. This is not another full-root or
authority suite; the integration owner's separate fast/authority
receipts remain authoritative for those lanes.
