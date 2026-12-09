#!/usr/bin/env python3
"""F25B frozen validation: families, version rules and the selection rule, committed before any of these
families is fetched or evaluated. Nothing here may change after the commit that adds it; a family that cannot be
fetched is reported as missing, never replaced.

Packages: none is named anywhere in testing-harnesses/ on audit/df-f7-f14 or research/next (checked by git grep
-w at freeze time, 2026-12-09). Ecosystems mirror the development panel: npm files, PyPI sdist, Go module,
crate source, binary wheel.
"""
VALIDATION = {
 # name: (fetcher, spec...) -- same fetchers and version rule as the dev families (fetch25.py / fetch25b.py)
 "v-alpine":   ("files", "alpinejs", ("pick", "3.", 3, 8), 4 << 10, "dist/"),           # npm, fetch25.py kind files
 "v-pako":     ("files", "pako", ("pick", "1.0.", 1, 8), 1 << 10, "dist/"),              # npm
 "v-flask":    ("pypi_files", "flask", ("2.", 1, 8), "sdist .tar.gz", 1 << 10, "tar"),     # PyPI sdist
 "v-xterm":    ("gomod_files", "golang.org/x/term", ("v0.", 2, 8), 1 << 10),             # Go module zip
 "v-serdejson": ("crate_files", "serde_json", ("1.0.", 8, 8), 1 << 10),                  # crate source
 "v-pillowbin": ("pypi_files", "pillow", ("10.", 1, 5), "cp311-cp311-manylinux*x86_64 wheel", 64 << 10, "zip"),  # binary
}
# pick(vs, prefix, k, n): stable versions with prefix, ascending semver, every k-th from the first, the last n.

RULE = """
Every validation family runs the identical pipeline as the dev panel: TestF25Lab stages ogc, deep archive policy,
ZEROS3_RECORD_GROUPS=1 (rg stores), then:
 (1) TestF25BCold on the kept store with variants none,engine and the candidate (patched selection, exposed as
     variant 'engine' of the patched binary): per family vs_engine = candidate total / engine total, where total is
     stored data payload of every cold record plus both stored dictionary streams.
 (2) The full pipeline rebuilt with the patched binary: physical bytes (pack allocation + non-pack files, plan-cache
     excluded and reported separately), verify -deep ok and every version read back exact.
A candidate is RECOMMENDED only if all hold:
 a. median vs_engine over the validation families <= 0.990 (at least 1% of cold bytes saved);
 b. no validation family has vs_engine > 1.005 (at most 0.5% lost anywhere);
 c. full-pipeline physical bytes of the patched build <= baseline in at least 4 of 6 families, and > baseline by
    at most 0.5% in any;
 d. warm 4 KiB read latency (read4k_warm_us) <= 1.20x engine in every family, cold-stage CPU <= 1.5x baseline;
 e. the patch's lifecycle (delete, gc, repack, re-tier, rebuild) and malformed/truncated-input tests pass, and the
    engine's existing pack-dictionary tests pass.
Otherwise it is reported as NOT RECOMMENDED with the failing clause, and the patch stays a measured prototype.
Dev families (d-*) were used for design; their numbers are reported separately and never count toward a-d.
"""
if __name__ == "__main__":
    import hashlib, sys
    print(hashlib.sha256(open(sys.argv[0], "rb").read()).hexdigest())
