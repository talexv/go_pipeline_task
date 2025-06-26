override PROJECT_ROOT := $(shell sh -c "git rev-parse --git-dir | xargs dirname")

test:
	go test -v -race go_pipeline_task/signer

format:
	golangci-lint fmt ${PROJECT_ROOT}/signer

lint:
	golangci-lint run ${PROJECT_ROOT}/signer
