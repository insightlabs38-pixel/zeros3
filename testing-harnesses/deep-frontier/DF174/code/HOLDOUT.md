# DF174 held-out set

Listed and committed before the fetch; none of these families or files was measured before. `held.list` names the files.

- npm (Node.js, several versions of it): @babel/standalone, lodash (published 2019-2021 by other people and machines)
- Python gzip: aiohttp sdists. cargo: rustix crates. goreleaser: GitHub CLI. shell tar and gzip: ripgrep releases
- OCI layers from another builder than the development images: metrics-server
- ZIP: commons-lang3 JARs (java.util.zip), pydantic-core wheels (maturin), viper module ZIPs (Go)
- Expected to gain nothing: Serilog packages (.NET)

Measured: recipe bytes and exactness per family, replay and analysis CPU against the pin; life cycles under the archive profile with
canonical streams, pin and new, for babel, aiohttp, rustix, ghcli, lang3 and pydcore. Expectation: recipes under 0.5% of the
stream for at least eight of the eleven, no family larger than on the pin, maintenance CPU not higher.
