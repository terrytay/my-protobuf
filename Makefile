GO_MODULE := github.com/terrytay/my-protobuf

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

.PHONY: protoc
protoc:
	protoc --go_out=. --go_opt=module=$(GO_MODULE) \
		--go-grpc_out=. --go-grpc_opt=module=$(GO_MODULE) \
		proto/basic/*.proto \
		proto/job/*.proto \
		proto/jobsearch/*.proto \
		proto/software/*.proto

.PHONY: protoc

.PHONY: build
build: protoc tidy
