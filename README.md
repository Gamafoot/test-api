## Запуск

1) Клонировать `git clone https://github.com/Gamafoot/test-api && cd test-api`
2) Запуск проекта `docker compose up -d --build`
3) Установить goose `go install github.com/pressly/goose/v3/cmd/goose@latest`
4) Применить миграции `goose -dir src/migrations postgres "postgres://postgres:pass@localhost:5433/postgres?sslmode=disable" up`
