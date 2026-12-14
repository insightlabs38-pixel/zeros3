#!/usr/bin/env python3
"""Read only: classify this campaign's durable, native, and waiting phases."""
from argparse import ArgumentParser
import hashlib
import json
from pathlib import Path
import re

p=ArgumentParser(description=__doc__)
p.add_argument("workspace",type=Path)
p.add_argument("--pins",type=Path,default=Path(__file__).with_name("queue-inputs.json"))
p.add_argument("--json",action="store_true")
a=p.parse_args()
w=a.workspace.resolve()
pins=json.loads(a.pins.read_text())["inputs"]

def digest(d):
    return hashlib.sha1(f"blob {len(d)}\x00".encode()+d).hexdigest()

# A previously published certificate authorizes reuse only when every
# file in that certificate matches the vetted Git blob. No run.exit is created.
def cert_file(stage, name, pattern=None, repeat=1):
    key=stage+"/"+name
    f=w/key
    if not f.is_file() or f.is_symlink():
        return False,False,False
    d=f.read_bytes()
    good=bool(d) and (not pattern or len(re.findall(pattern,d.decode(errors="replace"),re.M))>=repeat)
    pin=pins.get(key,{}).get("blob")
    matched=bool(pin and digest(d)==pin)
    return good, matched, bool(pin and not matched)

def held_gate(stage):
    found, valid, mismatch = cert_file(stage, "raw/gate.json")
    if not (found and valid):
        return False, valid, mismatch
    try:
        body=json.loads((w/stage/"raw/gate.json").read_text())
        return body.get("passed") is False, True, False
    except (ValueError, AttributeError):
        return False, True, True


def bench(s,n):
    return [("raw/compact.log",rf"MA{s} complete (?:exact )?signed={n}\b",1),("raw/compact.log",r"^PASS$",1)]
def build(s, patch, proofs):
    return [("raw/engine.blob",r"^[0-9a-f]{40}$",1),("raw/build-artifacts.txt",r"^[0-9a-f]{64}  ../tmp/build-(?:arm64|amd64)$",2),(patch,None,1),*[("raw/byte-proof.txt",phrase,2)for phrase in proofs]]

