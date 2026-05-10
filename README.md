# Subscriptions Service

REST-сервис для агрегации данных о подписках пользователей.

## Технологический стек

- **Go 1.24** — язык программирования
- **Gin** — HTTP-фреймворк
- **PostgreSQL 16** — основная СУБД
- **pgx v5** — PostgreSQL-драйвер
- **goose** — миграции БД
- **zap** — структурированное логирование
- **swaggo/swag** — генерация Swagger-документации
- **Docker Compose** — оркестрация контейнеров


## Конфигурация (.env)

| Переменная    | По умолчанию  | Описание                    |
|---------------|---------------|-----------------------------|
| `SERVER_PORT` | `8080`        | Порт HTTP-сервера           |
| `DB_HOST`     | `localhost`   | Хост PostgreSQL             |
| `DB_PORT`     | `5432`        | Порт PostgreSQL             |
| `DB_USER`     | `postgres`    | Пользователь БД             |
| `DB_PASSWORD` | `postgres`    | Пароль БД                   |
| `DB_NAME`     | `subscriptions` | Имя базы данных           |
| `DB_SSLMODE`  | `disable`     | Режим SSL для подключения   |

## API

### Эндпоинты

| Метод  | Путь                              | Описание                              |
|--------|-----------------------------------|---------------------------------------|
| POST   | `/api/v1/subscriptions`           | Создать подписку                      |
| GET    | `/api/v1/subscriptions`           | Получить список подписок              |
| GET    | `/api/v1/subscriptions/:id`       | Получить подписку по ID               |
| PUT    | `/api/v1/subscriptions/:id`       | Обновить подписку                     |
| DELETE | `/api/v1/subscriptions/:id`       | Удалить подписку                      |
| GET    | `/api/v1/subscriptions/total-cost`| Подсчитать суммарную стоимость        |
| GET    | `/health`                         | Health check                          |
| GET    | `/swagger/*`                      | Swagger UI                            |

### Создание подписки

```http
POST /api/v1/subscriptions
Content-Type: application/json

{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025",
  "end_date": "12-2025"
}
```

### Подсчёт суммарной стоимости

```http
GET /api/v1/subscriptions/total-cost?from=01-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba
```

Ответ:
```json
{
  "total_cost": 4800,
  "from": "01-2025",
  "to": "12-2025"
}
```

Метод учитывает пересечение периода подписки с запрашиваемым периодом. Например, если подписка начата в марте и запрашиваемый период — январь–март, считается только 1 месяц.

## Миграции

Миграции применяются автоматически при старте сервиса. Управление ручное:

```bash
# Применить все миграции
goose -dir migrations postgres "host=localhost user=postgres password=postgres dbname=subscriptions sslmode=disable" up

# Откатить последнюю
goose -dir migrations postgres "..." down
```

## Структура проекта

```
.
├── cmd/server/         # Точка входа (main.go)
├── docs/               # Swagger (генерируется swag init)
├── internal/
│   ├── config/         # Загрузка конфигурации
│   ├── handler/        # HTTP-обработчики
│   ├── middleware/      # Логирующий middleware
│   ├── model/          # Модели данных и DTO
│   ├── repository/     # Слой работы с БД
│   └── service/        # Бизнес-логика
├── migrations/         # SQL-миграции (goose)
├── .env.example        # Пример конфигурации
├── docker-compose.yml
├── Dockerfile
```
