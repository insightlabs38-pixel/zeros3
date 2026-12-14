# MA3114 · Checked streaming of wide persisted history rows

Qualified the separate DF94-close patch on owner
dffa14043a119a0a2a1a353a9da2d2184375c3b7. For base rows at least 4 KiB,
stream both persisted states into a private root delta. Preserve all
ordered roots and representation hints, and only return the delta
after checking both complete records. Small rows and mutable overlays
retain stock behavior. No format change or unchecked shortcut.

Normal and race each passed 16 checks, including six wide and three
small exact persisted mark reports plus the existing graph damage,
representation-root and concurrent authority cases. Producer identity,
both Linux builds and exact patch reapplication passed. Candidate
engine: 7ef44338b5c6ec5a836418923b1a94b6f54b14ef. MA3106 measured a
wide-history allocation improvement, not a consistent general CPU
win. This narrower sealed patch independently proves equivalence;
it is not qualified on DF95/96 yet. Do not stack with MA3112's stamp.
