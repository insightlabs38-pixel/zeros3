# MA4860: price already-known length on a larger real peer descriptor

MA4854's two 70 kB replies showed allocation savings, with timing and
race allocation mixed. Carry no change to negotiation. Hold out a
512 MiB logical object ingested through the actual streaming CDC path
from one reusable 256 KiB repeat block, so the fixture does not require
a large in-memory request or a large physical store. Also test a 2 MiB
object as a small descriptor control.

Use real signed HTTP/2 on the same transport with five rotated duplicate
controls. Require exact returned object size, chunk reference counts,
body bytes, and the expected exact length only for the large JSON.
Compare CPU, wall, and combined allocation separately. Response bounds
remain unchanged. Only consider a narrow persisted-object describe
patch if the larger evidence survives both ordinary and race tests.
