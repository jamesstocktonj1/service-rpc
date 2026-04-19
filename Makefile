build-endpoint:
	@make build -s -C endpoint

build-service:
	@make build -s -C service

.PHONY: build build-endpoint build-service
build: build-endpoint build-service