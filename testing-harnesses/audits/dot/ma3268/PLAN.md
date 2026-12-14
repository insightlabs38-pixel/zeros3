# MA3268: Clean one-run multipart mark patch on DF97/98

Gate on MA3262 on the exact DF97/98 owner. Ship the compact
multipart run as one standalone audit patch only: no test switch,
DF96 cache-policy change, Stats change or grouped expiry change.
Generate one compatible producer stamp and exact inverse.

Check real current/history/snapshot plus sorted multipart
observations (including a publicly visible empty upload), the
existing exact shared expiry/reopen fixture, the DF97/98 focused
matrix, race and both Linux architectures. MA3262's stock-vs-trial
allocation comparison is the evidence for savings; do not claim
new CLI/storage/tail measurements from the clean patch itself.
