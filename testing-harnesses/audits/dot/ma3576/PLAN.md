# Independent straight-line packed scratch for multipart reads
Unlike parallel assembly slots, multipartReader fetches only
after its current chunk has been fully copied to callers.
The prefix worker hashes each verified chunk synchronously
and never publishes its backing slice. Reuse packHandles
scratch independently in those paths and price their effects
separately. Keep all existing digest, length, prefix-state,
part replacement, CAS retirement and publication logic.
Validate exact public-body assembly later only if method
results justify a clean production candidate.
