# API Reference

- **Pipeline:** Bitmap codec → Bloom filters → cohort operators → query/storage API
- **Verification Strategy:** Codec roundtrips; false-positive tests; corruption and memory tests
- Every entrypoint validates finite numbers, bounded lengths, and returns explicit typed errors rather than crashing.
