# F45: recheck decoded numeric arrays against DF139
Owner reference: research/next 8c8941471b643db3f833a6246fb3f0795041c396, engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Independent pass; unchanged owner engine.
Prior unit 108 evaluated explicit typed transforms against DF135. Rerun identical six actual scientific value arrays (development and holdout) with DF139's native packnum codec enabled. Native pack construction uses original exact bytes and identical 64 KiB logical record geometry in each comparison. Charge physical pack and exact recipe, not original NetCDF container size.
 
| Holdout | Static raw | Explicit typed transform | Native numeric raw |
|---|---:|---:|---:|
| ERSST | 2,218,355 | 1,927,114 | 1,854,150 |
| NCEP | 2,402,825 | 2,146,451 | 1,892,416 |
| RASM | 1,847,707 | 1,818,655 | 1,708,647 |

Native numeric reduces packed+recipe bytes by 16.4%, 21.2%, 7.5% respectively; development rows confirm the direction. Raw native numeric selects codec11 for 64/59/60 records respectively (see receipts for exact histograms); transformed records select no codec11. Whole decoded bit patterns and sampled native selected ranges exact in all 24 arms. Read/encode CPU recorded, not claimed as a stable speedup.
 
Resolution: DF139 supersedes the standalone F45 typed transform for these decoded numeric value arrays. Do not introduce that duplicate format. Original-container byte-exact reconstruction and mixed structured fields still need distinct evaluation. Reproduce with unit 108's pinned acquisition and extraction, then compile this test with exact owner zeros3.go and run TestBacklogArray120 using the same fixture directory. See test for fixture environment variable. 
