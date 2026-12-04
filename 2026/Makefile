# Usage:
#   make run DAY=4       run day04's main (reads day04/input.txt)
#   make test DAY=4      run day04's tests
#   make test-v DAY=4    verbose tests for one day

DAYS := $(sort $(wildcard day[0-9][0-9]))

# Normalise DAY=4 / DAY=04 / DAY=day04 -> day04
ifdef DAY
  DAY_NUM := $(patsubst day%,%,$(DAY))
  DAY_DIR := day$(shell printf '%02d' $(DAY_NUM))
endif

.PHONY: help run run-all test test-v vet

help:
	@sed -n '2,7p' $(MAKEFILE_LIST) | sed 's/^# *//'

run:
ifndef DAY
	$(error DAY is required, e.g. make run DAY=4)
endif
	@cd $(DAY_DIR) && go run .

test:
ifdef DAY
	go test ./$(DAY_DIR)/...
else
	go test ./...
endif

test-v:
ifdef DAY
	go test -v ./$(DAY_DIR)/...
else
	go test -v ./...
endif

vet:
	go vet ./...
