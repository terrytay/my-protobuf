GO_MODULE := github.com/terrytay/my-protobuf

PROTOC = protoc
PROTO_DIR = proto
OUT_DIR = protogen

# Auto-detect Google protobuf include path
PROTOBUF_GOOGLE_INCLUDE := $(shell go list -f '{{ .Dir }}' -m google.golang.org/protobuf)/src

# Find all proto files
PROTO_FILES := $(shell find $(PROTO_DIR) -name '*.proto')

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: clean
clean:
ifeq ($(OS), WINDOWS_NT)
	if exist "protogen" rd /s /q protogen
else
	rm -fR ./protogen
endif

.PHONY: protogen
protogen:
	@echo "==> Generating Go protobuf files..."
	$(PROTOC) \
		--proto_path=$(PROTO_DIR) \
		--proto_path=$(PROTOBUF_GOOGLE_INCLUDE) \
		--go_out=$(OUT_DIR) --go_opt=module=${GO_MODULE} \
		--go-grpc_out=$(OUT_DIR) --go-grpc_opt=module=${GO_MODULE} \
		$(PROTO_FILES)
	@echo "✅ Generation complete."

.PHONY: build
build: protogen tidy
