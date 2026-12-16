FROM golang:1.27 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
RUN CGO_ENABLED=0 GOBIN=/out go install -tags='no_mysql no_sqlite3 no_clickhouse no_mssql no_libsql no_vertica no_ydb' github.com/pressly/goose/v3/cmd/goose@v3.30.2
COPY . .
RUN CGO_ENABLED=0 go build -buildvcs=false -o /out/workoutbook ./cmd

FROM alpine:3.21
WORKDIR /app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/workoutbook /app/workoutbook
COPY --from=build /out/goose /app/goose
COPY migrations /app/migrations
COPY templates /app/templates
COPY static /app/static
USER 10001:10001
EXPOSE 8080
CMD ["sh", "-c", "/app/goose -dir /app/migrations postgres \"$PG_DSN\" up && exec /app/workoutbook"]
