# Separate native batch envelope question

The signed v3 describe dispatcher calls the v1 typed encoder through a
nativeBatchWriter capture. Each typed response is copied to a
json.RawMessage, then the completed envelope is marshaled again. Keep this
out of MA4880: its real HTTP writer should not affect the capture caller.

Baseline profile four arms: stock (chunked); same bytes buffered with a
known length; fixed-size envelope header and per-item JSON emit after the
entire established batch budget is checked; pre-sized captured item body
without changing outer serialization. This separates framing from
allocation lifetime, and does not start a reply before a size refusal.

Before a composed producer, prove exact v3 response bytes against stock:
empty/small/dense requests, mixed missing/retained objects, deeply escaped
metadata, signed body errors, 413 window split accounting, legal response
ordering. Check the linked transactional resume path and older-v1 fallback.
Native emission only accepts bodies known to come from the internal v1
typed encoder; do not stream arbitrary unnormalized RawMessage values
as though the existing json.Marshal preserved them byte for byte.
