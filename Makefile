DB_URL=postgres://postgres:Ernur_06@localhost:5432/trello_db?sslmode=disable

migrate-create:
	migrate create -ext sql -dir db/migration -seq $(name)

migrate-up:
	migrate -path db/migration -database "$(DB_URL)" -verbose up

migrate-down:
	migrate -path db/migration -database "$(DB_URL)" -verbose down