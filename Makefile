GO ?= go
BASE ?= origin/main
SEC_EVIDENCE ?= $(firstword $(wildcard ../security-remediation/tools/sec-evidence/sec_evidence.py) .sec-evidence-tool/tools/sec-evidence/sec_evidence.py)

.PHONY: run build test lint docker sec-evidence

run:
	$(GO) run ./cmd/server

build:
	$(GO) build -o bin/charging-session-svc ./cmd/server

test:
	$(GO) test ./...

lint:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	$(GO) vet ./...

docker:
	docker build -t charging-session-svc:local .

sec-evidence:
	@test -f $(SEC_EVIDENCE) || git clone -q --depth 1 https://github.com/Taher13/security-remediation .sec-evidence-tool
	python3 $(SEC_EVIDENCE) --base $(BASE)
