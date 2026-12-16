# Do not re-stamp just because temporary work moved

MA4332's first source stamp succeeded and its test failed to
compile because the generated reference needed a missing import.
The retry produced the same stamped engine but the legacy key
includes an automatically named temporary input path, so it
rebuilt the otherwise completed stamp.

For new and not-yet-stamped stages only, stable stage-local
precursor identity binds path-independent source bytes, toolchain,
translator, pinned updater and owner. Existing guards still
validate stamped engine and log fingerprint. The smoke fixture
demonstrates exact reuse across two ephemeral source locations,
a required restamp after source changes, and a required restamp
after a corrupt receipt. It does not claim any real Go seal
was skipped yet. Legacy stage reproducibility is untouched.
