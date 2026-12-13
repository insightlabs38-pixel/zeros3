# LR764: single-core exact Gear reassociation beyond four bytes

DF88 still uses the qualified four-byte scanner (arithmetic
reassociation, not a new CDC). Compare wider 8/12-byte groups
formed from independent 4-byte partials. Require exact returned
uint64 state and first match with arbitrary incoming state,
then exact cuts on two release tarballs. The larger steps may
hurt branch/load scheduling and register pressure; reject if
they do not beat duplicate stock wall times on both corpora.
Single-core, preloaded scan only; no default or format change.

The 30,000 state/mask inputs and 72 archive passes matched
exactly. CMake duplicate stock 32.97/33.17 ms versus 35.80/40.10
ms (8/12 bytes); curl 10.41/10.06 versus 10.89/12.39 ms. Keep
the four-byte scanner. This establishes a negative result for
wider scalar reassociation, not for vector code or parallel SHA.
