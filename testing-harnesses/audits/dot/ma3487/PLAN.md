# Isolate the combined receiver's verified-prefix compression gate
Use the exact stamped MA3486 engine and only the later targeted
regression witness in the combined test fixture. Compression remains
syntactically valid while its expected content digest fails. Check
the first verified decoded member stays exact, the unverified suffix
stays absent, and an authenticated good retry safely fills the suffix.
Do not rerun other phase tests or architecture builds for a separate
focused receipt. No auth/hashing code change.
