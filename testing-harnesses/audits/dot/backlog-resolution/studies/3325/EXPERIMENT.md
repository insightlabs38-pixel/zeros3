# Exact numerical distance reference

Independent Python integer/dyadic and Fraction model on authentic Fashion-MNIST 512 source vectors (496 present) and eight held-out queries. The source pin and transform are recorded in 3319; no redistribution of images. Exact squared L2 distances for u8/f16/f32/f64 use a common binary exponent, with maximum accumulator widths 25/41/71/121 bits respectively. All 32 rankings match independent scalar binary64 order on this corpus. Controlled finite inputs distinguish underflow/overflow ties that naïve binary64 cannot; signed zero is equal. Extreme two-component unsigned or signed 64-bit integer distances need 129 bits, and fixed-length 128-bit decimal differences can need 256 bits. A fixed universal 128-bit lane is therefore insufficient.

Run exact.py with the pinned Fashion source from 3319. The recorded result is a numerical reference, not a native engine query acceptance.
