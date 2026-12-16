.PHONY: db-up db-down db-logs api web typecheck

db-up:
	docker compose up -d db

db-down:
	docker compose down

db-logs:
	docker compose logs -f db

api:
	cd backend && go run ./cmd/server

web:
	cd frontend && bun run dev

typecheck:
	cd frontend && bunx tsc --noEmit
