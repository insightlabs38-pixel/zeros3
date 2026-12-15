# MA3413: verify an optional complete bulk negotiation portfolio

Combine only MA3403's qualified client-side changes and MA3408's
qualified server-side changes. Keep the individual artifacts
available; this bundle replaces them and does not stack again.
Exercise signed mixes and wire identity on both sides and
partial upload/retry accounting, not timing extrapolation.
Eight normal and seven runtime race groups plus static producer
check, inverse and both Linux builds. No new knobs or format.

## Verified DF104/105 bundle
Eight ordinary and seven runtime race groups passed. Both ends
matched exact binary frames and signed empty, cold and capped
responses. Existing directory-sync and interrupted replication
fall-back accounting passed. Both Linux cross-builds, static
producer check and exact forward/inverse passed. Use this
bundle instead of stacking MA3403 and MA3408, or take either
standalone. No format, acknowledgment or WAN-latency change
is claimed.
