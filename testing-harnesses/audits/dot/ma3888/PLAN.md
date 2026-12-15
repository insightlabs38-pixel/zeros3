# MA3888: standalone CAR output append, no index borrow
MA3868 observed fewer allocated bytes and calls when the CID is
appended to the existing output buffer, both v1 and v2. Select only
that simple change for a clean trial. Keep the index parser, sort,
memo and unowned output unchanged; skip digest-borrow complexity
after the timing split across codecs. Retest instrumented ordinary
and signed real archives, the existing production identity, race,
both Linux builds and exact inverse.
