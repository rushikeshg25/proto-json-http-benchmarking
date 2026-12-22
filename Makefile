.PHONY: client server

client:
	@echo "Running client"
	@cd client && go run .

server:
	@echo "Running server"
	@cd server && go run .
