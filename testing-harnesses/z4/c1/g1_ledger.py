#!/usr/bin/env python3
"""G1 ledger: the semantic coverage audit of the retire-everything qualification.
usage: g1_ledger.py OUT.json [--evidence T1_EVIDENCE.json ...]   (from the repository root)

Every root test that asserts on the CDC chunk layout calls g1CDCSpecific(t, class) and runs with CDC authoritative
under the hook. This script (1) assigns each such test the invariants (tags) it exercises, by explicit rules over its
name, and fails on a test no rule explains; (2) collects the tags the authority-mode tests declare with
g1Cover(t, "tag", ...) (the call sits after the assertions of its scenario); (3) fails when a tag required by an
exempt test is declared by no test; (4) with --evidence (the t1run evidence of the authority-native run), fails when
a declaring test did not run and pass. Nothing here names an "equivalent" test: coverage is the set of declarations
in the authority suite, and the evidence says whether the assertions behind them held."""
import glob, json, re, sys

# (regex on the test name without "Test", tags). First match adds its tags; every test must match at least one rule.
RULES = [
 # corruption and repair
 (r"Repair_.*(Concurrent|WorkerCount|HighWorker)", ["repair-concurrent", "repair-peer-exact-stats"]),
 (r"Repair_(Resume|LocalRestart|PeerRestart)", ["repair-resume"]),
 (r"Repair_(Partial|OnePeer|WrongPeer)|RepairFromPeer_Incompatible|BulkRepair_Partial|BulkFetch_", ["repair-partial-honest"]),
 (r"Repair_.*(Shared|Retained)|Fork_Repair", ["repair-shared-digest"]),
 (r"^(CLI_Repair|CLI_VerifyRepair|Repair_|Pack_RepairReplaces|LayoutMatrix_Repair)", ["repair-peer-exact-stats", "missing-component-refused"]),
 (r"^(Verify_|LayoutMatrix_Verify|Reachability_|P3_(DeepVerify|Reachability)|PackCompression_DeepVerify)", ["verify-deep-finds-corruption", "missing-component-refused"]),
 (r"^(GC_Refuses|P1C_MaintenanceRefuses|PackCompression_RepackAborts)", ["gc-refuses-corrupt-record"]),
 (r"^P2_(CachedEntries|ChunkCache)", ["cache-revalidated"]),
 (r"^(P2_Pipelined|StreamingGet_|PackRun_Corruption|PackRun_HTTP)", ["stream-failsafe", "damage-fails-closed"]),
 (r"^Pack_(Payload|Duplicate)", ["damage-fails-closed"]),
 (r"^(Bundle_|BundleDelta_|P1C_BundleExport)", ["export-refuses-corrupt", "repair-peer-exact-stats"]),
 (r"^Restore_Missing", ["restore-missing-no-mutation"]),
 (r"^ReplicateNamespace_", ["damage-is-isolated"]),
 # physical layout: packs, tiers, locality, direct packs, segments
 (r"^(Pack_|PackCompression_|PackRun_|P1B_|DirectPack|Locality_|TierPolicy_|TierRebalance_|Tier_|P1C_Small|P4SmallObject|RepLargeObject|P2_Pipelining|Bundle_ExportIndependent)", ["layout-compact-tier-repack-exact"]),
 (r"CrashPoints|CrashMatrix|Crash_|_Crash", ["maintenance-crash-converges"]),
 (r"^(PackRun_Range|PackRun_Locality|Locality_)", ["range-reads-bounded"]),
 (r"^(Pack_StoreFormatVersionGate|P1C_Format|P1C_OldStore|PackCompression_StoreFormat|Tier_CLI|Tier_Init)", ["format-level-moves-with-records"]),
 # store level
 (r"^(DirectPack_Adaptive|ModelNested|P1C_|PackCompression_StoreFormat|Rep(Managed|Structured|Negative|Smoke|Substrate|Upgrade|Z4Managed|CrashAfterFormat)|Tier_|TierRebalance_DryRun)", ["format-level-moves-with-records", "format-stable-under-maintenance"]),
 # accounting
 (r"^(DeleteObjects_|Prune_|Repack_GC|SnapshotGC_|P3_Repack|IngestCrash)", ["gc-counts-components", "snapshot-pins-after-gc", "maintenance-crash-converges"]),
 (r"^P3_ReachabilityMatches", ["gc-counts-components"]),
 # representation lifecycle that read CDC chunks around the authority
 (r"^Rep(KindLifecycle|Lifecycle|LateCreation|OffMode|SharedChild|SharedVirtual|TempFiles|Structured(Fallback|Ordinary)|Merkle|VirtualComponent|CopyObject|Concurrent)", ["rep-lifecycle-exact", "rep-shared-components"]),
 (r"^Rep(Crash|Managed.*Ordinary|StructuredOrdinary|ModelOrdinary)|^ModelOrdinary", ["rep-crash-publication"]),
 (r"^Rep(Hostile|Git|AnalysisBudgets|CodecAnalysis|SourceCorruption|LiveRootFaults|Z4ModelGGUFAndUnsupported|OptionalFailure)", ["rep-hostile-fallback", "damage-fails-closed"]),
 (r"^RepZ4ModelBase", ["rep-model-base-survives-retirement"]),
 (r"^RepLiveRootFaults|^RepSourceCorruption", ["damage-fails-closed", "missing-component-refused"]),
 # hook class: write paths and caches around the commit
 (r"^(AWSChunked_|StreamingPut_)", ["large-streaming-put-bounded-memory"]),
 (r"^(P4Deferred|P4ReadCache)", ["writes-and-reads-stay-exact-under-migration"]),
 (r"^Rep(BundleBackfill|Codec|KindMatrix|ModesAnd|Z4ModelStreaming)", ["rep-lifecycle-exact", "writes-and-reads-stay-exact-under-migration"]),
 # revive on write
 (r"^(Bundle_PartialOverlap|CASBatch_)", ["revive-on-write"]),
 # pre-existing exemption with no rule (DF38 left the ledger failing on it)
 (r"^GC_MissingLiveChunkKeepsLiveData_K7$", ["missing-component-refused", "gc-refuses-corrupt-record"]),
 # DF39: the residual of the repaired hook, by family
 (r"^(AuthGroupEconomics|B4AuthorityClosures|B5(CrashCuts|OnlineRelayout|ReconRelayout|RepeatedSpanAdmitsAuthority|RevertAll)|B6|B7LazyRep|B8Incumbent|B9(CrashMatrix|CrossProcess|GroupFaults|GroupedLifecycle|MixedLegacy)|FB13LocalizedRebase)",
  ["admission-from-cdc-exact", "optimizer-exact-on-retired-content"]),
 (r"^(B10GroupStaleViews|DF12NativeTree|DF2(CompactAuthority|LargeLegal)|GF3NativePhrase|GF6.*Negotiation|DF30Windowed|DF5(Discovery|ScopedMultiBase)|DF7Compacted|C16|DF27OnlineOptimizeChurn)",
  ["admission-from-cdc-exact", "optimizer-exact-on-retired-content", "rep-lifecycle-exact"]),
 (r"^(GF2NativeCrashBoundaries|GF7PublicationCuts)$", ["rep-crash-publication"]),
 (r"^(B9ActiveGroupReclaimed|DF0(Diagnostics|GenericRepair|LiveReadCost)|DF4RangeReuse|DF5(Incumbent|MetadataLast|ScopedCompiled|ScopedRepair|ScopedStream)|DFSatSigned|GF2NativeAuthority|GF7TranslatedAuthority|GF8CompiledSnapshot|RepELFSections)",
  ["rep-lifecycle-exact", "rep-shared-components", "missing-component-refused"]),
 (r"^FB15CheckedJournalSuffix$", ["gc-counts-components"]),
 (r"^(AuthPrice|B5(BlockedRoundTrip|DictionaryCopy|RepeatedSpanAdmits$)|C13PresetPack|C18PackDictionary|DF20Repack|DF23(ColdManifests|DiskCacheEviction|NativeColdRoundTrip|NativeRemoteSpans|RebalanceRecode|RecodeCrash|RemoteSpanBlocked|RemoteSpanRaw)|DF31|DF33(BigDictLifecycle|RemoteIndex|ColdDictSmallObjects)|DF36Prefetch|DF37|FB03_(CasStatCost|PackFDCache|PresenceWaits|SegmentDedup)|FB05|FB06Generation|FB07SealedRaw|Repack_KeepUnchanged|TierRebalance_WholePack)",
  ["layout-compact-tier-repack-exact"]),
 (r"^(DF23RemoteSpan|DF23NativeRemote|DF36Prefetch)", ["range-reads-bounded"]),
 (r"^(B5BlockedCorruption|DF23(DiskCacheCorruption|NativeDamage|RemoteSpanFaults)|DF24PlanCache|DF33BigDictDamage|FB03_Maint(CrashDuring|Isolates|ProceedsAround)|Repack_(Conflicting|IsolatesCorrupt))",
  ["damage-fails-closed", "verify-deep-finds-corruption", "gc-refuses-corrupt-record"]),
 (r"^(B5FeatureGate|DF23NativeFeatureGate|DF33BigDictPublicationKill|FB09LegacyCopy|DF71FencesAndOlderBuilds)$", ["format-level-moves-with-records", "format-stable-under-maintenance"]),
 (r"^(B4OnlineReclaimsDeadData|FB03_MaintModel)$", ["gc-counts-components", "maintenance-crash-converges"]),
 (r"^DF38", ["remote-collect-protects-live", "gc-counts-components"]),
 # DF40: an old build refuses the binary-manifest fence; under the hook the format level refuses first
 (r"^DF40PrefeatureBinaryManifests$", ["format-level-moves-with-records", "format-stable-under-maintenance"]),
 # DF41: the released-start test asserts the forms a CDC-authoritative store plans and publishes
 (r"^DF41ReleaseAfterCollection$", ["admission-from-cdc-exact", "optimizer-exact-on-retired-content"]),
 # DF42: the windowed program-cache test builds DF30's own ZW3 history; the warm-cache verify test damages the
 # envelope chunk of the delta it migrated itself
 (r"^DF42WindowedShared$", ["admission-from-cdc-exact", "optimizer-exact-on-retired-content", "rep-lifecycle-exact"]),
 (r"^DF42VerifyIgnoresProgramCache$", ["verify-deep-finds-corruption", "damage-fails-closed"]),
 # DF44: GF7's translated-authority fixture at native small-record prices (no block translates; exact read back)
 (r"^DF44TranslationAtNativePrices$", ["rep-lifecycle-exact", "rep-shared-components", "missing-component-refused"]),
 # DF52: pack format 2 migration counts and rewrites CDC packs (mixed formats, SIGKILL cuts of the migration)
 (r"^DF52Migration(MixedPacks|CrashMatrix)$", ["layout-compact-tier-repack-exact", "format-level-moves-with-records", "maintenance-crash-converges"]),
 # DF46: cold carry and cold layout tests assert physical cold packs, records and dictionaries; the kill test
 # also cuts a carry at four publication points
 (r"^DF46(ColdCarryTransports|ColdLayoutDeterministic|ConsolidationNotSplit)$", ["layout-compact-tier-repack-exact"]),
 (r"^DF46ColdCarryKill$", ["layout-compact-tier-repack-exact", "maintenance-crash-converges"]),
 (r"^DF46ColdCarryRefusesDamage$", ["layout-compact-tier-repack-exact", "damage-fails-closed"]),
 # DF72: the default raw-pack compression tests assert physical raw packs of CDC chunks and their replacements
 (r"^DF72(DefaultPassCompressesRawPacks|IncompressibleSampledOnce|OptOutAndBudgets|RepackRawMinBenefit|ScreenMixtures|CompressNearFullDisk)$", ["layout-compact-tier-repack-exact"]),
 (r"^DF72CompressCrashCuts$", ["layout-compact-tier-repack-exact", "maintenance-crash-converges"]),
 # DF47: carried DEFLATE, raw and preset records and kept contexts are physical records; the damage test flips one;
 # the kill test cuts a carry at four publication points
 (r"^DF47(PlainCarry|RawCarry|PresetKeep|KeepRefusedForDeletedBytes)$", ["layout-compact-tier-repack-exact"]),
 (r"^DF47PlainCarryRefusesDamage$", ["layout-compact-tier-repack-exact", "damage-fails-closed"]),
 (r"^DF47PlainCarryKill$", ["layout-compact-tier-repack-exact", "maintenance-crash-converges"]),
 # DF49: the live graph serves only stores without authority bodies or representation roots (under the hook every
 # manifest has a body, so the graph is never admitted and the full scan marks); its tests run CDC-authoritative
 (r"^(DF49Graph|DF49UsageFollowsFlips$|DF49ExplicitAuditCatchesDrift$)", ["gc-counts-components", "damage-fails-closed"]),
 # DF55: verify -deep proves offloaded CDC pack records from the remote object, not the caches; the tests damage the
 # payload of one live CDC record per offloaded pack (retired under the hook, so they run CDC-authoritative)
 (r"^DF55DeepVerify(PayloadIndependentOfRemoteCache|PayloadColdControl|WarmMemoryCache)$", ["verify-deep-finds-corruption", "damage-fails-closed"]),
]
# the classes of the g1CDCSpecific labels, for the report
# cdcbaseline (DF39): the test's premise is a CDC-authoritative store that the optimizer or migration admits from.
CLASSES = {"corruption", "layout", "storelevel", "accounting", "cdcref", "hook", "revive", "cdcbaseline"}
# always required beyond the exempt tests: the differential and retirement checks
ALWAYS = ["retirement-physical", "differential-reads", "differential-errors", "differential-metadata"]

