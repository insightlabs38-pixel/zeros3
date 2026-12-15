# MA3355: count fully protected rows without materializing decoded entries

The page walker must still validate every matching payload.
On a published base-table row with a protected count, test
reusing historyRoots' existing full structural checks and
only counting rows. Reuse the inline UUID scratch. On any
problem, fall back to the old decoder for its exact error.
Single-key, overlay, ineligible and selected rows keep
existing validation/decoding rules.

This is the fourth MA3354 research arm. Compare exact plans
and separate the shortcut's scratch/CPU savings from the
ordered traversal. Native checks compare accepted counts
against the real decoder on an emitted payload with all
three flips per byte and all truncations. Avoid weakening the
late-error evidence contract; no patch until checked.

The two validators consume the same varint widths, dictionary
refs, size and identity fields; neither aliases the history
payload into the emitted result. The no-selection arm still
walks all bytes, including time encoding, negative-size and
trailing-byte checks. Native control now includes legacy
non-UTC encoding, inline references/identities and canonical
UUID/ETag cases as well as the actual generated payloads.
