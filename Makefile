# ---------- Makefile for Sphere Project ----------
# The targets in scripts/make are the same in every Sphere layout. Targets and
# settings of this project belong here; set a variable above the include lines to
# replace its default.

include scripts/make/common.mk
include scripts/make/build.mk
include scripts/make/codegen.mk
include scripts/make/dev.mk

.PHONY: clean gen/proto gen/docs gen/all run/swag

# ---------- Generate Tools ----------
clean: ## Clean gen code and build files
	rm -rf ./api/*
	rm -rf ./internal/pkg/database/db
	rm -rf ./build/*
	rm -rf ./swagger/*

gen/proto: ## Generate proto files and run protoc plugins
	$(BUF_CLI) generate
	$(BUF_CLI) generate --template buf.binding.yaml

gen/docs: gen/proto ## Generate swagger docs
	$(SWAG_CLI) init \
		--output ./swagger/api \
		--tags api.v1 \
		--instanceName API \
		-g docs/docs.api.go \
		--parseDependency

gen/all: clean gen/docs gen/wire fmt ## Generate all code
	$(MAKE) tidy

run/swag: ## Run the swagger server
	$(INTERNAL_TOOLS) $(MODULE)/cmd/tools/docs
