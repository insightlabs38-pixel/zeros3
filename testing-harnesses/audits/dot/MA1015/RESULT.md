# MA1015: residual planner assembly is not the bottleneck

With MA1009's two-probe source filtering fixed, all 60 native planner runs on jq, nginx and the shifted control stayed byte-identical. Predicting final raw fallback before making a full literal buffer saved about 1.8–3.0% total allocation on the two release pairs and effectively none on the shifted input. Reserving known bounded frame/program/hash containers alone did not materially change allocation. Wall/CPU movement overlaps A/A. Hold both; preserve their exact code without adding either to the filtered-index patch.
