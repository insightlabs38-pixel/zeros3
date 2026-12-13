# LR751: what transfers from RubikFS to ordinary independent records?

[RubikFS, FAST 2026](https://www.usenix.org/system/files/fast26-huang.pdf)
uses content/type grouping and separately observed startup hotness
before compression of shared blocks (§§4.2–4.5). Its compression and
read results cannot be inherited by ZeroS3: our records decode
independently and any optional common context has two stored copies.
Borrow only the idea of classifying context candidates first. No
cross-record block codec, filesystem format, or hotness claim.

The pilot tests 8/32 KiB preset candidates trained on one pinned
release and evaluated on nonidentical records of another. Choose one
global context or several disjoint cohorts from extension, content
class, or parent namespace. Exclude exact payload matches to the
training release from offers. Price both dictionary copies, per-
dictionary/dict-use record overhead estimates, and cases that cannot
repay them. Track negative transfers, lookup/reconstruction equality,
and potential cold-reader dictionary bytes independently. Native
ZeroS3 representation/chunk/pack deployment validation is required
before interpreting this cross-release zlib screen as a patch.

Report two prices separately. `net` is a hindsight upper bound that
chooses contexts worth deploying on the target. `prior_net` fixes
admission first using a deterministic 25% path-separated calibration
split on the source release; it includes every context it commits
even if the target has no useful records. Both keep identical
target records excluded; no claim that the prior classifier is a
production training policy.

All 48 models decoded their candidate payloads exactly. On 64 KiB-
bounded target records at zlib level 6, the 32 KiB global-context
offer paid back about 637/702 KB out of 4.34/4.36 MB for the two curl
controls. Extension cohorts had higher raw savings, but priced
copies reversed it: about 424/613 KB net by prior admission.
CMake 4.3.5→4.3.6 retained only 18 distinct changed records;
even the global context lost 47 KB, and group variants lost more.
That is a near-deduplication negative control, not representative
CMake evidence.

Native transfer correction: this first proxy allowed records up to
64 KiB, but the actual ZeroS3 pack preset codec is restricted to
4 KiB. Native preset records use the owning pack's implicit
dictionary (no per-record digest field); our 36 B trial charge was
only sensitivity. LR752 tests eligible input first; no default or
whole-store gain is supported by this experiment.
