# MA3437: actual import process cuts on the sealed owner-redo preflight
Run the existing 11 DF105 publication-process terminations, both normal
and race, on the exact stamped MA3433 binary source. This is separate
from its synthetic first-read oracle and historical byte-image recovery
tests. Reconstruct and verify the stamped source from the durable patch
if the cloud snapshot loses the stage checkout. Do not rerun MA3433's
completed gate and do not touch an owner branch.
