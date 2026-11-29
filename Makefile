.PHONY: build test fmt fmt-check vet check generate clean

BINARY := gentfvars
JSON_FILES := $(wildcard testdata/*.json)

build:
	go build -o $(BINARY) .

# Generate a .tfvars file beside every testdata JSON file. Answers yes when a
# .tfvars file is already there so the whole set is regenerated.
generate: build
	@set -e; \
	for json in $(JSON_FILES); do \
		printf 'yes\n' | ./$(BINARY) --json="$$json"; \
	done

test:
	go test ./...

fmt:
	gofmt -w .

fmt-check:
	@out="$$(gofmt -l .)"; \
	if [ -n "$$out" ]; then \
		echo "gofmt needed on:"; \
		echo "$$out"; \
		exit 1; \
	fi

vet:
	go vet ./...

check: fmt-check vet test

clean:
	rm -f $(BINARY)
