# MA2644: rebase destination projection without truncating recovery

Rebase only the namespace initial-destination projection
onto the compatible MA2634 guard bundle plus the separate
MA2635 read-only settlement experiment. Advertise the
optimization explicitly: a peer that lacks it still gets
full descriptors. Keep a separate projected request slice
so the original destination list never carries the flag
into post-commit ambiguity recovery.

Measure actual signed descriptor response sizes on an
existing CMake destination before commit and then after
deliberately losing the reply. Recovery must request every
ordered chunk, settle both exact versions, and issue no
point writes. This result, if qualified, is not a choice
to make the underlying conservative recovery default.

Four focused and four race groups passed in the combined
laboratory build. Initial modern destination JSON was
883 bytes vs 35,295 legacy bytes; both acknowledgement
recoveries fetched 35,325 bytes and settled both original
versions without a new point write. Four standalone
focused groups, including the original fallback fixture,
also passed without MA2635. Apply the standalone patch
only after MA2634. Regenerate source maps and producer
stamps before bundling either build for integration.
