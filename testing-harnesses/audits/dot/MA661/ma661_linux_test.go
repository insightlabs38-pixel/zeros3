package main

import "testing"

func TestMA661CompatibilityAcrossReceipts(t *testing.T) {
 concurrentReceipts660=true
 defer func(){concurrentReceipts660=false}()
 t.Run("persistent-restart",TestDF23DiskCacheRestart)
 t.Run("native-eviction",TestDF23DiskCacheEviction)
 t.Run("proof-seeding",TestDF55DeepVerifySeedsDiskCache)
}
