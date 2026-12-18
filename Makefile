.PHONY: vet build test-short test-e2e test-e2e-01 test-e2e-02 test-e2e-03 test-e2e-04 test-e2e-05 test-e2e-race test-e2e-cover clean

vet:
	go vet ./...

build:
	mkdir -p bin
	go build -o bin/orders-api ./cmd/api

test-short:
	go test -short -race -v ./...

test-e2e:
	go test -v -count=1 ./e2e/...

test-e2e-01:
	go test -v -count=1 ./e2e/01-inprocess-gostub

test-e2e-02:
	go test -v -count=1 ./e2e/02-inprocess-openapistub

test-e2e-03:
	go test -v -count=1 ./e2e/03-binary-gostub

test-e2e-04:
	go test -v -count=1 ./e2e/04-container-wiremock

test-e2e-05:
	go test -v -count=1 ./e2e/05-inprocess-openapistub-godog

test-e2e-race:
	go test -race -count=1 ./e2e/01-inprocess-gostub ./e2e/02-inprocess-openapistub ./e2e/05-inprocess-openapistub-godog

test-e2e-cover:
	rm -rf .coverage/e2e
	mkdir -p .coverage/e2e
	E2E_COVER_DIR=$(CURDIR)/.coverage/e2e go test -v -count=1 ./e2e/03-binary-gostub -run TestBinaryE2E
	go tool covdata percent -i=.coverage/e2e
	go tool covdata textfmt -i=.coverage/e2e -o=.coverage/e2e.out
	go tool cover -func=.coverage/e2e.out

clean:
	rm -rf .coverage bin
