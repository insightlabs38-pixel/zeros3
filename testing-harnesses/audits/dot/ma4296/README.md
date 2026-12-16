# MA4296: exact-width NRC output and prediction scratch

Clean one-stamp DF110/111 candidate for the eligible windows from
MA4286. Reuse an immutable exact-width base only for identity
prediction. Reconstruct exact-width NRC residuals straight into the
caller-owned window, before the original window hash verification.
The incumbent generic residual helper and narrowed path remain intact;
no codec, wire conversion or record identity changes.

Normal/race pass distinct pinned F32, F16/BF16 edge cases, malformed
payload differential, narrow control, a real affine predictor guard,
and 44 exact signed reads per lane on each matrix as a whole. The
frozen physical records retain their original identity. Both Linux
amd64/arm64 builds and exact forward/inverse from the original owner
pass. No release default or other branch changed.

[MA4286](../ma4286/README.md) provides the separate component
measurements: equal-width OLMo used 22–26% fewer allocated bytes at
512 KiB, with mixed CPU. Narrowed Pythia was a genuine placebo.
This clean follow-up is qualification, not a second timing claim.
