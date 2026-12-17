# MA4882: v3 batch describe, separate response copies

From pristine DF123/124. Compare signed v3 describe controls where every
outer reply already declares explicit length. Separate the owned JSON
handoff in the inner capture from serialized outer envelope materialization.
The capture may adopt only a fresh json.Marshal result and only if its
existing byte-limit and empty-buffer conditions hold. After all items fit
the existing budget, compare exact outer JSON from captured trusted typed
results. No change to request validation, application ordering, response
budget, stored representation or other command routes for production.

Use real ext4 object fixtures with escaped metadata, ordinary small and
wide descriptor mixes, two independently rotated controls, mixed hit/miss
statuses, signed HTTP/2 exact bytes, disjoint and shared digests, early close
and next request, production-size exactly accepted/refused batches. First
prototype only. Stock v3 parser and retry/fallback must stay intact.
