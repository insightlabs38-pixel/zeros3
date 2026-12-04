#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
sig='func (s *Store) planBundleSnapshotFrame(d snapshotDescriptorV1, frame []byte) (bundleSnapshotPlan, error) {'
assert a.count(sig)==1
a=a.replace(sig,sig+'''
 return s.planBundleSnapshotFrameMode(d, frame, true)
}

// Keep the original flat fallback for mostly unique inputs and for exact
// diagnostics if two native manifests claim different lengths for one hash.
func (s *Store) planBundleSnapshotFrameMode(d snapshotDescriptorV1, frame []byte, adaptive bool) (bundleSnapshotPlan, error) {''')
lo=a.index('func (s *Store) planBundleSnapshotFrameMode(')
hi=a.index('// writeBundleManifestRecords',lo); t=a[lo:hi]
start=t.index('\n\tfor _, r := range sp.refs')
stop=t.index('\n\tif sp.plan, err = planBundleChunks',start)
body="""
 var unique map[[32]byte]uint32
 var scratch []bundleChunkDesc
 conflict := false
 for _, r := range sp.refs {
  _, m, err := s.readBundleManifest(r)
  if err != nil {
   return sp, err
  }
  if sp.occurrences+int64(len(m.Chunks)) > maxBundleChunkOccurrences {
   return sp, bundleErr("snapshot references more than %d chunk occurrences", maxBundleChunkOccurrences)
  }
  sp.occurrences += int64(len(m.Chunks))
  if unique == nil {
   if sp.plan, err = appendManifestChunks(sp.plan, m); err != nil {
    return sp, err
   }
   if adaptive && len(sp.plan) >= 4096 {
    adaptive = false
    sample := make(map[[32]byte]struct{})
    for _, c := range sp.plan[:4096] { sample[c.sha] = struct{}{} }
    if len(sample) <= 1024 {
     unique = make(map[[32]byte]uint32, len(sample))
     for _, c := range sp.plan {
      if n, ok := unique[c.sha]; ok && n != c.length { conflict = true }
      unique[c.sha] = c.length
     }
     sp.plan = nil
    }
   }
  } else {
   if scratch, err = appendManifestChunks(scratch[:0], m); err != nil {
    return sp, err
   }
   for _, c := range scratch {
    if n, ok := unique[c.sha]; ok && n != c.length { conflict = true }
    unique[c.sha] = c.length
   }
  }
 }
 if conflict {
  return s.planBundleSnapshotFrameMode(d, frame, false)
 }
 if unique != nil {
  sp.plan = make([]bundleChunkDesc, 0, len(unique))
  for h, length := range unique { sp.plan = append(sp.plan,bundleChunkDesc{sha:h,length:length}) }
 }"""
a=a[:lo]+t[:start]+body+t[stop:]+a[hi:]
Path(sys.argv[2]).write_text(a)
