# MA3319: Signed authority-only projection, compatibility experiment

MA3312 measured a large wide-manifest classification reply even
though DF99 source routing consumes only an authority bit. Prototype
a separately advertised projection on the existing signed batch
describe path. It uses the same named source lookup and authority
record checks, validates a response-kind echo and named object/
protocol, and falls back to the incumbent full describe if support
is absent or the reply is unusable. No reuse of the projected
descriptor for commits, transfers, identity comparison or chunk
validation; those re-observe the source exactly as before.

Compare actual wire bodies and requests on mixed plain/authority
sources, legacy capability and a missing echo, with identical
signed destination bytes, versions and stats. No default or
destination-identity projection in this trial.
