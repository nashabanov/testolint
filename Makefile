.PHONY: lint test test-cov bench

lint:
	golangci-lint run

test:
	go test ./...

test-cov:
	go test ./... -count=1 -coverpkg=./... -coverprofile=coverage.out -covermode=atomic
	go tool cover -func=coverage.out > coverage.txt
	cat coverage.txt
	# Each test binary can report the same block. Count it once across binaries.
	awk 'NR > 1 { sizes[$$1] = $$2; if ($$3 > 0) hit[$$1] = 1 } \
		END { \
			for (block in sizes) { total += sizes[block]; if (hit[block]) covered += sizes[block] } \
			if (total == 0) { print "No statements in coverage profile"; exit 1 } \
			if (covered * 100 < total * 80) { printf "Covered %d of %d statements, below the required 80%%\n", covered, total; exit 1 } \
		}' coverage.out

bench:
	go test ./analyzer -run '^$$' -bench '^BenchmarkAnalyzer$$' -benchmem $(BENCH_ARGS)
