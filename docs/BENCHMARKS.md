# Reproducing benchmarks

Use a clean checkout. Run the following commands first on the baseline and then on the candidate with the same Go version, machine and power settings. Store results outside the working tree.

```sh
git rev-parse HEAD
go version
go env GOOS GOARCH
go test ./...
go test -run '^$' -bench '^Benchmark(StaticRouteGolpher|DynamicRouteParam|BodyRead|ResponseBytes)$' -benchmem -cpu 1 -count 10 . > ../baseline.txt
```

On the second run, change the output filename to `../candidate.txt`. If benchstat is installed, run `benchstat ../baseline.txt ../candidate.txt`. Report both commit IDs, CPU model, Go version, sample count and raw outputs.

| Metric | Interpretation |
| --- | --- |
| ns/op | Time per operation in the measured code path |
| B/op | Heap bytes allocated per operation |
| allocs/op | Count of heap allocations per operation |

A route benchmark does not measure network throughput. If a result varies widely, rerun on an idle host. Before comparing frameworks, match the request body, response bytes, headers, middleware and transport. Keep comparative dependencies outside the core module. No cross-framework rankings are claimed here.