tests = {}
for f in sorted(glob.glob("zeros3*_test.go")):
    cur = None
    for line in open(f):
        m = re.match(r"func (Test\w+)\(", line)
        if m: cur = m.group(1)
        m = re.search(r'g1CDCSpecific\(t, "(\w+)"\)', line)
        if m and cur: tests[cur] = m.group(1)
bad = [c for c in set(tests.values()) if c not in CLASSES]
need, unexplained, by_class = {}, [], {}
for t, c in sorted(tests.items()):
    tags = []
    for rx, tg in RULES:
        if re.search(rx, t[4:]):
            tags += [x for x in tg if x not in tags]
    if not tags:
        unexplained.append(t)
    need[t] = tags
    by_class.setdefault(c, []).append(t)

declared = {}   # tag -> [authority test functions]
for f in sorted(glob.glob("zeros3*_test.go")):
    cur = None
    for line in open(f):
        m = re.match(r"func (Test\w+)\(", line)
        if m: cur = m.group(1)
        for call in re.findall(r"g1Cover\(t, ([^)]*)\)", line):
            for tag in re.findall(r'"([^"]+)"', call):
                declared.setdefault(tag, [])
                if cur and cur not in declared[tag]: declared[tag].append(cur)
required = sorted({tg for v in need.values() for tg in v} | set(ALWAYS))
missing = [t for t in required if t not in declared]

