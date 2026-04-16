FROM golang:1.26.1 AS build 

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY docs ./docs
COPY internal ./internal
RUN GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o /app/migrations ./cmd/migrations
RUN GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o /app/app ./cmd/api
RUN GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o /app/seed ./cmd/seed

FROM alpine:3.23 AS runtime

WORKDIR /app
COPY --from=build /app/app ./app
COPY --from=build /app/migrations ./migrations
COPY --from=build /app/seed ./seed
COPY entrypoint.sh ./entrypoint.sh
RUN chmod +x /app/app /app/migrations /app/seed /app/entrypoint.sh
EXPOSE 8080
ENTRYPOINT ["./entrypoint.sh"]
