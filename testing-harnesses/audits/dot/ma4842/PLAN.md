# MA4842: independent canonical-row replay load holdout

Use all regular source paths from Go 1.27's actual source tree, UTF-8
sort, with the SHA of the key roster recorded. Map to 12 genuine stored
manifest references. The file paths, not payloads, represent the public
corpus. Test original names and a separate escape-heavy perturbation;
also check unchanged short replies. The exact baseline writer is the
bounded MA4828 arm in both controls, not an unbounded eager response.

On signed HTTP/2 with a reused transport, test single and four-request
batches with rotated duplicate controls, reference Go JSON whole-body
digest from the typed descriptor, and verify exact wire length where used.
Report process CPU separately from wall and allocation. The body format,
authentication, portable frame verification, reply sizing, and short case
must not differ except the expected known wide Content-Length. No default
inference unless matched holdouts support it.
