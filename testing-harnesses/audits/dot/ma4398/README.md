# MA4398: genuine remote geometry, zero-usage diagnostic only
Twenty genuinely offloaded packs, five loopback S3 bundles, verified offload
bytes and ten signed survivor GETs after reopen. The liveness harness used
the legacy hex accessor from an unmaterialized binary result; it therefore
priced zero live chunk bytes. Preserve this only as a bound-at-zero-usage
control. MA4402 uses the actual production binary liveness tally and must
separately establish youngest-bundle choice. Do not quote MA4398 as an
all-live or pruned-live measurement.
