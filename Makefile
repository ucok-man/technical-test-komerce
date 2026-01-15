# Include .env if exists
-include .env.*

# ------------------------------------------------------------------ #
#                               HELPERS                              #
# ------------------------------------------------------------------ #

## help: print this help message
.PHONY: help
help:
	@echo 'Usage:'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^//'


# ------------------------------------------------------------------ #
#                             API SCRIPT                             #
# ------------------------------------------------------------------ #
## run/scs: run solution scs (Sort Characters)
.PHONY: run/scs
run/scs:
	@go run ./cmd/scs

## run/psbb: run solution PSBB (Pembatasan Sosial Berskala Besar) 
.PHONY: run/psbb
run/psbb:
	go run ./cmd/psbb


## test: run all test verbose with coverage
.PHONY: test
test:
	@echo 'runing test...'
	@go test -v -cover ./...

## test/doc: run all test with gotestdox
.PHONY: test/doc
test/doc:
	@echo 'runing test...'
	@gotestdox -v -cover ./...
