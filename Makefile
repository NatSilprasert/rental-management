.PHONY: db dev-backend dev-frontend gen migrate test

db:            ## start Postgres only
	docker compose up -d postgres

dev-backend:
	$(MAKE) -C backend dev

dev-frontend:
	cd frontend && yarn dev

gen:           ## regenerate API contract: Go swagger -> TS client/hooks
	$(MAKE) -C backend swag
	cd frontend && yarn api:gen

migrate:
	$(MAKE) -C backend migrate

test:
	$(MAKE) -C backend test
	cd frontend && yarn lint && yarn typecheck
