# Reproduce MA21

    curl -fL https://go.dev/dl/go1.25.1.src.tar.gz -o go-1.tar.gz
    bash lab/reproduce.sh /path/to/zeros3 /path/to/go1.27.0/bin/go /tmp/ma21 /path/to/go-1.tar.gz

The repository must contain the pinned DF32 commit, which is not the audit branch root. Linux amd64, Bash, Python 3, Go 1.27.0. The Go archive is hashed; the native pipeline test reads only the first 8 MiB of its expanded bytes. All remote, HTTP and cache work uses temporary local fixtures. The script creates one detached scratch worktree and leaves it intact for inspection. Disk occupation depends mostly on the Go build cache.

Individual patches are based on the exact source; apply one at a time or use patches/selected.stack.patch to combine the selected set. None touches the production branch. Check exact hashes with sha256sum -c patches.sha256. The first full baseline invocation missed its input source file for one native test; the complete corrected baseline passed with source available. Source-derived inputs in the native wire-selection test are not used for byte-for-byte A/B claims; direct framing and response equivalence use fixed arguments.

Qualification is focused, not the entire repo suite. Alternative raw runs (including deliberately rejected interpretations and the pre-revision stack) remain for attribution. The portable lab includes every generator and fixture; a source-only build has no auxiliary dependencies.
