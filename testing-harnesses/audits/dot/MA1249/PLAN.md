# MA1249: contrast source passes with lease size for single PUT

MA1246 established the reader-backed single-PUT memory option. Compare
three positive signed paths on the same native packs: stock offload
sequence (hash file, load the buffered PUT, hash the part internally),
reader-backed with a known proof (hash file, reread for send), and one
read into an owned exact slice whose digest names and verifies the
upload. The third arm uses the existing signed HTTP attempt with the
digest of those exact buffered bytes, and changes no source descriptor
lifetime. Price source passes, process allocation and full
preparation-plus-upload time separately. Test-only choices, no
production or retry-policy change.
