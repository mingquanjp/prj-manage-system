.PHONY: help dev build run migrate-up migrate-down migrate-version migrate-reset seed test fmt tidy check
.PHONY: verify verify-repo verify-go verify-web verify-contracts verify-tools

help: ## Liệt kê các lệnh có sẵn
	@grep -E '^[a-zA-Z_-]+:.*## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

dev: ## Chạy server ở chế độ phát triển
	go run ./cmd/server

build: ## Biên dịch binary vào ./bin/ai-staffing
	go build -o bin/ai-staffing ./cmd/server

migrate-up: ## Áp dụng toàn bộ migration còn thiếu
	go run ./cmd/migrate up

migrate-down: ## Lùi lại một bước (cần APP_ENV=dev tường minh)
	go run ./cmd/migrate down

migrate-version: ## Xem phiên bản schema hiện tại
	go run ./cmd/migrate version

migrate-reset: ## Rollback toàn bộ rồi tạo lại (cần APP_ENV=dev tường minh)
	go run ./cmd/migrate down-all && go run ./cmd/migrate up

seed: ## Nạp dữ liệu mẫu (cần APP_ENV=dev tường minh)
	go run ./cmd/seed

test: ## Chạy test Go mặc định, không bật integration
	go test ./... -count=1

fmt: ## Ghi định dạng vào mã nguồn Go
	go fmt ./...

tidy: ## Cập nhật go.mod và go.sum
	go mod tidy

check: verify-go ## Chỉ kiểm tra Go, không chạy fmt hoặc tidy

verify: verify-repo verify-go verify-contracts verify-web verify-tools ## Kiểm tra tổng hợp, không chạy DB hay browser

verify-repo: ## Kiểm tra harness, nguồn và diff chưa stage
	node --test scripts/check-harness.test.mjs
	node scripts/check-harness.mjs
	git diff --check

verify-go: ## Vet, test và build Go, không bật integration
	go vet -mod=readonly ./...
	go test -mod=readonly ./... -count=1
	go build -mod=readonly ./...

verify-contracts: ## Kiểm tra tĩnh OpenAPI và Swagger
	node --test scripts/check-*-contract.test.mjs scripts/check-swagger.test.mjs

verify-web: verify-repo ## Kiểm tra repo và frontend, build ghi web/dist
	cd web && pnpm check:app

verify-tools: ## Test Python cho dev runner, guard DB và Jira giả
	python3 -B -m unittest discover -s scripts -p 'test_*.py'
	python3 -B -m unittest discover -s scripts/authdb
	python3 -B -m unittest discover -s scripts/jira
