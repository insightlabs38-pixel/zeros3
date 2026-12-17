# MA4880: one clean compact current-describe producer

From the pinned DF123/124 owner, use the same verified serving view as
HeadObject but avoid materializing chunk strings only on current
non-closure v1 descriptions of at least 1,024 references. Preserve the
stock path on retained, snapshot, closure, small, refused and native batch
responses. The two callers explicitly select their mode.
Exact typed JSON header, signed HTTP/1 and HTTP/2 bytes, client limit,
bounded server writes and behavior after partial writes. No format,
authority, negotiation, or S3 changes. MA4866 is a separate optional
size-only alternative, not a prerequisite. Do not qualify this stage
before MA4878 contention results have been interpreted.
