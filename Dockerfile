FROM golang:1.22-alpine

WORKDIR /app
COPY go.mod ./
COPY server ./server
COPY todo ./todo

RUN go build -o /todo-api ./server

EXPOSE 8080
CMD ["/todo-api"]
