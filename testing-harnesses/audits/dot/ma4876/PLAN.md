# MA4876: prove activation of actual compact live descriptor streaming

Review of MA4870's exact body but near-zero difference found that its
placeholder chunks were an empty non-nil slice. The wire encoder
expected a null suffix internally, then always took the compatible
fallback. Keep the old observations but do not treat them as evidence
about the streaming mechanism. Correct that internal sentinel before
streaming and explicitly count actual fast-path writes.

The exact wire response continues to be an array, never null. A large
signed live/no-closure request must increment the stream counter once
only in the candidate arm. All small and closure responses must remain on
the original handler. Compare actual normal/race body, declared length,
fresh signed transport and server+client allocation/CPU/wall with the
same two buffered known-size controls. No default or authority change.
