# MA3536: bounded automatic expiry abort groups, clean alternative
The exact DF104/105 patch changes automatic lifecycle expiry
only. Revalidate the captured sessions in the existing ordered
commit queue and append ordinary abort frames in groups of
up to 16. The namespace lock is dropped for durability and
state is applied only after confirmed append. Interactive abort,
format, UTC boundary and the 128-per-pass maximum are unchanged.
Cancellation takes effect between confirmed groups.

Four ordinary and three runtime race groups, Linux amd64/arm64
builds and exact forward/inverse. Signed post-reopen roster,
eight barriers for 128 expiries, canceled in-flight group,
retry and existing rollback scope tested in v1/J2. A tool reset
did not repeat normal/race; the corrected receipt-count guard
reused their exact inputs and ran only the missing builds.

Companion evidence: MA3533 actual process cuts, MA3530 signed
foreground, MA3540 equal whole-GC reclamation. Do not promote
as a general fast-store latency win or a power-loss claim.