passed = None
if "--evidence" in sys.argv:
    passed = set()
    for ev in sys.argv[sys.argv.index("--evidence") + 1:]:
        for r in json.load(open(ev)).get("results", []):
            if r["status"] == "pass": passed.add(r["test"])
not_run = []
if passed is not None:
    for tag in required:
        if tag in declared and not any(fn in passed for fn in declared[tag]):
            not_run.append(tag)

out = {"cdc_specific_tests": len(tests),
       "classes": {c: {"tests": v, "tags": sorted({tg for t in v for tg in need[t]})} for c, v in sorted(by_class.items())},
       "tests": {t: {"class": tests[t], "tags": need[t]} for t in sorted(tests)},
       "required_tags": required,
       "declared": {t: declared[t] for t in required if t in declared}}
json.dump(out, open(sys.argv[1], "w"), indent=1)
print({c: len(v) for c, v in by_class.items()}, len(tests), "tests;", len(required), "invariants,", len(declared), "declared")
fail = False
for what, items in (("unexplained exempt tests (no rule)", unexplained), ("unknown classes", bad), ("invariants no authority test declares", missing), ("invariants whose declaring tests did not pass in the evidence", not_run)):
    if items:
        fail = True
        print("FAIL", what + ":", items)
sys.exit(1 if fail else 0)
