# Why the selected bounds preserve behavior

For rank r at precision 4, a serialized low-rank predictor contains
at least 4r(rows+cols) bytes of coefficients. The coded-length proxy
is nonnegative, as both the raw bit count and each negative log of a
probability are nonnegative. The current acceptance rule is strict
`cost < 0.97 * best`. When the coefficient term alone reaches that
threshold, no such candidate can replace it. The term increases with
the requested rank and skipping does not change the incumbent. No
bound is used to change the sampled matrix, floating values, rank
seed, prior thresholds or frame reconstruction.

Narrowing requires every F32 word to survive the precise stock
roundtrip. A failure among the first 64 words suffices for the same
refusal. Older/eager successful and late-failure cases still perform
the ordinary full native materialization. The BF16 prefix checks the
low 16 bits as before; the F16 check keeps the stock F64 roundtrip to
preserve edge and payload behavior.
