# MA1472: qualify bounded scratch for cold preset verification

The standalone patch uses reusable layout scratch only for the normal cold preset lookup. It still reads and validates the same complete native index, including checksums, record bounds/layout and exact duplicate checks, then verifies the dictionary through the original copy resolver. Ordinary lookup fallback for other codecs is untouched. At most two workspaces are retained, each reusing decoded rows up to 4,096 entries and releasing the prior reader reference.

The two real preset fixtures returned exactly the same bytes as the ordinary dictionary loader. Across normal and race runs, 200 signed GETs replayed correctly with concurrent readers and deliberately cold dictionary batches. Five focused tests passed in each mode; source stamp and existing producer keys verified, zero-fuzz reconstruction matched, and Linux amd64 and arm64 built. No cache-admission or single-flight behavior changed.

[MA1470](../MA1470/RESULT.md) measured 71–92% fewer allocated bytes per forced cold GET with identical source reads. This patch reduces allocation, not the necessary index bytes. [Patch](preset-cold-index-scratch-df7172.patch) · [Native tests](focused.log) · [Race tests](race.log)
