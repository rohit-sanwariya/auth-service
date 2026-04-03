MIGRATE=migrate
DB_URL=postgres://admin:password@localhost:5432/authdb?sslmode=disable

migrate-up:
	$(MIGRATE) -path migrations -database "$(DB_URL)" up

migrate-down:
	$(MIGRATE) -path migrations -database "$(DB_URL)" down 1

migrate-force:
	$(MIGRATE) -path migrations -database "$(DB_URL)" force 1