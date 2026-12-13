# MA2626: conditional directory retry against publication sequence

A restore can republish precisely the observed manifest and
ETag, but under a later sequence. Add a signed native capability
and sequence field, and check that sequence at the journal
commit boundary for batch and related retries. A peer that can
only compare the manifest ID is not trusted to replay an
ambiguous existing-object write; non-ambiguous legacy behavior
and the exact-result descriptor remain usable. Do not change
ordinary S3 headers, stored format, or already validated same-ETag
paths. Require the lost-reply/restore holdout, old-peer ambiguity,
changed-source fallback and native race receipts.

The native sequence is decimal on the wire so clients do not
round uint64 values. It is meaningful only for the same store
and authenticated key. Before enabling the wire field in a
multi-tenant deployment, consider exposing an opaque store-
scoped publication token instead of a global ordinal. Existing-
object sequence checks do not fence an initially absent key;
that recovery behavior is a separate MA2630 holdout.

Eleven focused and seven race groups passed against the
sealed MA2615 base. In the same signed red/green restore
fixture (MA2625), sequence 5 stayed current instead of
being replaced by retry sequence 6, and the unchanged
neighbor remained exact. The older manifest-ID-only peer
and prior no-capability controls both stayed conservative.
This is an existing-key publication safeguard, not
an exactly-once receipt for initially missing keys.
