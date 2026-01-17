migrate-up:
	env $$(cat .env | grep -v '^#' | xargs) tern migrate --migrations ./internal/store/pgstore/migrations --config ./internal/store/pgstore/migrations/tern.conf

migrate-down:
	env $$(cat .env | grep -v '^#' | xargs) tern migrate --destination -1 --migrations ./internal/store/pgstore/migrations --config ./internal/store/pgstore/migrations/tern.conf

migrate-new:
	@read -p "Migration name: " name; \
	tern new -m ./internal/store/pgstore/migrations $$name

# SQLC
sqlc-generate:
	@echo "Generating code from SQL..."
	@sqlc generate -f ./internal/store/pgstore/sqlc.yaml
