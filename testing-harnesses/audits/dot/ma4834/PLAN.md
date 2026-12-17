# MA4834: price an exact length on bounded signed snapshot responses

Both test arms use the already-qualified bounded JSON writer
form from the same pristine DF123/124 owner, without stacking a
producer stamp. Check whether computing the exact response
length before writing avoids client body-buffer doubling and
concatenation, without retaining an extra serialized copy.
Use verified canonical quoted-string lengths for arbitrary
strings and the same decimal size handling as the emitter.

Only test exact length on the wide bounded path. Require real
signed wide/empty/short replies in legacy/paged layout, exact
known vs unknown length as planned, identical body framing at
the application layer and existing early reader close/TLS
controls, normal and race. Measure combined process allocation,
not independent client RSS or wire durability. Wider header
semantics/default decision requires evidence, not just arithmetic.
