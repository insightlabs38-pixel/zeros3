# MA3467: immutable fixture and full active recovery hash check
The native gate regenerated its checked-in test fixture before Go
formatting, changing the local bytes but not the formatted test the
compiler saw. The original check found exactly that one mismatch.
Restored the exact published formatting and verified it equals the
running gate's compiler input. Future gates use the already
generated, published fixture; the generator is retained for
reproduction. No runtime tests were repeated for this cleanup.

The resulting active-profile local check matched all 725 file
hashes. No downloads, rehydration or compilation were needed.
