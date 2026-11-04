.PHONY: fmt fmt-check test race vet vectors check fuzz-v2
FUZZTIME ?= 10s
FUZZPARALLEL ?= 2
fmt:
	gofmt -w internal
fmt-check:
	@test -z "$$(gofmt -l internal)" || (gofmt -l internal; exit 1)
test:
	go test ./...
race:
	go test -race ./...
vet:
	go vet ./...
vectors:
	python3 -m unittest discover -s scripts -p 'test_*.py' -v
check: fmt-check test race vet vectors
fuzz-v2:
	go test -run='^$$' -fuzz='^FuzzDecodeCanonical$$' -fuzztime=$(FUZZTIME) -parallel=$(FUZZPARALLEL) -timeout=2m ./internal/eventv2
	go test -run='^$$' -fuzz='^FuzzDecodeHeader$$' -fuzztime=$(FUZZTIME) -parallel=$(FUZZPARALLEL) -timeout=2m ./internal/segment
	go test -run='^$$' -fuzz='^FuzzDecodeRecord$$' -fuzztime=$(FUZZTIME) -parallel=$(FUZZPARALLEL) -timeout=2m ./internal/segment
	go test -run='^$$' -fuzz='^FuzzVerifyRunTail$$' -fuzztime=$(FUZZTIME) -parallel=$(FUZZPARALLEL) -timeout=2m ./internal/segment
