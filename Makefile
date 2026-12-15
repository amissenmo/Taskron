.PHONY: dev-api dev-web build test up seed admin doctor
dev-api:   ## run the API against a local PostgreSQL (reads backend/.env)
	cd backend && go run ./cmd/server -env .env
dev-web:   ## Angular dev server with /api proxy to :8080
	cd frontend && npm start
doctor:    ## check that the API and web server are both answering
	@printf 'api :8080 -> '; curl -s -o /dev/null -w '%{http_code}\n' http://localhost:8080/api/health || true
	@printf 'web :4200 -> '; curl -s -o /dev/null -w '%{http_code}\n' http://localhost:4200/ || true
	@printf 'login     -> '; curl -s -o /dev/null -w '%{http_code}\n' -X POST http://localhost:4200/api/auth/login -H 'Content-Type: application/json' -d '{"username":"admin","password":"Demo@12345"}' || true
	@echo 'expected: api=200  web=200  login=200 (or 400 for a wrong password)'
build:
	cd frontend && npx ng build && cd ../backend && CGO_ENABLED=0 go build -o ../dist/crm-server ./cmd/server && rm -rf ../dist/web && cp -r ../frontend/dist/frontend/browser ../dist/web
test:
	cd backend && go test ./...
up:
	docker compose up -d --build
seed:
	docker compose run --rm app -seed
admin:
	docker compose run --rm app -create-admin
