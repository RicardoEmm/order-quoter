GOARCH ?= arm64
FUNCTIONS := $(notdir $(wildcard cmd/*))

.PHONY: build build-one clean

build:
	@for f in $(FUNCTIONS); do $(MAKE) --no-print-directory build-one FN=$$f || exit 1; done
	@echo "zips in /build"

build-one:
	@test -n "$(FN)" || (echo "Use: make one FN=<cmd folder>"; exit 1)
	@test -d cmd/$(FN) || (echo "cmd/$(FN) not exists"; exit 1)
	@echo "-> $(FN)"
	@mkdir -p build/$(FN)
	@GOOS=linux GOARCH=$(GOARCH) CGO_ENABLED=0 go build -tags lambda.norpc -o build/$(FN)/bootstrap ./cmd/$(FN)
	@rm -f build/$(FN).zip
	@cd build/$(FN) && zip -q ../$(FN).zip bootstrap

clean:
	rm -rf build