plan=[
 ("2923",[],build("2923","sealed-df91-group-bundle-with-reopen-and-tail.patch",[r"MA2921 exact target=1048576 signed=144",r"MA2921 exact target=65536 signed=144",r"MA2919 exact signed=322"])),
 ("2929",[],build("2929","sealed-df91-direct-authority-listing.patch",[r"MA2929 complete exact signed=144"])),
 ("2930",["2923","2929"],bench("2930",216)),
 ("2931",["2930"],build("2931","sealed-df91-authority-maintenance-bundle.patch",[r"MA2927 exact signed=88",r"MA2928 complete exact signed=72",r"MA2929 complete exact signed=144"])),
 ("2932",["2923"],[("raw/compact.log",r"MA2932 exact signed=96",1),("raw/compact.log",r"^PASS$",1)]),
 ("2933",["2923"],bench("2933",288)),
 ("2934",["2923"],bench("2934",288)),
 ("2935",["2929"],bench("2935",324)),
 ("2936",["2932"],[("raw/compact.log",r"MA2936 exact lane=history signed=144",1),("raw/compact.log",r"MA2936 exact lane=unrelated signed=216",1),("raw/compact.log",r"^PASS$",1)]),
 ("2937",["2929"],bench("2937",88)),
 ("2938",["2935"],build("2938","sealed-df91-fenced-authority-reachability.patch",[r"MA2938 complete signed=108"])),
 ("2939",["2929"],bench("2939",432)),
 ("2940",["2937"],build("2940","sealed-df91-scoped-authority-availability.patch",[r"MA2940 complete signed=44",r"MA2940 delta exact signed=24"])),
 ("2941",["2934"],build("2941","sealed-df91-repack-proof-scratch.patch",[r"MA2941 complete signed=72"])),
 ("2942",["2931"],bench("2942",96)),
 ("2943",["2931","2936"],build("2943","sealed-df91-zero-current-victim-validation.patch",[r"MA2943 exact lane=history signed=24",r"MA2943 exact lane=unrelated signed=36"])),
 ("2944",["2929"],bench("2944",240)),
 ("2945",["2931","2942"],bench("2945",480)),
 ("2946",["2938","2940","2941","2943"],build("2946","sealed-df91-maintenance-proof-portfolio.patch",[r"MA2943 exact lane=history signed=24",r"MA2943 exact lane=unrelated signed=36",r"MA2938 complete signed=108",r"MA2940 complete signed=44",r"MA2940 delta exact signed=24",r"MA2941 complete signed=72"])),
 ("2947",["2940"],bench("2947",84)),
 ("2948",["2931","2945"],build("2948","sealed-df91-incremental-legacy-retirement.patch",[r"MA2948 complete signed=96"])),
 ("2949",["2948"],bench("2949",96)),
 ("2950",["2938","2944"],build("2950","sealed-df91-completed-authority-summary.patch",[r"MA2950 complete signed=120"])),
 ("2951",["2948","2949"],build("2951","sealed-df91-regroup-read-scratch.patch",[r"MA2951 complete signed=48",r"MA2948 complete signed=96"])),
 ("2952",["2946","2950","2951"],build("2952","sealed-df91-authority-performance-portfolio.patch",[r"MA2943 exact lane=history signed=24",r"MA2943 exact lane=unrelated signed=36",r"MA2950 complete signed=120",r"MA2951 complete signed=48",r"MA2948 complete signed=96",r"MA2940 complete signed=44",r"MA2940 delta exact signed=24",r"MA2941 complete signed=72"])),
 ("2953",["2952"],[("raw/result.json",r'"signed": 144',1)]),
 ("2954",["2951","2953"],bench("2954",144)),
 ("2955",["2954"],bench("2955",144)+[("raw/abrupt.log",r"MA2955 abrupt complete signed=96",1),("raw/abrupt.log",r"^PASS$",1)]),
 ("2956",["2955"],bench("2956",144)+[("raw/abrupt.log",r"MA2956 abrupt complete signed=96",1),("raw/abrupt.log",r"^PASS$",1)]),
 ("2957",["2956"],bench("2957",216)),
 ("2958",["2957"],bench("2958",96)),
 ("2959",["2958"],bench("2959",192)),
 ("2960",["2958"],bench("2960",288)),
 ("2961",["2958"],bench("2961",192)),
 ("2962",["2959"],build("2962","sealed-df91-regroup-validation.patch",[r"MA2951 complete signed=48",r"MA2948 complete signed=96",r"MA2962 owning exact three widths"])),
 ("2963",["2961"],build("2963","sealed-df91-regroup-write-scratch.patch",[r"MA2951 complete signed=48",r"MA2948 complete signed=96"])),
 ("2964",["2962","2963"],bench("2964",192)),
 ("2965",["2952","2964"],build("2965","sealed-df91-authority-portfolio-with-regroup.patch",[r"MA2943 exact lane=history signed=24",r"MA2943 exact lane=unrelated signed=36",r"MA2950 complete signed=120",r"MA2951 complete signed=48",r"MA2948 complete signed=96",r"MA2940 complete signed=44",r"MA2940 delta exact signed=24",r"MA2941 complete signed=72",r"MA2962 owning exact three widths"])),
 ("2966",["2965"],bench("2966",96)),
 ("2967",[],[("raw/upstream-proof.txt",r"Exact DF92/93 root overlay: 4",1)]),
 ("2968",["2965","2967"],build("2968","sealed-df9293-audit-portfolio-with-regroup.patch",[r"MA2951 complete signed=48",r"MA2948 complete signed=96",r"MA2941 complete signed=72",r"MA2962 owning exact three widths",r"^--- PASS: TestDF92DF93Combined"])+[("raw/retire-combined.log",r"^--- PASS: TestDF92DF93Combined",1)]),
 ("2970",["2967"],[("raw/compact.log",r"MA2970 complete exact=6",1),("raw/compact.log",r"^PASS$",1)]),
 ("2971",["2970"],build("2971","sealed-df9293-walk-vanished-entry.patch",[r"MA2971 clean disappearance exact=2",r"^--- PASS: TestDF92DF93Combined"])),
 ("2969",["2967"],bench("2969",144)),
 ("2972",["2969"],bench("2972",360)),
 ("2973",["2968","2971"],build("2973","sealed-df9293-portfolio-with-stats-continuation.patch",[r"MA2971 clean disappearance exact=2",r"^--- PASS: TestDF92DF93Combined",r"MA2948 complete signed=96"])),
 ("2974",["2967"],[("raw/compact.log",r"MA2974 complete exact=6",1),("raw/compact.log",r"^PASS$",1)]),
 ("2975",["2974"],[("raw/compact.log",r"MA2975 complete exact=6",1),("raw/compact.log",r"^PASS$",1)]),
 ("2976",["2975"],[("raw/native-observed.log",r"MA2976 complete exact=270",1),("raw/native-observed.log",r"^--- PASS: TestMA2976NativeInventory",1),("raw/oracle.log",r"^--- PASS: TestMA2976CandidateOracle",1),("raw/oracle.log",r"^PASS$",1)]),
 ("2977",["2976"],[("raw/compact.log",r"MA2977 complete exact=576",1),("raw/compact.log",r"^--- PASS: TestMA2977CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("2978",["2967"],[("raw/compact.log",r"MA2978 complete exact=324",1),("raw/compact.log",r"^--- PASS: TestMA2978CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("2979",["2978"],build("2979","sealed-df9293-canonical-loose-paths.patch",[r"MA2979 exact path classes=5",r"^--- PASS: TestDF92DF93Combined"])),
 ("2980",["2978"],[("raw/compact.log",r"MA2980 complete exact=324",1),("raw/compact.log",r"^--- PASS: TestMA2980CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("2981",["2979","2980"],bench("2981",144)),
 ("2982",["2973","2979","2980"],build("2982","sealed-df9293-portfolio-with-stats-and-discovery.patch",[r"MA2971 clean disappearance exact=2",r"^--- PASS: TestDF92DF93Combined",r"MA2948 complete signed=96",r"MA2979 exact path classes=5"])),
 ("2983",["2981"],bench("2983",144)),
 ("2984",["2983"],bench("2984",48)),
 ("2985",["2967"],[("raw/compact.log",r"MA2985 complete signed=72",1),("raw/compact.log",r"^--- PASS: TestMA2985CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("2986",["2985"],build("2986","sealed-df9293-query-ordinal-roster.patch",[r"^--- PASS: TestDF93ReachabilityMatchesOracle",r"^--- PASS: TestDF93ReachabilityConcurrent",r"^--- PASS: TestDF92DF93Combined"])),
 ("2987",["2985"],[("raw/compact.log",r"MA2987 complete signed=72",1),("raw/compact.log",r"^--- PASS: TestMA2987CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("2988",["2985"],[("raw/compact.log",r"MA2988 complete signed=72",1),("raw/compact.log",r"^--- PASS: TestMA2988CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("2989",["2973","2986","2987"],build("2989","sealed-df9293-portfolio-with-query-ordinals.patch",[r"MA2971 clean disappearance exact=2",r"^--- PASS: TestDF92DF93Combined",r"MA2948 complete signed=96",r"^--- PASS: TestDF93ReachabilityMatchesOracle",r"^--- PASS: TestDF93ReachabilityConcurrent"])),
 ("2990",["2986"],[("raw/compact.log",r"MA2990 complete signed=64",1),("raw/compact.log",r"^--- PASS: TestMA2990CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("2991",["2990"],[("raw/compact.log",r"MA2991 complete signed=96",1),("raw/compact.log",r"^--- PASS: TestMA2991CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("2992",["2991"],[("raw/compact.log",r"MA2992 complete signed=128",1),("raw/compact.log",r"^--- PASS: TestMA2992CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("2993",["2992"],build("2993","sealed-df9293-guarded-manifest-order.patch",[r"MA2993 exact signed=19",r"^--- PASS: TestDF93ReachabilityMatchesOracle",r"^--- PASS: TestDF92DF93Combined"])),
 ("2994",["2993"],[("raw/compact.log",r"MA2994 complete get=1728 queries=72",1),("raw/compact.log",r"^PASS$",1)]),
 ("2996",["2989"],[("raw/compact.log",r"MA2996 complete signed=108",1),("raw/compact.log",r"MA2996 repeated identities exact",1),("raw/compact.log",r"^--- PASS: TestMA2996CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("2997",["2996"],[("raw/compact.log",r"MA2997 complete signed=108",1),("raw/compact.log",r"MA2997 repeated identities exact",1),("raw/compact.log",r"^--- PASS: TestMA2997CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("2998",["2996"],build("2998","sealed-df9293-query-direct-counts.patch",[r"MA2998 official archive signed=36",r"MA2998 repeated identities exact",r"^--- PASS: TestDF93ReachabilityMatchesOracle",r"^--- PASS: TestDF92DF93Combined"])),
 ("2999",["2967"],[("raw/compact.log",r"MA2999 complete scans=90 signed=12",1),("raw/compact.log",r"^--- PASS: TestMA2999Oracles",1),("raw/compact.log",r"^PASS$",1)]),
 ("3000",["2999"],[("raw/compact.log",r"MA3000 complete scans=54 signed=12",1),("raw/compact.log",r"MA3000 hash limit parity exact=30",1),("raw/compact.log",r"^--- PASS: TestMA3000Oracles",1),("raw/compact.log",r"^PASS$",1)]),
 ("3001",["2998"],[("raw/compact.log",r"MA3001 complete get=2880 queries=120",1),("raw/compact.log",r"^PASS$",1)]),
 ("3002",["2999","3000"],build("3002","sealed-df9293-catalog-scratch.patch",[r"MA3002 hash limit parity exact=30",r"^--- PASS: TestDF89SnapshotMemoRereadsPages",r"^--- PASS: TestDF93SnapshotRootMemo",r"^--- PASS: TestDF92DF93Combined"])),
 ("3003",["2967"],[("raw/compact.log",r"MA3003 complete plans=54 exports=18",1),("raw/compact.log",r"MA3003 map handoff exact=65538",1),("raw/compact.log",r"^--- PASS: TestMA3003CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("3005",["3003"],[("raw/compact.log",r"MA3005 complete plans=54 exports=18",1),("raw/compact.log",r"MA3005 witness alternatives exact=10",1),("raw/compact.log",r"^--- PASS: TestMA3005CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("3004",["2989","2998","3001"],build("3004","sealed-df9293-portfolio-with-direct-counts.patch",[r"MA2998 official archive signed=36",r"MA2998 repeated identities exact",r"^--- PASS: TestDF92DF93Combined",r"MA2948 complete signed=96",r"MA2971 clean disappearance exact=2"])),
 ("3006",["3005"],[("raw/compact.log",r"MA3006 complete plans=108 exports=36",1),("raw/compact.log",r"^--- PASS: TestMA3006CandidateOracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("3007",["3006"],[("raw/compact.log",r"MA3007 whole bundles exact=108",1),("raw/compact.log",r"^PASS$",1)]),
 ("3008",["3000"],[("raw/compact.log",r"MA3008 complete scans=72 signed=16",1),("raw/compact.log",r"MA3008 hash limit parity exact=30",1),("raw/compact.log",r"^--- PASS: TestMA3008Oracles",1),("raw/compact.log",r"^PASS$",1)]),
 ("3009",["3004","3002","3008"],build("3009","sealed-df9293-portfolio-direct-counts-and-catalog.patch",[r"MA2998 official archive signed=36",r"MA3002 hash limit parity exact=30",r"^--- PASS: TestDF89SnapshotMemoRereadsPages",r"^--- PASS: TestDF92DF93Combined",r"MA2948 complete signed=96",r"MA2971 clean disappearance exact=2"])),
 ("3010",["3007"],build("3010","sealed-df9293-bundle-planner.patch",[r"MA3010 map handoff exact=65538",r"^--- PASS: TestDF90ExportCanonicalAcrossStoreHistories",r"^--- PASS: TestDF90ExportWriterFailureStopsWorkers",r"^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle",r"^--- PASS: TestDF92DF93Combined"])),
 ("3011",["2967"],[("raw/compact.log",r"MA3011 exact exports=54",1),("raw/compact.log",r"^--- PASS: TestMA3011Roundtrip",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3012",["3011"],[("raw/compact.log",r"MA3012 exact exports=54",1),("raw/compact.log",r"MA3012 threshold controls exact=6",1),("raw/compact.log",r"^--- PASS: TestMA3012Roundtrip",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3013",["3009","3010"],build("3013","sealed-df9293-portfolio-reachability-catalog-export.patch",[r"MA3010 map handoff exact=65538",r"MA3002 hash limit parity exact=30",r"MA2998 official archive signed=36",r"MA2948 complete signed=96",r"^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle",r"^--- PASS: TestDF92DF93Combined"])),
 ("3014",["2967"],[("raw/compact.log",r"MA3014 math exact=144",1),("raw/compact.log",r"MA3014 signed diff pairs exact=18",1),("raw/compact.log",r"^--- PASS: TestMA3014Oracle",1),("raw/compact.log",r"^PASS$",1)]),
 ("3015",["3012"],build("3015","sealed-df9293-sparse-delta-shared-list.patch",[r"MA3015 threshold controls exact=6",r"^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle",r"^--- PASS: TestDF92DF93Combined"])),
 ("3016",["3014"],[("raw/compact.log",r"MA3016 math exact=168",1),("raw/compact.log",r"MA3016 signed diff pairs exact=18",1),("raw/compact.log",r"^--- PASS: TestMA3016Oracle",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3017",["3014","3016"],build("3017","sealed-df9293-object-diff.patch",[r"MA3017 signed diff pairs exact=18",r"^--- PASS: TestDF93BuildObjectDiffMatchesOracle",r"^--- PASS: TestObjectDiff_CrossCheckAgainstIndependentComputation",r"^--- PASS: TestDF92DF93Combined"])),
 ("3018",["2967"],[("raw/compact.log",r"MA3018 exact A errors=24 canceled=12",1),("raw/compact.log",r"^--- PASS: TestMA3018PositiveOracles",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3019",["3014"],[("raw/compact.log",r"MA3019 math exact=216",1),("raw/compact.log",r"MA3019 signed diff pairs exact=18",1),("raw/compact.log",r"^--- PASS: TestMA3019Oracle",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3020",["3018"],build("3020","sealed-df9293-diff-peer-cancel.patch",[r"MA3020 exact A errors=12 canceled=12",r"^--- PASS: TestDF93DiffFetchesConcurrently",r"^--- PASS: TestM8G_CredentialSeparation_Diff",r"^--- PASS: TestObjectDiff_MissingObjectB"])),
 ("3021",["3013","3015","3017","3020"],build("3021","sealed-df9293-portfolio-with-client-diff-sparse-delta.patch",[r"MA3010 map handoff exact=65538",r"MA3015 threshold controls exact=6",r"MA3020 exact A errors=12 canceled=12",r"^--- PASS: TestObjectDiff_CrossCheckAgainstIndependentComputation",r"^--- PASS: TestDF92DF93Combined"])),
 ("3022",["3014"],[("raw/compact.log",r"MA3022 math exact=240",1),("raw/compact.log",r"MA3022 signed diff pairs exact=18",1),("raw/compact.log",r"^--- PASS: TestMA3022Oracle",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3023",["3002","3008"],[("raw/compact.log",r"MA3023 scans=90 signed=10",1),("raw/compact.log",r"^--- PASS: TestMA3023DamageAndReplacement",1),("raw/compact.log",r"^PASS$",1)]),
 ("3024",["3022"],[("raw/compact.log",r"MA3024 math exact=264",1),("raw/compact.log",r"MA3024 signed diff pairs exact=18",1),("raw/compact.log",r"^--- PASS: TestMA3024Oracle",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3025",["3023"],[("raw/compact.log",r"MA3025 scans=108 signed=12",1),("raw/compact.log",r"^--- PASS: TestMA3025DamageAndReplacement",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3026",["3024"],[("raw/compact.log",r"MA3026 math exact=264",1),("raw/compact.log",r"MA3026 signed diff pairs exact=18",1),("raw/compact.log",r"^--- PASS: TestMA3026Oracle",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3027",["3021"],[("raw/compact.log",r"MA3027 complete get=1728 queries=144",1),("raw/compact.log",r"^PASS$",1)]),
 ("3028",["3025"],build("3028","sealed-df9293-bounded-catalog-scratch.patch",[r"MA3028 selector exact=8",r"MA3028 hash limit parity exact=30",r"^--- PASS: TestDF89SnapshotMemoRereadsPages",r"^--- PASS: TestDF92DF93Combined"])),
 ("3029",["3026"],build("3029","sealed-df9293-single-digest-diff.patch",[r"MA3029 signed single-digest comparisons exact=18",r"^--- PASS: TestDF93BuildObjectDiffMatchesOracle",r"^--- PASS: TestObjectDiff_CrossCheckAgainstIndependentComputation",r"^--- PASS: TestDF92DF93Combined"])),
 ("3030",["3021","3028","3029"],build("3030","sealed-df9293-comprehensive-audit-portfolio.patch",[r"MA3028 selector exact=8",r"MA3029 signed single-digest comparisons exact=18",r"MA3020 exact A errors=12 canceled=12",r"MA3015 threshold controls exact=6",r"^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle",r"^--- PASS: TestDF92DF93Combined"])),
 ("3031",["3021"],[("raw/compact.log",r"MA3031 exact verifier reports=72",1),("raw/compact.log",r"^--- PASS: TestMA3031RestoreOracles",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3032",["3021"],[("raw/compact.log",r"MA3032 exact verifier reports=72",1),("raw/compact.log",r"MA3032 exact payload error controls=7",1),("raw/compact.log",r"^--- PASS: TestMA3032RestoreOracles",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3033",["3010","3031","3032"],build("3033","sealed-df9293-bundle-reader-and-planner.patch",[r"MA3033 exact payload error controls=7",r"^--- PASS: TestDF90ReaderPipelineOrderAndErrorPrecedence",r"^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle",r"^--- PASS: TestDF92DF93Combined"])),
 ("3034",["3031"],[("raw/compact.log",r"MA3034 exact verifier reports=120",1),("raw/compact.log",r"^--- PASS: TestMA3034RestoreOracles",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3035",["3031"],[("raw/compact.log",r"MA3035 exact verifier reports=72",1),("raw/compact.log",r"^--- PASS: TestMA3035RestoreOracles",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3036",["3034"],[("raw/compact.log",r"MA3036 exact repeat import reports=120",1),("raw/compact.log",r"^--- PASS: TestMA3036RestoreOracles",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3037",["3033","3035","3036"],build("3037","sealed-df9293-typed-bundle-reader-and-planner.patch",[r"MA3037 exact payload error controls=7",r"^--- PASS: TestDF90ReaderPipelineOrderAndErrorPrecedence",r"^--- PASS: TestDF90DeltaCorruptPackedBaseReference",r"^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle",r"^--- PASS: TestDF92DF93Combined"])),
 ("3038",["3035","3036"],[("raw/compact.log",r"MA3038 exact repeat import reports=72",1),("raw/compact.log",r"^--- PASS: TestMA3038RestoreOracles",1),("raw/compact.log",r"^PASS$",1)]), 
 ("3039",["3030","3033"],build("3039","sealed-df9293-comprehensive-audit-portfolio-with-bundle-reader.patch",[r"MA3033 exact payload error controls=7",r"^--- PASS: TestDF90ReaderPipelineOrderAndErrorPrecedence",r"^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle",r"MA3029 signed single-digest comparisons exact=18",r"^--- PASS: TestDF92DF93Combined"])),
 ("3040",["3033","3035","3038"],build("3040","sealed-df9293-bundle-planner-with-typed-delta-base.patch",[r"MA3040 exact payload error controls=7",r"^--- PASS: TestDF90ReaderPipelineOrderAndErrorPrecedence",r"^--- PASS: TestDF90DeltaCorruptPackedBaseReference",r"^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle",r"^--- PASS: TestDF92DF93Combined"])),
 ("3041",["2967"],[("raw/compact.log",r"MA3041 exact signed describes=30",1),("raw/compact.log",r"MA3041 exact model lookup and misses=",1),("raw/compact.log",r"^PASS$",1)]),
 ("3042",["2967"],[("raw/focus.log",r"MA3042 exact signed session opens=288",1),("raw/focus.log",r"MA3042 exact signed groups=5",1),("raw/focus.log",r"MA3042 exact open inode and bounds=5",1),("raw/focus.log",r"^PASS$",1)]),
 ("3044",["2967"],[("source/zeros3.go.udiff",r"^--- a/zeros3.go",1),("source/zeros3_df94_test.go.udiff",r"^--- /dev/null",1),("upstream-root.git-blobs",r"5b26f4bbe9120694084db55cb7cb761681b8af66 zeros3.go",1)]),
 ("3045",["3044"],[("concurrent-inventory-writer-readiness.patch",r"writer did not publish its first loose orphan",1),("raw/unconstrained.json",r'"arm": "fixed"',2),("raw/contended.json",r'"arm": "fixed"',6),("raw/race.log",r"^--- PASS: TestMA3045Fixed ",12)]),
 ("3046",["3039","3040","3044"],build("3046","sealed-df94-independent-audit-portfolio.patch",[r"MA3033 exact payload error controls=7",r"^--- PASS: TestDF90DeltaCorruptPackedBaseReference",r"^--- PASS: TestDF94MatchLocalEquivalence",r"^--- PASS: TestDF94PlanSrcLimitOutcomeExact",r"^--- PASS: TestDF94WIndexBuildBatched",r"MA3029 signed single-digest comparisons exact=18"])+[("raw/port.log",r"DF94 semantic inverse exact: 5b26f4bbe9120694084db55cb7cb761681b8af66",1)]),
 ("3047",["3044"],[("raw/compact.log",r"MA3047 exact cutoff controls=189",1),("raw/compact.log",r"MA3047 exact envelope/ref/layout cases=72",1),("raw/compact.log",r"^PASS$",1)]),
 ("3048",["3044"],[("raw/compact.log",r"MA3048 exact signed describes=30",1),("raw/compact.log",r"MA3048 exact signed open receipts=63",1),("raw/compact.log",r"^PASS$",1)]),
 ("3049",["3042","3044"],build("3049","sealed-df94-snapshot-single-open.patch",[r"MA3049 exact open inode and bounds=5",r"MA3049 exact signed groups=5",r"MA3049 exact legacy path errors=3",r"^--- PASS: TestDF89DF90SnapshotBundleRestoreLifecycle"])),
 ("3050",["3044"],[("raw/compact.log",r"MA3050 exact ring query controls=163840",1),("raw/compact.log",r"MA3050 exact native match shapes=12",1),("raw/compact.log",r"^PASS$",1)]),
 ("3051",["3044"],[("raw/compact.log",r"MA3051 exact offsets and wide fallback controls=3",1),("raw/compact.log",r"MA3051 exact anchor cells=8388608",1),("raw/compact.log",r"^PASS$",1)]),
 ("3052",["3044"],[("raw/compact.log",r"MA3052 exact reset streams=25",1),("raw/compact.log",r"MA3052 exact envelopes=8, reset-active shapes=[1-9]",1),("raw/compact.log",r"^PASS$",1)]),
 ("3053",["3044"],[("raw/compact.log",r"MA3053 exact multi-frame shapes=8",1),("raw/compact.log",r"MA3053 exact parsed ranges=96",8),("raw/compact.log",r"^PASS$",1)]),
 ("3054",["3044"],[("raw/compact.log",r"MA3054 exact dict and envelope arms=15",1),("raw/compact.log",r"^PASS$",1)]),
 ("3055",["3044"],[("bounded-concurrent-inventory-test.patch",r"mark-overlap publication did not survive",1),("raw/bounded.json",r'"arm": "fixed"',4),("raw/focus.log",r"^--- PASS: TestMA3045Fixed ",12),("raw/race.log",r"^--- PASS: TestMA3045Fixed ",12)]),
 ("3056",["3044"],[("raw/compact.log",r"MA3056 exact reach cases=2048",1),("raw/compact.log",r"MA3056 exact framed data=8",1),("raw/compact.log",r"^PASS$",1)]),
 ("3057",["3044","3052"],build("3057","sealed-df94-same-dictionary-writer-reuse.patch",[r"MA3057 exact seeded streams=25",r"^--- PASS: TestDF16NativePrimedLifecycle",r"^--- PASS: TestDF25ResidualRoundTrip",r"^--- PASS: TestDF81LayoutCopiesMatchDecode"])),
 ("3058",["3044"],[("raw/compact.log",r"MA3058 exact frame geometries=12",1),("raw/compact.log",r"^PASS$",1)]),
 ("3059",["3044","3054"],[("raw/compact.log",r"MA3059 exact dict and envelope arms=15",1),("raw/compact.log",r"^PASS$",1)]),
 ("3060",["3044","3056"],build("3060","sealed-df94-forward-residual-bound.patch",[r"MA3060 exact reach controls=3080",r"^--- PASS: TestDF16NativePrimedLifecycle",r"^--- PASS: TestDF25ResidualRoundTrip",r"^--- PASS: TestDF81LayoutCopiesMatchDecode"])),
 ("3061",["3044"],[("raw/compact.log",r"MA3061 exact offsets and wide fallback controls=3",1),("raw/compact.log",r"MA3061 exact anchor cells=8388608",1),("raw/compact.log",r"^PASS$",1)]),
 ("3062",["3044","3055"],[("raw/fixture-preflight.txt",r"exact fixture blobs 315/315",1),("raw/source-proof.txt",r"exact upstream root source inputs: 363",1),("raw/fast-summary.json",r'"completed": true',1)]),
 ("3063",["3044","3058"],build("3063","sealed-df94-fused-envelope-reservation.patch",[r"MA3063 exact stock frames and reconstruction=12",r"^--- PASS: TestDF25ResidualRoundTrip",r"^--- PASS: TestDF81LayoutCopiesMatchDecode"])),
 ("3064",["3044","3059"],build("3064","sealed-df94-dictionary-index-simplification.patch",[r"MA3064 exact gram profiles=5",r"^--- PASS: TestDF16NativePrimedLifecycle",r"^--- PASS: TestDF25ResidualRoundTrip"])),
 ("3066",["3062"],[("raw/vector-proof.txt",r"exact fixture blobs 3/3",1),("raw/binaries.txt",r"go1.27.0 [0-9a-f]{64}$",5),("raw/retest-summary.json",r'"completed": true',1)]),
 ("3067",["3046","3049","3055","3057","3060","3063","3064"],build("3067","sealed-df94-comprehensive-audit-release.patch",[r"MA2998 official archive signed=36",r"MA3057 exact seeded streams=25",r"MA3060 exact reach controls=3080",r"MA3063 exact stock frames and reconstruction=12",r"MA3064 exact gram profiles=5",r"^--- PASS: TestDF92LooseInventoryConcurrentPublish"])+[("raw/compose.log",r"Exact semantic inverse to MA3046",1)]),
 ("3068",["3067"],[("raw/timing.log",r"MA3068 exact signed HTTP pages=",1),("raw/timing.log",r"MA3068_PAIR",175)]),
 ("3069",["3067"],[("raw/timing.log",r"MA3069 exact held/new generations",1),("raw/timing.log",r"MA3069 exact signed controls=18",1),("raw/timing.log",r"MA3069_PAIR",36)]),
 ("3070",["3068"],build("3070","sealed-df94-list-iterator-scratch.patch",[r"MA3070 exact iterator seeks=1206",r"^--- PASS: TestDF68ListObjectsV2MatchesIncumbent",r"^--- PASS: TestListObjectsV2_PaginationNoDuplicateOrSkipWithDelimiter"])),
 ("3071",["3067"],[("raw/matrix.log",r"MA3071 exact comparator pairs=132617",1),("raw/matrix.log",r"^BenchmarkMA3071/.*ns/op",150)]),
 ("3072",["3069"],[("raw/timing.log",r"MA3072 exact concurrent signed lists=8640 writes=1008",1),("raw/timing.log",r"MA3072_PAIR",36),("raw/race.log",r"MA3072 exact concurrent signed lists=1440 writes=168",1)]),
 ("3073",["3067"],[("raw/replay.log",r"MA3073 exact returned pages=",1),("raw/replay.log",r"MA3073_PAIR",36)]),
 ("3074",["3071"],[("raw/matrix.log",r"MA3074 exact comparator pairs=132617",1),("raw/matrix.log",r"^BenchmarkMA3074/.*ns/op",180)]),
 ("3075",["3072"],build("3075","sealed-df94-list-first-seek-outside-lock.patch",[r"MA3075 real first page wait left mutation lock available",r"^--- PASS: TestDF68ListObjectsV2MatchesIncumbent",r"^--- PASS: TestListObjectsV2_PaginationNoDuplicateOrSkipWithDelimiter"])),
 ("3076",["3074"],[("raw/timing.log",r"MA3076 exact signed HTTP pages=",1),("raw/timing.log",r"MA3076 exact point controls=",1),("raw/timing.log",r"MA3076_PAIR",325),("raw/timing.log",r"MA3076_POINT",50)]),
 ("3077",["3072"],[("raw/timing.log",r"MA3077 exact cold signed pages=756",1),("raw/timing.log",r"MA3077_PAIR",108),("raw/race.log",r"MA3077 exact cold signed pages=126",1)]),
 ("3078",["3073"],[("raw/replay.log",r"MA3078 exact returned pages=",1),("raw/replay.log",r"MA3078_PAIR",180)]),
 ("3079",["3077"],[("raw/timing.log",r"MA3079 exact signed bursts=768",1),("raw/race.log",r"MA3079 exact signed bursts=768",1),("raw/timing.log",r"MA3079 exact checked collisions and single failing leader",1),("raw/race.log",r"MA3079 exact checked collisions and single failing leader",1)]),
 ("3080",["3078"],[("raw/replay.log",r"MA3080 exact returned pages=519516",1),("raw/replay.log",r"MA3080_PAIR",216)]),
 ("3081",["3067"],[("raw/timing.log",r"MA3081 exact signed batch responses=1025",1),("raw/timing.log",r"MA3081_PAIR",150)]),
 ("3082",["3080"],[("raw/timing.log",r"MA3082 exact signed span reads=78000",1),("raw/timing.log",r"MA3082_PAIR",200)]),
 ("3083",["3079","3075"],build("3083","sealed-df94-list-checked-first-page-fill.patch",[r"MA3083 exact checked page fills",r"MA3083 exact pending fill bound",r"^--- PASS: TestDF68ListObjectsV2MatchesIncumbent",r"^--- PASS: TestListObjectsV2_PaginationNoDuplicateOrSkipWithDelimiter"])),
 ("3084",["3081"],build("3084","sealed-df94-root-submission-completion.patch",[r"MA3084 exact grouped completion",r"^--- PASS: TestP1B_GroupCommit_LeaderPanicDoesNotStrandFollowers",r"^--- PASS: TestDF75RootGroupCut"])),
 ("3085",["3067"],[("raw/timing.log",r"MA3085 exact durable/reopen group members=",1),("raw/timing.log",r"MA3085_PAIR",60)]),
 ("3086",["3081"],[("raw/timing.log",r"MA3086 exact signed real batches=60",2),("raw/timing.log",r"MA3086_PAIR",40)]),
 ("3087",["3067","3070","3083"],build("3087","sealed-df94-portfolio-with-checked-list.patch",[r"MA3083 exact checked page fills",r"MA3070 exact iterator seeks=1206",r"MA2998 official archive signed=36",r"^--- PASS: TestDF94MatchLocalEquivalence"])+[("raw/inverse.txt",r"Exact inverse of checked namespace delta to MA3067",1)]),
 ("3088",["3082"],build("3088","sealed-df94-explicit-tiny-namespace-cache.patch",[r"MA3088 exact concurrent signed reads=512",r"^--- PASS: TestDF68ListObjectsV2MatchesIncumbent",r"^--- PASS: TestMA3088CacheBound"])),
 ("3089",["3085"],[("raw/timing.log",r"MA3089 exact durable/reopen group members=37000",1),("raw/timing.log",r"MA3089_PAIR",80)]),
 ("3090",["3067"],build("3090","sealed-df94-lean-root-commit-metadata.patch",[r"MA3090 exact wire digest=",r"^--- PASS: TestP1B_GroupCommit_LeaderPanicDoesNotStrandFollowers",r"^--- PASS: TestDF75RootGroupCut"])+[("raw/pairing.log",r"MA3090 exact wire digest=",6)]),
 ("3091",["3067"],[("raw/timing.log",r"MA3091 exact XML oracle=25",1),("raw/timing.log",r"MA3091 exact signed XML=875",1),("raw/timing.log",r"MA3091_PAIR",175)]),
 ("3092",["3067"],[("raw/matrix.log",r"MA3092 exact descriptor rosters=3072",1),("raw/matrix.log",r"^BenchmarkMA3092/.*ns/op",140)]),
 ("3093",["3084"],[("raw/retention.log",r"MA3093 exact queue-tail retention controls=27",1),("raw/retention.log",r"MA3093_CASE",27)]),
 ("3094",["3067"],[("raw/replay.log",r"MA3094_GROUP",4),("raw/replay.log",r"MA3094 exact mixed replay",4)]),
 ("3095",["3067"],[("raw/replay.log",r"MA3095_PACK",4),("raw/replay.log",r"MA3095 exact protected histories",1)]),
 ("3096",["3092"],build("3096","sealed-df94-transaction-record-roster.patch",[r"MA3096 exact authenticated members=18",r"^--- PASS: TestP1B_GroupCommit_LeaderPanicDoesNotStrandFollowers",r"^--- PASS: TestDF75RootGroupCut"])),
 ("3097",["3067"],build("3097","sealed-df94-preflight-publication-unit.patch",[r"MA3097 exact definite-not-written guard",r"^--- PASS: TestP1B_GroupCommit_LeaderPanicDoesNotStrandFollowers",r"^--- PASS: TestDF75RootGroupCut"])),
 ("3098",["3066","3094"],[("raw/replay.log",r"MA3098 exact old stock accepts=2 fenced refusals=2",1),("raw/replay.log",r"^PASS$",1)]),
 ("3099",["3093","3044"],build("3099","sealed-df94-release-completed-root-queue-prefix.patch",[r"MA3099 actual cut complete; retired-prefix-held=false",r"^--- PASS: TestP1B_GroupCommit_LeaderPanicDoesNotStrandFollowers",r"^--- PASS: TestDF75RootGroupCut"])+[("raw/stock.log",r"MA3099 actual cut complete; retired-prefix-held=true",5)]),
 ("3100",["3044"],[("raw/matrix.log",r"MA3100 exact cut controls=20000",1),("raw/matrix.log",r"^BenchmarkMA3100/.*ns/op",140)]),
 ("3101",["3089"],[("raw/timing.log",r"MA3101 exact durable/reopen group members=46250",1),("raw/timing.log",r"MA3101_PAIR",100)]),
 ("3102",["3091"],build("3102","sealed-df94-bulk-delete-xml-reservation.patch",[r"MA3102 exact XML oracle and prefix=48",r"MA3102 exact signed XML=72",r"^--- PASS: TestDeleteObjects_HistoryPruneGC"])),
 ("3103",["3100"],[("raw/matrix.log",r"MA3103 exact cut controls=20000",1),("raw/matrix.log",r"^BenchmarkMA3103/.*ns/op",140)]),
 ("3104",["3044"],[("raw/focus.log",r"MA3104 exact live graph epochs=12",1),("raw/race.log",r"MA3104 exact live graph epochs=12",1)]),
 ("3105",["3044"],[("raw/focus.log",r"MA3105 exact native history marks=18",1),("raw/race.log",r"MA3105 exact native history marks=18",1)]),
 ("3106",["3044"],[("raw/focus.log",r"MA3106 exact persisted graph marks=27",1),("raw/race.log",r"MA3106 exact persisted graph marks=27",1)]),
 ("3107",["3103"],build("3107","sealed-df94-bounded-one-scan-root-cut.patch",[r"MA3107 exact bounded authenticated members=18",r"^--- PASS: TestP1B_GroupCommit_LeaderPanicDoesNotStrandFollowers",r"^--- PASS: TestDF75RootGroupCut"])),
 ("3108",["3044"],[("raw/focus.log",r"MA3108 exact persisted version lookups=5400 and restored bodies=3",1),("raw/race.log",r"MA3108 exact persisted version lookups=5400 and restored bodies=3",1)]),
 ("3109",["3084","3090","3096","3097","3099","3102","3107"],build("3109","sealed-df94-transaction-and-bulk-delete-portfolio.patch",[r"MA3097 exact definite-not-written guard",r"MA3099 actual cut complete; retired-prefix-held=false",r"MA3102 exact signed XML=72",r"MA3107 exact bounded authenticated members=18"])+[("raw/compose.log",r"^MA3109 stage=",7)]),
 ("3110",["3108"],[("raw/focus.log",r"MA3110 exact retained archive and successor",3),("raw/race.log",r"MA3110 exact retained archive and successor",3)]),
 ("3111",["3044"],[("raw/replay.log",r"MA3111 exact release archive page layouts=15 checked point decodes=1920",1),("raw/replay.log",r"MA3111_LANE",15)]),
 ("3112",["3105"],build("3112","sealed-df94-shared-history-graph-prefix.patch",[r"MA3112 exact history marks and unchanged report roots=6",r"^--- PASS: TestDF82GraphRepresentationRoots",r"^--- PASS: TestDF49GraphDamageWithinRotation"])),
 ("3113",["3044"],[("raw/focus.log",r"MA3113 exact applied-engine prune plans=1200",1),("raw/race.log",r"MA3113 exact applied-engine prune plans=1200",1)]),
 ("3114",["3106"],build("3114","sealed-df94-stream-persisted-history-roots.patch",[r"MA3114 exact persisted mark reports=9",r"^--- PASS: TestDF82GraphRepresentationRoots",r"^--- PASS: TestDF49GraphDamageWithinRotation"])),
 ("3115",["3109"],[("raw/replay.log",r"MA3115 exact signed batches=9 archived=18",30),("raw/replay.log",r"MA3115_BATCH",270),("raw/paired.json",r'"candidate_paired"',1)]),
 ("3116",["3108"],build("3116","sealed-df94-persisted-point-history-projection.patch",[r"MA3116 exact persisted version lookups=240 and restored bodies=3",r"MA3116 exact signed historical descriptors=5 missing=1",r"^--- PASS: TestVersions_FullLifecycleAcrossRestart"])),
 ("3117",["3044"],[("raw/focus.log",r"MA3117 exact signed batches=120",1),("raw/race.log",r"MA3117 exact signed batches=120",1)]),
 ("3118",["3116"],[("raw/focus.log",r"MA3118 exact history fields=1280 invalid suffixes=640",1),("raw/race.log",r"MA3118 exact history fields=1280 invalid suffixes=640",1)]),
 ("3119",["3113"],[("raw/focus.log",r"MA3119 exact applied-engine prune plans=960",1),("raw/race.log",r"MA3119 exact applied-engine prune plans=960",1)]),
 ("3120",["3111"],[("raw/replay.log",r"MA3120 exact release archive page layouts=6 checked point decodes=3072",1),("raw/replay.log",r"MA3120_LANE",6)]),
 ("3121",["3044"],[("raw/exact-source.log",r"MA3121 exact DF95/96 root blobs=365; DF94 unchanged roots=362",1),("raw/exact-source.log",r"zeros3.go: exact f116e8feb7e5f94ae39034b7d017d6f2b774aee7",1)]),
 ("3122",["3116","3121"],build("3122","sealed-df9596-persisted-point-history-projection.patch",[r"MA3116 exact persisted version lookups=240 and restored bodies=3",r"MA3116 exact signed historical descriptors=5 missing=1",r"^--- PASS: TestDF95FirstSearch"])),
 ("3123",["3121"],[("raw/focus.log",r"MA3123 exact applied and reopened outcomes=6",1),("raw/race.log",r"MA3123 exact full option graphs=2 and no leftover roster",1)]),
 ("3124",["3121"],[("raw/focus.log",r"MA3124 exact verified program graphs=3",1),("raw/race.log",r"MA3124 exact stored and reopened outcomes=3",1)]),
 ("3125",["3121"],[("raw/focus.log",r"MA3125 exact background authoritative reads=96",1),("raw/race.log",r"MA3125 exact background authoritative reads=96",1)]),
 ("3126",["3117","3121"],build("3126","sealed-df9596-typed-describe-dispatch.patch",[r"MA3126 exact signed native envelopes=2 v1 descriptors=12",r"^--- PASS: TestFB08NativeControlSignedAndBounded",r"^--- PASS: TestAuthorityNativeClosureTransferAndInterruption"])),
 ("3127",["3121"],[("raw/focus.log",r"MA3127 exact full option graphs=4 holding controls=",1),("raw/race.log",r"MA3127 exact full option graphs=4 holding controls=",1)]),
 ("3128",["3110","3122"],[("raw/focus.log",r"MA3128 exact signed archived lookups=4608 ordinary writes=1008",1),("raw/focus.log",r"MA3128_PAIR",48)]),
 ("3130",["3121"],[("raw/exact.log",r"MA3130 exact native ordered packing cases=774",1)]),
 ("3131",["3130"],[("raw/applied.log",r"MA3131_LANE",4),("raw/applied.log",r"^PASS$",1)]),
 ("3132",["3121"],[("raw/focus.log",r"MA3132 exact inventory binding cases=8",1),("raw/race.log",r"MA3132 exact inventory binding cases=8",1),("raw/race.log",r"^--- PASS: TestFB07PhysicalRepairPublicationCut",1)]),
 ("3133",["3121"],[("raw/focus.log",r"MA3133 exact modeled donor uses=384",1),("raw/race.log",r"MA3133 exact modeled donor uses=384",1),("raw/race.log",r"^--- PASS: TestFB07TargetedPhysicalRepair",1)]),
 ("3134",["3112","3114","3121"],build("3134","sealed-df9596-checked-history-roots.patch",[r"MA3112 exact history marks and unchanged report roots=6",r"MA3114 exact persisted mark reports=9 small=3 wide=6",r"^--- PASS: TestDF82GraphRepresentationRoots"])),
 ("3135",["3121"],[("raw/focus.log",r"MA3135 exact native graph arms=4",1),("raw/race.log",r"MA3135 exact native graph arms=4",1)]),
 ("3136",["3120","3127"],[("raw/focus.log",r"MA3136 exact held-out graph comparisons=8",1),("raw/focus.log",r"MA3136_LANE",8)]),
 ("3137",["3121"],[("raw/focus.log",r"MA3137 exact scrub and reopen lanes=2",1),("raw/race.log",r"MA3137 exact scrub and reopen lanes=2",1)]),
 ("3138",["3121"],[("raw/focus.log",r"MA3138 exact second-pass graph pairs=3",1),("raw/race.log",r"MA3138 exact second-pass graph pairs=3",1)]),
 ("3139",["3121"],[("raw/focus.log",r"MA3139 exact real joint planner pairs=2",1),("raw/race.log",r"MA3139 exact real joint planner pairs=2",1)]),
 ("3140",["3125"],[("raw/focus.log",r"MA3140 exact signed foreground ranges=576",1),("raw/focus.log",r"MA3140_LANE",8)]),
 ("3141",["3121","3132"],build("3141","sealed-df9596-bounded-repair-inventory.patch",[r"MA3132 exact inventory binding cases=8",r"MA3141 valid binding",r"^--- PASS: TestFB07PhysicalRepairPublicationCut"])),
 ("3142",["3119","3121"],[("raw/focus.log",r"MA3142 exact real release plans=192",1),("raw/focus.log",r"MA3142_LANE",48)]),
 ("3143",["3133"],[("raw/focus.log",r"MA3143 exact modeled donor sequence events=192",1),("raw/race.log",r"MA3143 exact modeled donor sequence events=192",1),("raw/race.log",r"^--- PASS: TestFB07PhysicalRepairPublicationCut",1)]),
 ("3144",["3121"],[("raw/focus.log",r"MA3144 exact whole-source materializations=14",1),("raw/race.log",r"MA3144 exact whole-source materializations=14",1)]),
 ("3145",["3135","3121"],build("3145","sealed-df9596-repeat-cdc-pricing.patch",[r"MA3145 exact staged/existing CDC comparisons=8",r"^--- PASS: TestDF24PlanCacheExact"])),
 ("3146",["3136","3127"],build("3146","sealed-df9596-release-warm-plan-scratch.patch",[r"MA3146 exact held-out graph comparisons=8",r"^--- PASS: TestDF53PredictedTrialsExact"])),
 ("3147",["3137","3121"],[("raw/focus.log",r"MA3147 exact signed member bodies=72",1),("raw/race.log",r"MA3147 exact signed member bodies=72",1)]),
 ("lr861",["3121"],[("raw/replay.json",r'"exact_gate_cases": 16384',1),("raw/replay.json",r'"Unique"',10)]),
 ("3148",["3121","3123"],[("raw/manifest.tsv",r"^three/build/.*	0\.[0-9]+\.0	[0-9a-f]{64}	[0-9]+$",8),("raw/measurements.txt",r"MA3148_RESULT",3)]),
 ("3149",["3121"],[("raw/focus.log",r"MA3149 exact partitioned joint planner pairs=2",1),("raw/race.log",r"MA3149 exact partitioned joint planner pairs=2",1)]),
 ("3150",["3121"],[("raw/focus.log",r"MA3150 canonical diagnostic oracle cases=32",1),("raw/focus.log",r"MA3150 canonical native prefix passes=16",1),("raw/race.log",r"MA3150 canonical native prefix passes=16",1)]),
 ("lr863",["3137"],[("raw/completion-model.json",r'"window_2w": 864',1),("raw/completion-model.json",r'"global": 864',1)]),
 ("3151",["3121","3141"],[("raw/focus.log",r"MA3151 exact paired staging lanes=2",1),("raw/race.log",r"MA3151 exact paired staging lanes=2",1),("raw/race.log",r"arm=local-lazy .* repeat_staged=0 failed_whole_proof_staged=0",1)]),
 ("3152",["3121","3137"],[("raw/focus.log",r"MA3152 exact native allocation captures=54",1),("raw/race.log",r"MA3152 exact native allocation captures=54",1),("raw/race.log",r"MA3137 exact scrub and reopen lanes=2",1)]),
 ("lr864",["3137"],[("raw/coverage.json",r'"single_cut_trials": 896',1),("raw/coverage.json",r'"verified_multi_cut_boundaries": 1389',1)]),
 ("3153",["3121","lr864"],[("raw/focus.log",r"MA3153 exact native membership cases=3",1),("raw/race.log",r"MA3153 exact native membership cases=3",1)]),
 ("3154",["3119","3121","3142"],[("raw/focus.log",r"MA3154 exact release plans=324",1),("raw/race.log",r"MA3154 exact release plans=324",1),("raw/race.log",r"MA3154 protected decoder controls=3",1)]),
 ("3155",["3121","3143"],[("raw/focus.log",r"MA3155 exact real donor lanes=2",1),("raw/race.log",r"MA3155 exact real donor lanes=2",1),("raw/race.log",r"^--- PASS: TestFB07PhysicalRepairPublicationCut",1)]),
 ("lr865",["3121"],[("raw/copy.json",r'"exact_copies": 42',1),("raw/copy.json",r'"short_exits": 4',1)]),
 ("3156",["3131","3144"],[("raw/replay.log",r"MA3156 exact real whole-source outputs=135",1),("raw/replay.log",r"MA3156_LANE",45)]),
 ("lr866",["lr861"],[("raw/fixtures.json",r'"exact_db_snapshots": 18',1),("raw/replay.json",r'"exact_gate_cases": 16384',1),("raw/holdout.json",r'"matched_in_all_layouts"',4)]),
 ("3157",["3122","3126","3134","3141","3145","3146"],build("3157","sealed-df9596-independent-audit-portfolio.patch",[r"MA3116 exact persisted version lookups=240",r"MA3126 exact signed native envelopes=2",r"MA3114 exact persisted mark reports=9",r"MA3112 exact history marks and unchanged report roots=6",r"MA3132 exact inventory binding cases=8",r"MA3145 exact staged/existing CDC comparisons=8",r"MA3146 exact held-out graph comparisons=8",r"^--- PASS: TestFB07PhysicalRepairPublicationCut"])+[("raw/compose.log",r"MA3157 exact components=6 merged_semantic_spans=22",1)]),
 ("3158",["3121","3147"],[("raw/focus.log",r"MA3158 exact whole-member proofs=18",1),("raw/race.log",r"MA3158 exact whole-member proofs=18",1),("raw/race.log",r"MA3147 exact signed member bodies=72",1)]),
 ("3159",["3149"],[("raw/focus.log",r"MA3159 exact forecast controls=192",1),("raw/race.log",r"MA3159 exact partitioned current arms=6",1)]),
 ("3160",["3151"],build("3160","sealed-df9596-lazy-local-repair-stage.patch",[r"MA3151 exact paired staging lanes=2",r"MA3160 exact remote staging controls=2",r"^--- PASS: TestFB07PhysicalRepairPublicationCut"])),
 ("3161",["3152"],build("3161","sealed-df9596-scrub-worker-proof-scratch.patch",[r"MA3152 exact native allocation captures=54",r"MA3137 exact scrub and reopen lanes=2",r"^--- PASS: TestFB07PhysicalRepairPublicationCut"])),
 ("3162",["3155"],build("3162","sealed-df9596-last-use-donor-cache.patch",[r"MA3155 exact real donor lanes=2",r"^--- PASS: TestFB07PhysicalRepairPublicationCut"])),
 ("3163",["3156"],[("raw/profile.log",r"MA3163 exact fully profiled materializations=2",1),("raw/buckets.log",r"MA3163 exact aggregated same-stack bytes=786432",1),("raw/profile.log",r"MA3163_LANE",3)]),
 ("3164",["lr865"],[("raw/focus.log",r"MA3164 exact whole repair runs=21",1),("raw/focus.log",r"MA3164_LANE",21)]),
 ("3165",["3158"],[("raw/native.log",r"MA3165 exact complete verification passes=60",1),("raw/native.log",r"MA3165_LANE",60),("raw/paired.json",r'"replay_only_gate"',4)]),
 ("3166",["3153"],[("raw/reapply.txt",r"MA3166 exact owner docs blob de5f5fbab4ce3d1c919e4d284bf084c8b00271fc",1),("operations-scrub-cursor.patch",r"^\+### Scrubbing sealed packs$",1)]),
 ("3167",["3164"],[("raw/focus.log",r"MA3167 exact independent whole repairs=18",1),("raw/focus.log",r"MA3164_LANE",18),("raw/paired.json",r'"rounds": 6',1)]),
 ("3168",["3158","3165"],[("raw/native.log",r"MA3168 exact shaped scrub passes=75",1),("raw/paired.json",r'"grouped_rounds"',5)]),
 ("3169",["3148"],[("raw/native.log",r"MA3169 exact reopened optimizer output",1),("raw/native.log",r"nonzero_locality=",4)]),
 ("lr867",[],[("raw/synthetic.json",r'"stationary_plan"',18)]),
 ("3170",["3158","lr867"],[("raw/native.log",r"MA3147 exact signed member bodies=72",1),("raw/ranges.txt",r"^ordinal=",12)]),
 ("3171",["3160"],[("raw/native.log",r"MA3171 signed exact profiles=",2),("raw/native.log",r"MA3171 wide arm=",12)]),
 ("3172",["3154"],build("3172","sealed-df9596-protected-prune-plan.patch",[r"MA3172 applied exact history candidate=false",r"MA3172 applied exact history candidate=true",r"^--- PASS: TestPrune_CrashBoundaries",r"^--- PASS: TestPrune_SnapshotSurvivesPruneThenGC"])),
 ("3173",["3154"],[(phase,r"MA3173 exact signed historic snapshot",2)for phase in ["raw/native.log","raw/race.log"]]),
 ("3174",["3169"],[("raw/measurements.txt",r"MA3174_RESULT",3)]),
 ("3175",["3171"],[("raw/measurements.txt",r"MA3175_RESULT",3)]),
 ("lr868",[],[("raw/measurements.json",r'"stock_key_charge"',5)]),
 ("3176",["3156"],[("raw/native.log",r"MA3176 exact packed footprint",2),("raw/reuse.json",r'"model_hits"',8)]),
 ("3177",["3173"],build("3177","sealed-df9596-retained-version-point.patch",[r"MA3177 exact retained signed replies=240",r"^--- PASS: TestVersions_FullLifecycleAcrossRestart"])),
 ("3178",["3174"],[("raw/measurements.txt",r"MA3178_RESULT",6)]),
 ("3179",["3175"],[("raw/measurements.txt",r"MA3179_RESULT",18),("raw/paired.json",r'"compact/reference"',6)]),
 ("3180",["3176"],[("raw/native.log",r"MA3180 exact materializations=20",1),("raw/native.log",r"MA3180_LANE",20)]),
 ("3181",["3179"],build("3181","sealed-df9596-compact-snapshot-session-ids.patch",[r"MA3181 exact signed descriptor comparisons=67 paged=false",r"MA3181 exact signed descriptor comparisons=67 paged=true",r"^--- PASS: TestFB02_SnapshotSessionBounds"])+[("raw/fuzz.log",r"^PASS$",1),("raw/fuzz-reapply.log",r"MA3181 exact companion round trip",1),("snapshot-index-fuzz-accessor.patch",None,1)]),
 ("3182",["3180"],[("raw/native.log",r"MA3182 exact materializations=36",1),("raw/native.log",r"MA3182_LANE",24)]),
 ("3183",["3182"],build("3183","sealed-df9596-bounded-background-piece-cache.patch",[r"MA3183 exact whole readers=3 signed foreground=1"])),
 ("lr869",["3176"],[("raw/model.json",r'"peak_payload"',456)]),
 ("lr870",["lr868"],[("raw/native.log",r"LR870 exact dataset=",4),("raw/native.log",r"LR870_LANE",96)]),
 ("3184",["lr870"],[("raw/measurements.txt",r"MA3184_RESULT",16)]),
 ("3185",["3184"],[("raw/measurements.txt",r"MA3185_RESULT",16)]),
 ("3186",["3181","3184"],build("3186","sealed-df9596-compact-snapshot-index-guard.patch",[r"MA3186 exact native keys=29126 signed replies=19",r"MA3186 exact stock fallback keys=64",r"MA3186 exact stock fallback keys=8192"])),
 ("3187",["3185"],build("3187","sealed-df9596-snapshot-open-portable-digest.patch",[r"MA3187 exact portable frame and signed responses=7 paged=false",r"MA3187 exact portable frame and signed responses=7 paged=true"])),
 ("3188",["3184"],[("raw/measurements.txt",r"MA3188_RESULT",3),("raw/focus.log",r"MA3188 signed missing page refused; exact reproof and independent leases",1),("raw/race.log",r"MA3188 signed missing page refused; exact reproof and independent leases",1)]),
 ("3189",["3186","3188"],[("raw/measurements.txt",r"MA3189_RESULT",12),("raw/focus.log",r"MA3189 three concurrent legacy",1),("raw/race.log",r"MA3189 three concurrent legacy",1)]),
 ("3190",["3187","3188"],[("raw/measurements.txt",r"MA3190_RESULT",24),("raw/focus.log",r"^--- PASS: TestMA3190TreatedMetadataControls",1),("raw/race.log",r"MA3190_RESULT",1)]),
 ("lr871",["3121"],[("raw/measurements.txt",r"LR871 family=",6)]),
 ("3191",["3121"],[("raw/measurements.txt",r"MA3191_RESULT",16),("raw/race.log",r"^--- PASS: TestMA3191StandardWarmCache",1)]),
 ("3192",["3189","3187"],build("3192","sealed-df9596-paged-session-index-reproof.patch",[r"MA3192 exact signed replies=48",r"MA3192 small and legacy use stock"])+[("reverse-df9596-paged-session-index-reproof.patch",None,1),("raw/reapply.log",r"MA3192 exact forward and inverse",1)]),
 ("lr872",["3121"],[("raw/trace.log",r"LR872 scope=",10),("raw/trace.json",None,1),("raw/fixed-trace.json",r'"known_sizes"',8)]),
 ("3193",["lr872"],[("raw/measurements.txt",r"MA3193_RESULT",12),("raw/proof.log",r"^--- PASS: TestMA3193NativeBoundedScopes",1)]),
 ("3194",["3192"],[(phase,r"MA3194 exact signed recovered frame",1) for phase in ["raw/focus.log","raw/race.log"]]),
 ("3195",["3191"],build("3195","sealed-df9596-plan-cache-reader-reuse.patch",[r"MA3195 exact independently decoded payloads=288"])+[(phase,r"^--- PASS: TestDF96PlanCachePooledWriter",1) for phase in ["raw/focus.log","raw/race.log"]]+[("reverse-df9596-plan-cache-reader-reuse.patch",None,1),("raw/reapply.log",r"MA3195 exact forward and inverse",1)]),
 ("lr873",["lr872"],[("raw/measurements.txt",r"LR873_COMPARE",1),("raw/measurements.txt",r"LR873 rechecked=",2),("raw/proof.log",r"^--- PASS: TestLR873RealCacheBlocks",1)]),
 ("lr874",["lr873"],[("raw/measurements.txt",r"LR874 phase=",9),("raw/proof.log",r"LR874 exact repeat graphs=4",1)]),
 ("3196",["3195"],[(phase,r"^--- PASS: TestDF28",4)for phase in ["raw/focus.log","raw/race.log"]]),
 ("lr875",["lr873"],[("raw/proof.log",r"^LR875_RESULT",16),("raw/paired.json",r'"elapsed_ns"',2),("raw/fixture-receipt.sha256",r"  all$",1)]),
 ("3197",["lr873"],[(phase,r"MA3197 exact shadow graphs=24",1)for phase in ["raw/focus.log","raw/race.log"]]+[("raw/measurements.txt",r"MA3197_RESULT",24)]),
 ("lr876",["lr875"],[(phase,r"^LR876_RESULT",36)for phase in ["raw/gc-100.log","raw/gc-off.log"]]),
 ("3198",["3197"],[(phase,r"MA3198 exact shadow graphs=54",1)for phase in ["raw/focus.log","raw/race.log"]]+[("raw/measurements.txt",r"MA3198_RESULT",54)]),
 ("lr877",["lr873"],[("raw/extent-replay.json",r'"measured_inputs": 169',1),("raw/extent-replay.json",r'"covered":',10)]),
 ("3199",["3195","lr873"],[(phase,r"MA3199 exact shadow graphs=54",1)for phase in ["raw/focus.log","raw/race.log"]]+[("raw/measurements.txt",r"MA3199_RESULT",54)]),
 ("lr878",["3178","3148"],[("raw/measurements.txt",r"LR878_RESULT",6),("raw/measurements.txt",r"LR878 graph family=",2)]),
 ("3200",["3199"],[(phase,r"MA3200 exact shadow graphs=54",1)for phase in ["raw/focus.log","raw/race.log"]]+[("raw/measurements.txt",r"MA3200_RESULT",54)]),
 ("3201",["3200"],[(phase,r"MA3201 exact expired packed-reader fallback",1)for phase in ["raw/focus.log","raw/race.log"]]),
 ("lr879",["lr878"],[("raw/measurements.txt",r"LR879 family=",2),("raw/measurements.txt",r"LR873 rechecked=734",1)]),
 ("3202",["3200"],[(phase,r"MA3202 exact cut/reopen/regeneration scopes=3",1)for phase in ["raw/focus.log","raw/race.log"]]),
 ("3203",["3186","3187","3192","3195"],build("3203","sealed-df9596-snapshot-and-cache-reader-portfolio.patch",[r"MA3203 exact compact index proof",r"MA3186 exact native keys=29126",r"MA3192 exact signed replies=48",r"MA3195 exact independently decoded payloads=288",r"MA3187 exact portable frame and signed responses=7 paged=false",r"MA3187 exact portable frame and signed responses=7 paged=true"])+[("reverse-df9596-snapshot-and-cache-reader-portfolio.patch",None,1),("raw/reapply.log",r"MA3203 exact forward and inverse",1),("raw/fuzz-companion.txt",r"MA3203 exact fuzz companion forward",1),("snapshot-index-fuzz-accessor.patch",None,1),("reverse-snapshot-index-fuzz-accessor.patch",None,1)]),
 ("3204",["3121"],[("raw/measurements.txt",r"MA3204_RESULT",48),("raw/focus.log",r"MA3204 exact signed copy bodies=24",2),("raw/race.log",r"^--- PASS: TestMA3204BrokenClosureStillRefused",1)]),
 ("3205",["3204"],[("raw/measurements.txt",r"MA3205_RESULT",32),("raw/focus.log",r"MA3205 exact signed copy bodies=16",2),("raw/race.log",r"^--- PASS: TestMA3205BrokenClosureStillRefused",1)]),
 ("3206",["3203"],[(phase,r"^PASS$",1)for phase in ["raw/packed.log","raw/original.log"]]),
 ("3207",["3204"],build("3207","sealed-df9596-copy-point-inventory.patch",[r"MA3207 exact point copy and restore layout=.*grouped",r"MA3207 exact point copy and restore layout=.*legacy"])+[("reverse-df9596-copy-point-inventory.patch",None,1),("raw/reapply.log",r"MA3207 exact forward and inverse",1)]),
 ("3208",["3204"],[("raw/measurements.txt",r"MA3208_RESULT",72),("raw/proof.log",r"MA3208 exact signed copy bodies=36",2)]),
 ("3209",["3205","3204"],build("3209","sealed-df9596-copy-root-sized-proof.patch",[r"MA3209 exact point copy and restore with size refusal layout=.*grouped",r"MA3209 exact point copy and restore with size refusal layout=.*legacy"])+[("reverse-df9596-copy-root-sized-proof.patch",None,1),("raw/reapply.log",r"MA3209 exact forward and inverse",1)]),
 ("3210",["3200","3201"],[(phase,r"MA3210 exact generation fences=3",1)for phase in ["raw/focus.log","raw/race.log"]]),
 ("3211",["3121"],build("3211","sealed-df9596-multipart-bounded-pages.patch",[r"^--- PASS: TestMA2410PartPagePreservesOrder",r"^--- PASS: TestMA2411ExactCursorFilter"])+[("reverse-df9596-multipart-bounded-pages.patch",None,1),("raw/reapply.log",r"MA3211 exact forward and inverse",1)]),
 ("3212",["3209"],[("raw/profile.log",r"MA3212 profile=",2),("raw/profile.log",r"MA3212 actual delta roots=",1),("raw/pin-top.txt",None,1),("raw/delta-top.txt",None,1)]),
 ("3213",["3212","3209"],[("raw/measurements.txt",r"MA3213_RESULT",72),("raw/focus.log",r"MA3213 exact signed copy readbacks=36",2),("raw/race.log",r"MA3213 exact delta roots full walker=",1)]),
]
completed=set()
output=[]
for n,deps,cert in plan:
    stage=n if n.startswith("lr") else "ma"+n
    r=[cert_file(stage,*z)for z in cert]
    exit=w/stage/"run.exit"
    prerequisites=[x for x in deps if x not in completed]
    gate = held_gate(stage) if n in {"3037","3041","3045","3047","3048","3050","3051","3053","3061"} else (False, False, False)
    if any(z[2] for z in r) or gate[2]:
        status="receipt_diverged"
    elif gate[0] and gate[1] and not prerequisites:
        status="held_by_gate"
    elif all(z[0] and z[1] for z in r):
        status="durable_reuse"
        completed.add(n)
    elif all(z[0] for z in r) and exit.is_file() and not exit.is_symlink() and exit.read_text().strip()=="0":
        status="native_complete_unpublished"
        completed.add(n)
    elif prerequisites:
        status="waiting"
    else:
        status="eligible_missing_phases"
    item={"stage":stage,"status":status}
    if prerequisites and status=="waiting":item["waits_for"]=[x if x.startswith("lr") else "ma"+x for x in prerequisites]
    if status=="eligible_missing_phases":item["resume"]=("regenerate exact doc patch with python3 ma3166/generate.py" if n=="3166" else "bash "+stage+("/resume.sh" if n=="3148" else "/run.sh"))
    output.append(item)
if a.json:print(json.dumps(output,indent=2))
else:
    for x in output:
        print(x["stage"],x["status"],x.get("resume"," ".join(x.get("waits_for",[]))))
