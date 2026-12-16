# MA4156: distinguish cold backing reads from warm verified-cache hits

MA4136 stopped exact ordinary replay on nine zero-read scopes. It
disabled the authority decoded-object cache but not the separate
default 32 MiB verified chunk cache; earlier ranges can populate it.
This is an invalid mixed-temperature measurement, not a detected
engine read failure. Preserve the refusal log. Run the same owned
actual stores with verified chunk cache explicitly zero versus 32 MiB,
and the other two caches zero in both arms. Warm mode retains the
recorded fixed request order and can report zero backing bytes only
when the verified cache counters prove actual hits. Cold mode must
observe a physical application read every measured request class.
Require exact signed current and verified historical bytes in normal
and race. No disk-device or latency claim. Storage evidence MA4106
is unaffected by this measurement correction.
