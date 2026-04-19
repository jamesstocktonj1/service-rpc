generate:
	@echo "Generating service bindings..."
	@wkg wit fetch
	@componentize-go --ignore-toml-files bindings --output gen --pkg-name service-rpc/service/gen 

build: generate
	@echo "Building service..."
	@wkg wit fetch
	@componentize-go --wit-path ./wit --world service --world sdk build --output ../build/service.wasm