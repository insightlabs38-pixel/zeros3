# LR136 full primary sources

- [Athlur et al. OSDI 2026: Scaling the IO Wall with Declarative IO](https://www.usenix.org/system/files/osdi26-athlur.pdf),
  19 pp., SHA-256 326423e9372c850112953caf279810c1e0ef63533253a59bf4bc8951e337f252.
  §§3.3–4.4 identify time/order flexibility in maintenance scheduling.
  For ZeroS3, a checkpoint may have a deferred cost budget, but all
  acknowledged namespace state must still be available on reopen.
- [Shawger et al. NSDI 2026: XLL](https://www.usenix.org/system/files/nsdi26-shawger.pdf),
  17 pp., SHA-256 2ebf411f615a7bdf7fd5ae963678d993878636eee0abd9e5828d738a1bd525f0.
  §3.4.3 distinguishes the last persisted log entry and atomically stored
  last applied index. This experiment must check both the chosen cutoff
  and the exact final cursor; it does not transfer Raft ordering rules.
- [Simatis et al. VLDB Journal 2026: Scalable Lighting-fast Temporal Indexing](https://pbour.github.io/docs/vldbj26.pdf),
  25 pp., SHA-256 2ecc366f0792de2475cdfb0b8394781d8eb8de7690b06df91e1a05ae2245047a.
  §8 contrasts periodic in-memory index dumps with an immutable historical
  portion on disk. Usually valuable to separate the portions: replay debt
  can grow despite very few distinct dirty keys. ZeroS3's V4 publication
  still rewrites a generation, unlike the paper's incremental split.
- [Liu et al. FAST 2025: Fast, Transparent Filesystem Microkernel Recovery with Ananke](https://www.usenix.org/system/files/fast25-liu-jing.pdf),
  19 pp., SHA-256 bd6daf6f2204556ef752df5ce1073543d810a169eee77e1d7413bf6607ffc207.
  §§3–4 differentiate process and full-system crash and manipulate a
  surviving p-log to reduce application replay. A shared ZeroS3 reopen
  experiment models fresh process reconstruction, not a power cut.
- [Kim et al. FAST 2026: DOGI](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf),
  18 pp., SHA-256 923b57133f76e9233e80d23c1a656f2c159672ba6527f726c97e618bcd19fc3e.
  Uses oracle-guided data placement and garbage collection for the lifetime
  of invalidations. It inspires separating hot tails from stable state,
  not equating checkpoint file output to measured device write amplification.
