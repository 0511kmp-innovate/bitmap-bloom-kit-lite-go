# Overview — Compressed Bitmap & Bloom Cohort Store

- **Suitable Users:** Product analytics & feature-flag backends segmenting millions of users
- **Pain Point:** Storing user-segment ID lists in JSON/arrays wastes gigabytes of RAM and stalls set intersections.
- **Pipeline:** Bitmap codec → Bloom filters → cohort operators → query/storage API
- **ROI Benchmark:** Cuts cohort segmentation RAM by up to 95%
