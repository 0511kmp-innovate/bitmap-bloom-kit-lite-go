# Contributing — Compressed Bitmap & Bloom Cohort Store

1. Preserve strict DAG layering across:
1. **Stage 1 — Bitmap codec**
2. **Stage 2 — Bloom filters**
3. **Stage 3 — cohort operators**
4. **Stage 4 — query/storage API**
2. Run `go test ./...` with zero compiler warnings before submitting PRs.
