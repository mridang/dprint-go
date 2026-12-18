.PHONY: build clean lint

PLUGIN := protofmt
OUT_DIR ?= build

build:
	mkdir -p $(OUT_DIR)
	tinygo build -o=$(OUT_DIR)/$(PLUGIN).wasm -target=wasm-unknown -scheduler=none -stack-size=128kb -no-debug -opt=2 .
	go run ../addstart/main.go $(OUT_DIR)/$(PLUGIN).wasm $(OUT_DIR)/$(PLUGIN)-fixed.wasm
	mv $(OUT_DIR)/$(PLUGIN)-fixed.wasm $(OUT_DIR)/$(PLUGIN).wasm
	cp schema.json $(OUT_DIR)/$(PLUGIN).schema.json
	@version=$$(tr -d '[:space:]' < VERSION); \
	checksum=$$(shasum -a 256 $(OUT_DIR)/$(PLUGIN).wasm | cut -d " " -f 1); \
	printf '{"schemaVersion":1,"url":"https://github.com/mridang/dprint-go/releases/download/v%s/$(PLUGIN).wasm","version":"%s","checksum":"%s"}\n' "$$version" "$$version" "$$checksum" > $(OUT_DIR)/$(PLUGIN).latest.json

clean:
	rm -rf $(OUT_DIR)

lint:
	go tool golangci-lint run
