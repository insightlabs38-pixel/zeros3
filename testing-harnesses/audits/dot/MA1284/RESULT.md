# MA1284: initial cache contrast not obtained

All 24 authenticated upload/range cells passed, but all 3,844
source pages stayed resident in each lane, including immediately
after the intended local eviction. Caller process storage read_bytes
was zero throughout. This does not test cold, pressure, or storage
savings. MA1287 corrects the fixture and uses measured admission.
