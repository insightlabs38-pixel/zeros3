# MA3234: Compare frozen dates against the direct XML renderer

MA3230 saved allocations against a typed row projection, but MA3233
directly writes raw timestamps into XML without allocating date strings.
Don't add those potential gains: compare direct emission with and
without frozen canonical date ranges, using identical response headers,
row identities, escaping and byte-size hints. Reprice cold conversion
against verified warm renderer-only benefits. Flat upload pages only,
no grouped projection or new cache default.
