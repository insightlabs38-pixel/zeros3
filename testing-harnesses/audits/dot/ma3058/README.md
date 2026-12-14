# MA3058 · Fused reservation transfers to new multi-frame holdouts

All 12 framed geometries matched both candidates' exact bytes,
references and copy layout on actual curl and CMake release inputs.
For four or more frames, summing payload lengths during encoding
and using slices.Grow cut cumulative allocations 26–57%, all 40
multi-frame paired measurements. Exact-size make did not improve
allocation reliably enough to justify the alternative branch.

Multi-frame CPU medians improved, but even inactive one-frame
controls had substantial A/A spread, so no general speed claim.
Keep the one-frame path and existing frame policy. MA3063 is the
independent clean qualification against an exact stock encoder.
