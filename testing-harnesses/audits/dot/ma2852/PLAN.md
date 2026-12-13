# MA2852: amortization when active segment descriptors are replaced

A stable inventory lets the signature column pay for itself, but
sealing an active segment can replace its descriptor and correctly
invalidate the column. Compare eager build, build only on closed
publication, and a short closed-publication demand guard against stock.

Use shaped native pack states with the same replacement lifetime as
the real sealer, and measure both cold-column builds and total CPU/
allocation. Test stable burst, frequent replacements, active-only,
and large mixed inventory. Verify exact duplicate decisions after
every sequence. No actual filesystem seal, latency claim, or default.
