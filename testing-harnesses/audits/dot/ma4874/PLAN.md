# MA4874: one-stamp catalog composition, warm scratch plus cold selective decode

These independent mechanisms touch the same catalog helper signatures.
Generate both from the pinned pristine DF123/124 source, verify one
producer stamp, and publish a direct forward/inverse rather than asking
the next auditor to stack MA4846 and MA4868. This excludes MA4858's
root allocation and all show/peer JSON changes.

The warm scratch remains per scan and never supplies decoded payload
or an integrity decision. The cold selector is list-only, starts
lazily after a genuine paged miss, and always checks the current page
bytes before using an admitted decode. Preserve all warm memo, graph,
cold probe, changed-current-page negative, signed concurrent list,
point summary, focused retire-all and dual Linux checks.
