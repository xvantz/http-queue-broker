APP_NAME=queue
PORT=8080

run:
	go run main.go -p $(PORT)

build:
	go build -o $(APP_NAME) main.go

start: build
	./$(APP_NAME) -p $(PORT)

clean:
	rm -f $(APP_NAME)
