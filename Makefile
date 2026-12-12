.PHONY: up down watch test dashboard verify e2e
up:
	docker compose up --build -d
watch:
	docker compose --profile monitoring up --build -d
down:
	docker compose --profile monitoring down
dashboard:
	cd frontend && npm ci && npm run build
test:
	go test -race ./...
verify: test dashboard
	go vet ./...
	docker compose config --quiet
e2e:
	python3 tests/e2e.py
