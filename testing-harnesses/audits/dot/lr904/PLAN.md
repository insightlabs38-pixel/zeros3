# LR904: Independently held release images and raw-versus-packed controls

The OpenBSD holdout does not show whether MA3320 transfers to
another publisher and filesystem. Use full [OpenWrt 25.12.6 x86/64
EFI ext4 and SquashFS release images](https://downloads.openwrt.org/releases/25.12.6/targets/x86/64/),
verified against the publisher's compressed checksums.
Compare both delivered gzip files and their full decoded raw
counterparts. Check logical bytes, real pipeline activation,
chunk digests, exact GET and ETag, and measured buffer selection.
Store padded raw bytes sparsely solely in the local fixture;
ordinary signed requests send the full bytes, not a sparse API.
Never boot or otherwise run the downloaded images.

Keep two native stock controls, 2/8 and 4/8 selectors, and do not
infer general improvement from padded output. References for the
mechanical gating and boundary distinction are in LR900/901/902.
