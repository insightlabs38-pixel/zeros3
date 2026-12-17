# LR1150: version-ID ownership can flip reply-cache economics

In DF121's no-write success path, the returned ID is
`cur.manifestUUID` from the existing destination entry, not a fresh
allocation. A typed outcome can alias a string that would stay live
without the reply. By contrast its wire copy must own these bytes.
Availability and lifetime of that backing string differ between an
already-resident namespace entry and a newly decoded or published one.

[MA4690](../ma4690/README.md) proves savings when the typed entries
own their own version-ID strings. It is not evidence for a width-only
rule on a warm namespace. In the 512-result, 36-byte-ID model, the
typed shared-ID shape drops from 63,568 to 45,136 modeled bytes,
against 47,170 wire bytes for done and 55,874 for unchanged. This is
geometry before Go size classes. [MA4704](../ma4704/PLAN.md) measures
incremental native heap with the preexisting ID bank live in both arms.

After that control, one alternative is to cache wire only when its
actual allocated capacity fits a conservative bound based on the
reply's exclusively owned outcome array and eligible error buffers.
Do not include version strings in this bound without ownership
evidence. Such a choice should retain signed wire parity and leave
run admission, restart durability and expiration unchanged.

[MA4710](../ma4710/PLAN.md) stages this bound with one page of
headroom and separates initial serialization from the retained form.
