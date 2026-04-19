build-endpoint:
	@make build -s -C endpoint

.PHONY: build build-endpoint
build: build-endpoint