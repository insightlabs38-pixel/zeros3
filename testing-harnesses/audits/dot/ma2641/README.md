# MA2641: exercise the prepared body's signed replay contract

Follow a controlled same-host, same-path 307 in the Go
client after the first PUT body is fully received but not
published. Rewrite the original source before the repeated
body so reopening it cannot pass. Then alter one byte of
the private staged body in a separate corruption control:
ordinary signature/payload verification must refuse it
rather than publish. Check the one-version outcome and
scratch cleanup. No cross-host redirect or new transport
mandate is implied; no default has changed.

All three focused and race lanes passed. Stock and staged
each issued two PUT requests and stored exactly one version
of the original 2 MiB. The corrupted stage reached the
second PUT with the original signed headers, was refused,
and left no current object or scratch file.
