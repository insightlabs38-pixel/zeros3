# 433: Provisional native first-touch span allocation improvement

Unit433 provisional native first-touch no-complete-block direct read only at >=1024B, exact owner DF151. Archive cold unaligned 4096B allocations1.504→1.106MB per96, median CPU3.359→3.386ms; materialized .861→.461MB CPU.376→.301ms. Aligned controls mixed/noisy, 64B control untouched. Native all six DF134 unchanged tests, compiled DF45 identity and actual candidate panel ordinary/race PASS, zero-fuzz patch replay exact. Initial helper-only compile failure retained; exact additional owner blobs verified. First-touch branch records same door and miss and calls existing direct verified reader only when no complete cache block can be admitted. Await broader boundary and independent holdout444 before acceptance; no cumulative. 122 independently qualified /81 remotely published.

Exact owner DF151 base 41fabe8c60e7769a411d3dde0321347790e42840.
