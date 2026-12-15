# MA3690: qualified request-scoped whole ZIP buffers

Clean DF106/107 patch confines optional request scratch to
whole ZIP reads spanning at least eight segments. Each
active entry owns its leased plaintext ring and input buffer
until return. Rings retained per slot are at most 128 KiB
and the original entry decoder checks remain. Partial
ranges follow the original scratch-free route.

Both native lanes matched ten signed whole or clipped
responses over an actual indexed ZIP representation and
verified that the requests used the authority reader
rather than fallback. Existing stored/learned integrity,
declared-size and concurrent first-touch tests passed.
Five ordinary and four race groups, producer attestation,
Linux amd64/arm64, and exact forward/inverse passed.
MA3668 separately measured the warm allocation tradeoff.
