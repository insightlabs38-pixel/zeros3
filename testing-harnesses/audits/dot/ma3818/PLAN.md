# MA3818: stream verified Git root payload into its identity hash
MA3790 counts 16.07 MB of fully inflated roots on the no-delta pack;
the ordinary REF pack has only 135 KB in structurally leaf roots.
Do not skip any parse/Resolve inflate or verification. For a root
that has no OFS dependents and no remaining unresolved REF lookup,
stream the still-verified InflateTo directly into the canonical object
hash. Keep the materializing path whenever a descendant might need the
payload. Exact progress, duplicate checks, inflated accounting, IDs,
types, and packed bytes are required. Price REF, OFS, and no-delta real
Git packs against the stock resolver. Preserve read/write behavior and
do not claim a wire or persistent change.
