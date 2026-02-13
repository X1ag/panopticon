# JWT + Redis + Kafka Practice

**Цель:** Простая песочница для практики с JWT, Redis, Kafka и горутинами в Go
**Подход:** Production-ready practices без оверинжиниринга
**Срок:** 3-5 дней

---

## ШАГ 1: Инфраструктура

### Docker Compose
- [X] Создать `docker-compose.yml` с Kafka (KRaft, без Zookeeper)
- [X] Добавить Redis в docker-compose
- [X] Проверить запуск: `docker-compose up -d`
- [X] Проверить подключение к Redis: `redis-cli ping`
- [X] Создать Kafka топик `events` вручную или через auto-create

**Результат:** Kafka и Redis работают локально

---

## ШАГ 2: Структура проекта

### Базовая структура
- [X] Создать `main.go` с HTTP сервером (net/http или chi/fiber)
- [X] Создать пакет `auth/` для JWT логики
- [X] Создать пакет `redis/` для клиента Redis
- [X] Создать пакет `kafka/` для producer и consumer
- [Х] Добавить `.env` файл для конфигурации (не коммитить!)

**Структура:**
```
panopticon/
├── main.go
├── auth/
│   ├── jwt.go         # Генерация/валидация токенов
│   └── middleware.go  # HTTP middleware
├── redis/
│   └── client.go      # Обертка над go-redis
├── kafka/
│   ├── producer.go    # Продюсер
│   └── consumer.go    # Консьюмер с graceful shutdown
└── docker-compose.yml
```

---

## ШАГ 3: JWT Авторизация

### 3.1 Библиотеки
- [X] Установить `github.com/golang-jwt/jwt/v5`
- [X] Установить `github.com/redis/go-redis/v9`

### 3.2 POST /login (без БД)
- [X] Хардкод проверки username/password (`admin`/`secret`)
- [X] Генерировать Access Token (TTL: 15 минут)
- [X] Генерировать Refresh Token (TTL: 7 дней)
- [] Сохранять Refresh Token в Redis: key=`refresh:{user_id}`, value=token
- [X] Возвращать оба токена клиенту в JSON

**Payload токена:**
```json
{
  "user_id": "123",
  "username": "admin",
  "exp": 1234567890
}
```

### 3.3 POST /refresh
- [X] Принимать Refresh Token из body
- [ ] Проверять его наличие в Redis
- [X] Генерировать новый Access Token
- [X] Возвращать новый Access Token

### 3.4 Middleware для защиты эндпоинтов
- [X] Парсить `Authorization: Bearer <token>` из заголовка
- [X] Валидировать подпись JWT
- [X] Проверять expiration
- [] Проверять blacklist в Redis (если токен там — отклонить)
- [X] Прокидывать `user_id` в context.Context запроса

**Результат:** `/login` и `/refresh` работают, middleware защищает эндпоинты

---

## ШАГ 4: Redis Counter + Kafka Producer

### 4.1 Redis Counter
- [ ] Установить библиотеку Kafka: `github.com/IBM/sarama`
- [ ] Эндпоинт `POST /increment` (защищен middleware)
- [ ] Инкремент счетчика в Redis: `INCR counter:{user_id}`
- [ ] Использовать атомарную операцию (INCR уже атомарен)
- [ ] Возвращать текущее значение счетчика

### 4.2 Kafka Producer
- [ ] Инициализировать Kafka producer при старте приложения
- [ ] После инкремента отправлять событие в топик `events`:
```json
{
  "event_type": "counter_incremented",
  "user_id": "123",
  "username": "admin",
  "new_value": 42,
  "timestamp": "2024-01-15T12:00:00Z"
}
```
- [ ] Обработка ошибок отправки (логировать, но не блокировать HTTP ответ)
- [ ] Graceful close producer при shutdown

**Результат:** Каждый инкремент счетчика = событие в Kafka

---

## ШАГ 5: Kafka Consumer в горутине

### 5.1 Consumer Setup
- [ ] Создать Consumer Group: `counter-consumer-group`
- [ ] Читать из топика `events`
- [ ] Запустить consumer в отдельной горутине при старте приложения
- [ ] Логировать каждое полученное сообщение (user_id, new_value)

### 5.2 Manual Commit
- [ ] НЕ использовать auto-commit
- [ ] Коммитить offset вручную после успешной обработки
- [ ] Обработка ошибок: если обработка упала — не коммитить

### 5.3 Graceful Shutdown
- [ ] Использовать `context.Context` для управления горутиной
- [ ] При получении SIGTERM/SIGINT:
  - Остановить HTTP сервер (с таймаутом 5 сек)
  - Отменить context для consumer
  - Дождаться завершения обработки текущего сообщения
  - Закрыть Kafka consumer
  - Закрыть Redis клиент

**Результат:** Consumer читает события в фоне, graceful shutdown работает

---

## ШАГ 6: Logout с Blacklist

### 6.1 POST /logout
- [ ] Защитить middleware (требуется валидный токен)
- [ ] Извлечь token из заголовка
- [ ] Добавить token (или token_id/jti) в Redis blacklist
- [ ] Key: `blacklist:{token_id}`, TTL = оставшееся время жизни токена
- [ ] Возвращать 200 OK

### 6.2 Обновить Middleware
- [ ] Перед проверкой подписи — проверить blacklist в Redis
- [ ] Если токен в blacklist → 401 Unauthorized

**Результат:** Логаут инвалидирует токен мгновенно

---

## ШАГ 7: Тестирование и отладка

### 7.1 Ручное тестирование
- [ ] `POST /login` → получить access и refresh токены
- [ ] `POST /increment` с токеном → счетчик растет
- [ ] Проверить Kafka consumer логи — видны события
- [ ] `POST /logout` → токен не работает
- [ ] `POST /refresh` → получить новый access токен

### 7.2 Race Detection
- [ ] Запустить с флагом `-race`
- [ ] Сделать 100 параллельных запросов к `/increment`
- [ ] Убедиться, что нет data races

### 7.3 Graceful Shutdown
- [ ] Запустить приложение
- [ ] Отправить несколько запросов `/increment`
- [ ] Нажать `Ctrl+C`
- [ ] Убедиться, что consumer обработал все сообщения до выхода

**Результат:** Всё работает без гонок и утечек

---

## ШАГ 8 (Бонус): Улучшения

### Опциональные улучшения (если останется время)
- [ ] Добавить structured logging (zerolog или slog)
- [ ] Endpoint `GET /counter` для чтения текущего значения
- [ ] Redis pipelining для batch операций
- [ ] Retry logic для Kafka producer (с backoff)
- [ ] Health check endpoint `/health`
- [ ] Context propagation (request_id через context)

---

## Библиотеки

```bash
go get github.com/golang-jwt/jwt/v5
go get github.com/redis/go-redis/v9
go get github.com/IBM/sarama
go get github.com/joho/godotenv  # Для .env файлов
```

---

## Чему научишься на практике

✅ Генерация и валидация JWT в Go
✅ Access + Refresh токены с Redis
✅ HTTP middleware pattern
✅ Атомарные операции в Redis (INCR)
✅ Kafka Producer: отправка событий
✅ Kafka Consumer: чтение с manual commit
✅ Goroutines и graceful shutdown
✅ Context для управления lifecycle
✅ Race detection с `-race` флагом
✅ Blacklist pattern для инвалидации токенов

---

## Текущий прогресс

**Сейчас:** Шаг 1 (нужно создать docker-compose.yml)

**Следующее действие:** Создать `docker-compose.yml` с Kafka (KRaft) и Redis
