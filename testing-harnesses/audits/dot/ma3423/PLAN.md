# MA3423: retain the first already-owned transaction roster
DF104/105 appends the first returned segment's private transaction slice
into a new slice, copying each descriptor after it already has independent
owned storage. Try adopting that first nonempty slice and leave later
segments, ordering, identity, validation and errors unchanged. Compare
against stock and the experimental MA3412 authenticated-frame scratch
independently and together. Include a multi-segment owner/shared control
at the follow-up gate; this stage prices a matched dense physical layout.
