build:
	@go build -o bin/fs
	
run: build
	@./bin/fs
	
dev:
	go run .