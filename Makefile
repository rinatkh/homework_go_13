GO ?= go
HTTP_ADDR ?= :8080
export JWT_SECRET TOKEN_TTL BASE_URL HTTP_ADDR
TOKEN_TTL ?= 2h
BASE_URL ?= http://localhost:8080

.PHONY: run check-start test test-unit test-race fmt fmt-check vet deps ci curl-demo todo

.PHONY: help test-mocks
help:
	@echo "make run     запуск API с JWT_SECRET из окружения"
	@echo "make curl-demo     проверка HTTP во втором терминале"
	@echo "make test-mocks    тесты с подменами зависимостей"
	@echo "Проверки: make test / test-unit / test-race / vet / deps / ci"
	@echo "Форматирование: make fmt / fmt-check"
	@echo "Начало работы: make check-start / todo"
test-mocks:
	$(GO) test -count=1 -v -run 'RegisterHashesPassword|AuthMiddleware|AnotherUserGetsForbidden|UpdateConflict' ./internal/usecase/... ./internal/httpapi/...
run:
	$(GO) run ./cmd/api

check-start:
	$(GO) test ./internal/starter
	$(GO) vet ./...
	$(GO) test ./... -run '^TestStarterCompiles$$'

test:
	$(GO) test ./...

test-unit:
	$(GO) test ./internal/usecase/... ./internal/auth ./internal/httpapi/...

test-race:
	$(GO) test -race ./...

fmt:
	gofmt -w $$(find . -type f -name '*.go')

fmt-check:
	@test -z "$$(gofmt -l $$(find . -type f -name '*.go'))" || (gofmt -l $$(find . -type f -name '*.go'); exit 1)

vet:
	$(GO) vet ./...

deps:
	$(GO) list -deps ./... >/dev/null

ci: fmt-check vet deps test test-race

curl-demo:
	bash ./scripts/curl-demo.sh

todo:
	@find internal -name '*.go' -exec grep -nH '// TODO:' {} + || true
