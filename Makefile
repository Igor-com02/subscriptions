include .env
export


service-run:
	@go run main.go

server-deploy:
	docker compose up -d server_container

server-undeploy:
	docker compose down server_container

migrate-up:
	migrate -path migrations -database ${CONN_STRING} up

migrate-down:
	migrate -path migrations -database ${CONN_STRING} down