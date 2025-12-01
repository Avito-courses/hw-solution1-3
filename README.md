Поднять БД локально
```docker-compose up -d```

Пинг http://127.0.0.1:3005/ping

Запустить миграции
```bash

# Загружаем переменные из .env. Там лежит $DATABASE_URL
set -a
source .env
set +a

goose -dir=migrations postgres "$DATABASE_URL" up
```