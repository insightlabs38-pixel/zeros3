# MA1217: price raw read-index workspace and exact output separately

The raw read-index path still grows a per-pack record scratch and
joins independently-grown header and digest slices. Peel the two
knobs apart: use the true maximum eligible raw record size, and
pre-plan the exact bounded output only for packs with no restartable
table rows. Both keep full record and pack SHA proofs and exact
persistent bytes. Use three official archives with real unequal CDC
records, and DEFLATE/LZRC controls. Charge retained scratch separately;
no format change.
