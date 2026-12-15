# MA3810: qualified structural delta base range adapter

Standalone patch and inverse at the untouched DF108/109 owner. CAR
uses the bounded native range reader. Concat uses its flat reader only
for overlaps exclusively with stored members, never the optional tree
dispatcher. Whole/unsupported fallback, declared representations,
producer rules, and on-wire bytes remain intact.

Three ordinary and two race groups passed, including exact native
CARv1/CARv2/TAR signed descendants, direct whole reads and clipped/end
EOF. Both Linux builds, exact forward/inverse, and rebuilt producer
identity passed. The first unstamped run is retained as a rejected
gate, not a successful qualification. [MA3784](../ma3784/README.md)
contains the measured selective-case price; MA3814 separately checks
near-whole and existing decoded-residency tradeoffs.

**Selection hold:** [MA3814](../ma3814/README.md) proved that unguarded
dense TAR and already decoded bases can be worse. Keep this standalone
possibility out of default integration pending MA3844's narrower controls.
