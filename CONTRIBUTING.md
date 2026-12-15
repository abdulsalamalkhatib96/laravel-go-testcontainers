# Contributing

Use Go 1.27 and a trusted Docker daemon. Run the checks in README, gofmt, go vet -tags integration ./... and govulncheck ./... before opening a change. Include a regression test for failure paths. Keep credentials out of diagnostics. A new engine needs an exact reviewed image, authenticated protocol probe, rollback coverage and a live Linux CI job.

For startup measurements use disposable Linux runners and record CPU, RAM, Docker version and image cache state. Compare one test per fresh instance with multiple namespaced subtests sharing one parent. Record elapsed time, peak container count, peak memory and failures across runs. Never clear a shared image cache for a benchmark.

No tag until required CI, release notes, clean consumer verification and explicit maintainer approval. Keep experimental adapter changes documented separately.
