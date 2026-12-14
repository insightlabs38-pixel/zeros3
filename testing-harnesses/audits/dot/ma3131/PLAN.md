# MA3131 · Applied check of the DF95 joint-placement tail cost

Prove the arithmetic with MA3130 first. Then run the actual optimizer
and finalizer on two pinned upstream release histories, using the
stock and corrected objective with the same incumbent packing pass,
flags and inputs. Test true decompressed tar bodies; compare modeled
retained cost/writes, actual ext4 pack/whole-store allocation, actual
bytes rewritten, choices and output hashes. Compare each reopened
object whole plus four ranges. Count a model correction separately
from a better layout: unchanged choices are a legitimate null result.

Skip full-root reruns. Leave the opt-in policy unchanged; apply no
change to any repo-owned store or branch. This is not a timing trial.

Price each selected plan both ways using independent copies of its
forecast cache, without changing the chosen plan. This separates
correcting the cost of identical choices from changing the choices.
Count loose-chunk blocks separately from sealed-pack blocks and
avoid treating full-store allocation (which includes unrelated metadata)
as an exact oracle for the component-only model.

Hash the emitted publication decisions and post-apply record/piece shapes separately, rather than inferring identical choices from aggregate option counts.
