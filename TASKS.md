# Panopticon - Roadmap к Production-Ready System

**Цель:** High-load distributed fraud detection + rate limiting (100k rps)

**Stack:** Go, Redis, NATS/Kafka, PostgreSQL, JWT/PASETO

**Принципы:**
- Idiomatic Go (channels, context, error handling)
- Zero race conditions
- Graceful shutdown
- Observability с самого начала

---

## 📋 PHASE 1: Foundation & Project Structure

### Task 1.1: Инициализация проекта
**Цель:** Настроить Go модуль и базовую структуру директорий

**Что делать:**
```bash
go mod init github.com/x1ag/panopticon
```

**Структура директорий:**
```
panopticon/
├── cmd/
│   └── server/          # Точка входа (main.go)
├── internal/
│   ├── ratelimit/       # Rate limiting логика
│   ├── fraud/           # Fraud detection
│   ├── storage/         # Redis, PostgreSQL клиенты
│   ├── auth/            # JWT/PASETO
│   └── server/          # HTTP server
├── pkg/                 # Публичные библиотеки (если нужно)
├── config/              # Конфиги (yaml/env)
├── migrations/          # DB migrations
├── docker-compose.yml   # Локальная разработка
├── Makefile            # Удобные команды
└── .env.example        # Пример переменных окружения
```

**Вопросы для размышления:**
- Почему `internal/` а не просто корневые пакеты?
- Зачем отдельно `cmd/` и `internal/`?

**Критерий выполнения:**
- `go mod init` выполнен
- Созданы все директории
- Есть базовый `cmd/server/main.go` с `package main` и `func main()`

---

### Task 1.2: Конфигурация (Config Pattern)
**Цель:** Сделать type-safe конфигурацию из env переменных

**Что делать:**
Создай `internal/config/config.go`:
```go
type Config struct {
    Server   ServerConfig
    Redis    RedisConfig
    Postgres PostgresConfig
    NATS     NATSConfig
    Auth     AuthConfig
}

type ServerConfig struct {
    Host         string
    Port         int
    ReadTimeout  time.Duration
    WriteTimeout time.Duration
    IdleTimeout  time.Duration
}

// ... остальные конфиги
```

Используй библиотеку для парсинга env: `github.com/kelseyhightower/envconfig` или `github.com/caarlos0/env`

**Вопросы:**
- Почему Duration, а не int для таймаутов?
- Зачем валидация конфига при старте?
- Что если Redis URL невалидный - когда лучше упасть: при старте или при первом запросе?

**Критерий выполнения:**
- Конфиг парсится из env переменных
- Есть валидация обязательных полей
- Если конфиг невалидный - приложение падает при старте с понятной ошибкой

---

### Task 1.3: Structured Logging
**Цель:** Настроить логгер (slog или zerolog)

**Что делать:**
Используй `log/slog` (встроенный в Go 1.21+) или `github.com/rs/zerolog`

**Требования:**
- JSON формат для production
- Structured fields (не просто строки)
- Разные уровни (debug, info, warn, error)
- Request ID в каждом логе

**Пример:**
```go
logger.Info("rate limit checked",
    "user_id", userID,
    "ip", clientIP,
    "allowed", true,
    "remaining", remaining,
)
```

**Вопросы:**
- Почему structured logging лучше чем `fmt.Printf()`?
- Зачем request_id в логах?

**Критерий выполнения:**
- Настроен глобальный логгер
- Логи в JSON формате
- Можно менять уровень логирования через конфиг

---

## 📋 PHASE 2: Rate Limiter Core

### Task 2.1: Дизайн интерфейса Rate Limiter
**Цель:** Определить контракт rate limiter (interface)

**Что делать:**
Создай `internal/ratelimit/ratelimit.go`:

```go
package ratelimit

import (
    "context"
    "time"
)

// Result содержит результат проверки rate limit
type Result struct {
    Allowed    bool          // Разрешён ли запрос
    Remaining  int64         // Сколько запросов осталось
    RetryAfter time.Duration // Через сколько можно повторить (если !Allowed)
    ResetAt    time.Time     // Когда обнулится счётчик
}

// Limiter проверяет rate limits
type Limiter interface {
    // Allow проверяет, можно ли пропустить запрос для ключа
    // key - идентификатор (user_id, ip, etc)
    // limit - максимум запросов
    // window - временное окно (например, 1 минута)
    Allow(ctx context.Context, key string, limit int64, window time.Duration) (*Result, error)
}
```

**Вопросы:**
- Почему `context.Context` первый параметр?
- Зачем возвращать `Remaining` и `ResetAt`? (подсказка: HTTP headers)
- Что если Redis недоступен - как обработать ошибку? (fail closed!)

**Критерий выполнения:**
- Интерфейс определён
- Добавлены комментарии (godoc style)

---

### Task 2.2: Redis Client Wrapper
**Цель:** Обернуть Redis клиент с retry логикой и graceful shutdown

**Что делать:**
Создай `internal/storage/redis.go`:

Используй `github.com/redis/go-redis/v9`

**Требования:**
- Connection pool (настраиваемый размер)
- Health check (ping)
- Context-aware операции
- Graceful shutdown

**Вопросы:**
- Почему connection pool важен для 100k rps?
- Какой размер pool оптимален? (подсказка: зависит от latency к Redis)
- Зачем retry логика? Когда НЕ надо делать retry?

**Критерий выполнения:**
- Redis клиент инициализируется с конфигом
- Есть метод `Close()` для graceful shutdown
- Есть health check метод

---

### Task 2.3: Sliding Window Counter - Lua Script
**Цель:** Написать атомарный Lua скрипт для Redis

**Что делать:**
Создай `internal/ratelimit/scripts/sliding_window.lua`:

```lua
-- KEYS[1] = rate limit key (например "ratelimit:user:123")
-- KEYS[2] = rate limit key для предыдущего окна
-- ARGV[1] = текущий timestamp (секунды)
-- ARGV[2] = window size (секунды)
-- ARGV[3] = limit (макс запросов)

-- TODO: Реализуй алгоритм sliding window counter
-- 1. Получи счётчик текущего окна
-- 2. Получи счётчик предыдущего окна
-- 3. Вычисли weighted count
-- 4. Проверь, не превышен ли лимит
-- 5. Если нет - инкрементируй счётчик
-- 6. Установи TTL на ключи
-- 7. Верни: allowed (1/0), remaining, reset_at
```

**Почему Lua?**
- Атомарность (весь скрипт выполняется как одна транзакция)
- Нет race conditions
- Меньше round-trips к Redis

**Вопросы:**
- Почему нельзя сделать это через несколько Redis команд из Go?
- Что будет если два запроса придут одновременно?
- Зачем TTL на ключи?

**Критерий выполнения:**
- Lua скрипт написан и прокомментирован
- Понимаешь каждую строчку

---

### Task 2.4: Реализация Sliding Window Limiter
**Цель:** Имплементировать интерфейс Limiter

**Что делать:**
Создай `internal/ratelimit/sliding_window.go`:

```go
type SlidingWindowLimiter struct {
    redis  *redis.Client
    script *redis.Script // Твой Lua скрипт
    logger *slog.Logger
}

func NewSlidingWindowLimiter(redis *redis.Client, logger *slog.Logger) *SlidingWindowLimiter {
    script := redis.NewScript(luaScript)
    return &SlidingWindowLimiter{...}
}

func (l *SlidingWindowLimiter) Allow(ctx context.Context, key string, limit int64, window time.Duration) (*Result, error) {
    // TODO:
    // 1. Вычисли текущее и предыдущее окно (округление по времени)
    // 2. Выполни Lua скрипт через script.Run()
    // 3. Распарси результат
    // 4. Обработай ошибки (если Redis недоступен - fail closed!)
    // 5. Залогируй результат (structured log)
}
```

**Вопросы:**
- Как обработать `context.Canceled`? (подсказка: проверяй `ctx.Err()`)
- Что если `script.Run()` вернул ошибку - что вернёшь? (fail closed!)
- Зачем логировать каждую проверку? (observability)

**Критерий выполнения:**
- Метод `Allow()` реализован
- Обработаны все ошибки
- Логи пишутся с правильными полями
- Покрыто unit тестами (мокируем Redis)

---

## 📋 PHASE 3: HTTP Server Foundation

### Task 3.1: HTTP Server с Graceful Shutdown
**Цель:** Настроить HTTP сервер который gracefully завершается

**Что делать:**
Создай `internal/server/server.go`:

```go
type Server struct {
    config     config.ServerConfig
    limiter    ratelimit.Limiter
    logger     *slog.Logger
    httpServer *http.Server
}

func (s *Server) Start() error {
    // TODO: Запусти http.Server
}

func (s *Server) Shutdown(ctx context.Context) error {
    // TODO: Graceful shutdown
    // 1. Останови приём новых соединений
    // 2. Дождись завершения активных запросов (с timeout)
    // 3. Закрой ресурсы
}
```

В `cmd/server/main.go`:
```go
func main() {
    // 1. Загрузи конфиг
    // 2. Инициализируй logger
    // 3. Подключись к Redis
    // 4. Создай rate limiter
    // 5. Создай HTTP server
    // 6. Запусти server в отдельной горутине
    // 7. Слушай OS сигналы (SIGINT, SIGTERM)
    // 8. При сигнале - graceful shutdown
}
```

**Паттерн graceful shutdown:**
```go
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

<-sigChan // блокируемся до сигнала
logger.Info("shutting down gracefully...")

ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

if err := server.Shutdown(ctx); err != nil {
    logger.Error("shutdown failed", "error", err)
}
```

**Вопросы:**
- Почему важен graceful shutdown?
- Что будет если просто убить процесс (kill -9)?
- Зачем timeout при shutdown?
- Почему buffer size 1 у sigChan?

**Критерий выполнения:**
- Сервер стартует на порту из конфига
- При Ctrl+C происходит graceful shutdown
- В логах видно "shutting down" и "shutdown complete"

---

### Task 3.2: Middleware Chain
**Цель:** Создать middleware для логирования, request ID, recovery

**Что делать:**
Создай `internal/server/middleware/`:

**1. Request ID Middleware:**
```go
// Генерирует уникальный ID для каждого запроса
// Добавляет в context и в response header
func RequestID(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        requestID := generateID() // можно uuid или короткий random string
        ctx := context.WithValue(r.Context(), "request_id", requestID)
        w.Header().Set("X-Request-ID", requestID)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

**2. Logging Middleware:**
```go
// Логирует каждый запрос с latency
func Logging(logger *slog.Logger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()

            // Response writer wrapper чтобы поймать status code
            wrapped := wrapResponseWriter(w)

            next.ServeHTTP(wrapped, r)

            duration := time.Since(start)

            logger.Info("request completed",
                "method", r.Method,
                "path", r.URL.Path,
                "status", wrapped.Status(),
                "duration_ms", duration.Milliseconds(),
                "request_id", r.Context().Value("request_id"),
            )
        })
    }
}
```

**3. Recovery Middleware:**
```go
// Ловит panic и возвращает 500 вместо падения сервера
func Recovery(logger *slog.Logger) func(http.Handler) http.Handler {
    // TODO: отлови panic, залогируй stack trace, верни 500
}
```

**Вопросы:**
- Почему порядок middleware имеет значение?
- Что будет если Recovery не первый в цепочке?
- Зачем request_id в каждом middleware?

**Критерий выполнения:**
- Все три middleware работают
- Порядок: Recovery → RequestID → Logging → твой handler
- Логи содержат request_id

---

### Task 3.3: Rate Limit Middleware
**Цель:** Применить rate limiter к HTTP запросам

**Что делать:**
Создай `internal/server/middleware/ratelimit.go`:

```go
func RateLimit(limiter ratelimit.Limiter, config RateLimitConfig) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // TODO:
            // 1. Извлеки ключ для rate limit (IP или user_id из JWT)
            // 2. Вызови limiter.Allow()
            // 3. Если !Allowed - верни 429 Too Many Requests
            // 4. Добавь rate limit headers в response:
            //    X-RateLimit-Limit
            //    X-RateLimit-Remaining
            //    X-RateLimit-Reset
            //    Retry-After (если 429)
            // 5. Если allowed - пропусти дальше
        })
    }
}
```

**Извлечение ключа:**
```go
func extractRateLimitKey(r *http.Request) string {
    // Сначала пытаемся взять user_id из JWT (если есть)
    // Если нет - используем IP

    // Получить IP (учитывая X-Forwarded-For за прокси):
    ip := r.Header.Get("X-Forwarded-For")
    if ip == "" {
        ip = r.Header.Get("X-Real-IP")
    }
    if ip == "" {
        ip = r.RemoteAddr
    }
    return "ip:" + ip
}
```

**Вопросы:**
- Почему rate limit по IP опасен? (NAT, VPN)
- Что лучше: per-IP или per-user?
- Что если пользователь за NAT с 1000 других пользователей?
- Зачем возвращать Retry-After header?

**Критерий выполнения:**
- Middleware блокирует при превышении лимита
- Правильные HTTP headers
- Status code 429 с понятным body (JSON)

---

## 📋 PHASE 4: Fraud Detection (Velocity Checks)

### Task 4.1: Определить Rules Engine интерфейс
**Цель:** Спроектировать систему правил для fraud detection

**Что делать:**
Создай `internal/fraud/rules.go`:

```go
// Event - событие которое проверяем
type Event struct {
    UserID    string
    IP        string
    Action    string // "login", "transaction", "api_call"
    Metadata  map[string]interface{}
    Timestamp time.Time
}

// Decision - результат проверки
type Decision struct {
    Allowed bool
    Reason  string
    Score   float64 // риск score (0.0 - 1.0)
    Rules   []string // какие правила сработали
}

// Detector проверяет события на fraud
type Detector interface {
    Check(ctx context.Context, event Event) (*Decision, error)
}

// Rule - одно правило проверки
type Rule interface {
    Name() string
    Check(ctx context.Context, event Event) (bool, float64, error)
}
```

**Примеры правил:**
- Velocity: >10 login попыток за минуту
- Geo: логин с нового IP в другой стране за 1 час
- Time: активность в необычное время для юзера
- Device: новый device fingerprint

**Вопросы:**
- Почему float64 для score, а не просто bool?
- Зачем возвращать какие правила сработали?
- Как комбинировать несколько правил? (weighted score)

**Критерий выполнения:**
- Интерфейсы определены
- Придумал минимум 3 правила для имплементации

---

### Task 4.2: Velocity Rule (Redis)
**Цель:** Реализовать правило "слишком много действий за период"

**Что делать:**
Создай `internal/fraud/rules/velocity.go`:

```go
type VelocityRule struct {
    redis     *redis.Client
    action    string // какое действие трекаем ("login")
    threshold int    // макс количество
    window    time.Duration
}

func (r *VelocityRule) Check(ctx context.Context, event Event) (bool, float64, error) {
    if event.Action != r.action {
        return true, 0.0, nil // правило не применимо
    }

    key := fmt.Sprintf("velocity:%s:%s:%s", event.Action, event.UserID, event.IP)

    // TODO:
    // 1. Используй Redis INCR + EXPIRE
    // 2. Получи текущий счётчик
    // 3. Если > threshold - suspicious
    // 4. Вычисли score (например, count / threshold)
}
```

**Redis команды:**
```go
// Можно использовать pipeline для атомарности:
pipe := redis.Pipeline()
incr := pipe.Incr(ctx, key)
pipe.Expire(ctx, key, window)
_, err := pipe.Exec(ctx)
count := incr.Val()
```

**Вопросы:**
- Почему INCR + EXPIRE, а не просто SET?
- Что если между INCR и EXPIRE произойдёт ошибка?
- Зачем Pipeline?

**Критерий выполнения:**
- Правило детектит >threshold действий
- Работает корректно при параллельных запросах
- Unit тесты с мок Redis

---

### Task 4.3: Fraud Detector с композицией правил
**Цель:** Создать detector который запускает все правила

**Что делать:**
Создай `internal/fraud/detector.go`:

```go
type CompositeDetector struct {
    rules  []Rule
    logger *slog.Logger
}

func (d *CompositeDetector) Check(ctx context.Context, event Event) (*Decision, error) {
    decision := &Decision{
        Allowed: true,
        Score:   0.0,
        Rules:   []string{},
    }

    // TODO:
    // 1. Запусти все правила (можно параллельно через errgroup!)
    // 2. Собери scores
    // 3. Если хотя бы одно правило вернуло false - блокируем
    // 4. Score = weighted average или max(scores)
    // 5. Залогируй результат

    return decision, nil
}
```

**Параллельный запуск правил (errgroup):**
```go
import "golang.org/x/sync/errgroup"

g, ctx := errgroup.WithContext(ctx)

for _, rule := range d.rules {
    rule := rule // capture loop variable!
    g.Go(func() error {
        allowed, score, err := rule.Check(ctx, event)
        // TODO: собери результаты (нужен mutex для decision!)
        return err
    })
}

if err := g.Wait(); err != nil {
    return nil, err
}
```

**Вопросы:**
- Зачем `rule := rule` в цикле? (ВАЖНО!)
- Почему нужен mutex при обновлении decision из горутин?
- Что если одно правило долго выполняется?
- Зачем `errgroup.WithContext()`? Что если одно правило вернуло ошибку?

**Критерий выполнения:**
- Detector запускает все правила
- Параллельное выполнение без race conditions
- Корректная обработка ошибок
- Проверь race detector: `go test -race`

---

## 📋 PHASE 5: Authentication (JWT/PASETO)

### Task 5.1: Выбор: JWT или PASETO?
**Цель:** Понять разницу и выбрать

**JWT проблемы:**
- Алгоритмическая путаница (алгоритм в токене!)
- Уязвимость `alg: none`
- Нужно правильно выбрать алгоритм (HS256 vs RS256)

**PASETO (Platform-Agnostic SEcurity TOkens):**
- Нет выбора алгоритма (один правильный для каждой версии)
- v4 использует libsodium (безопаснее)
- Local (symmetric) и Public (asymmetric) modes

**Рекомендация:** PASETO v4 local (для single-service) или public (для distributed)

**Что почитать:**
- https://github.com/o1egl/paseto (Go библиотека)

**Вопрос для тебя:** У тебя один сервис или несколько? Если несколько - нужен public mode.

---

### Task 5.2: Auth Service
**Цель:** Реализовать создание и верификацию токенов

**Что делать:**
Создай `internal/auth/paseto.go`:

```go
type TokenService struct {
    key    []byte
    expiry time.Duration
}

type Claims struct {
    UserID string
    Email  string
    Roles  []string
}

func (s *TokenService) Generate(claims Claims) (string, error) {
    // TODO: сгенерируй PASETO token
}

func (s *TokenService) Verify(token string) (*Claims, error) {
    // TODO: верифицируй и распарси токен
}
```

**Вопросы:**
- Где хранить ключ? (env variable, secrets manager)
- Как ротировать ключи без downtime?
- Зачем TTL на токенах?

**Критерий выполнения:**
- Токены генерируются и верифицируются
- Expired токены отклоняются
- Unit тесты

---

### Task 5.3: Auth Middleware
**Цель:** Защитить endpoints с помощью токенов

**Что делать:**
Создай `internal/server/middleware/auth.go`:

```go
func RequireAuth(tokenService *auth.TokenService) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // TODO:
            // 1. Извлеки токен из Authorization header (Bearer token)
            // 2. Верифицируй токен
            // 3. Если невалидный - 401 Unauthorized
            // 4. Если валидный - добавь claims в context
            // 5. Пропусти дальше
        })
    }
}
```

**Критерий выполнения:**
- Middleware блокирует без токена
- Claims доступны в handlers через context
- Rate limit теперь работает по user_id из токена

---

## 📋 PHASE 6: PostgreSQL (Rules & Logs)

### Task 6.1: Database Schema
**Цель:** Спроектировать таблицы для правил и логов

**Что делать:**
Создай `migrations/001_initial_schema.sql`:

```sql
-- Таблица правил fraud detection
CREATE TABLE fraud_rules (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    type VARCHAR(50) NOT NULL, -- 'velocity', 'geo', 'time'
    config JSONB NOT NULL,      -- конфиг правила
    enabled BOOLEAN DEFAULT true,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Таблица логов fraud events
CREATE TABLE fraud_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(255),
    ip VARCHAR(45),
    action VARCHAR(50),
    decision VARCHAR(20), -- 'allowed', 'blocked'
    score FLOAT,
    rules_triggered TEXT[],
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_fraud_logs_user_id ON fraud_logs(user_id);
CREATE INDEX idx_fraud_logs_created_at ON fraud_logs(created_at);

-- Таблица rate limit rules
CREATE TABLE rate_limit_rules (
    id SERIAL PRIMARY KEY,
    endpoint VARCHAR(255) NOT NULL,
    limit_per_minute INT NOT NULL,
    limit_per_hour INT NOT NULL,
    enabled BOOLEAN DEFAULT true
);
```

**Вопросы:**
- Зачем JSONB для config?
- Почему BIGSERIAL для fraud_logs? (высокая нагрузка)
- Какие ещё индексы нужны?
- Как партицировать fraud_logs по времени для performance?

**Критерий выполнения:**
- Миграции созданы
- Схема логичная и масштабируемая

---

### Task 6.2: Repository Pattern
**Цель:** Создать слой доступа к БД

**Что делать:**
Создай `internal/storage/postgres.go`:

```go
type FraudRepository interface {
    SaveLog(ctx context.Context, log FraudLog) error
    GetRules(ctx context.Context) ([]FraudRule, error)
}

type fraudRepo struct {
    db *sql.DB
}

func (r *fraudRepo) SaveLog(ctx context.Context, log FraudLog) error {
    // TODO: INSERT в fraud_logs
    // Используй prepared statement для безопасности
}
```

Используй `github.com/jackc/pgx/v5` (лучше стандартного database/sql)

**Вопросы:**
- Почему prepared statements?
- Зачем connection pool для PostgreSQL?
- Когда использовать транзакции?

**Критерий выполнения:**
- CRUD операции работают
- Используется context для cancellation
- Connection pool настроен

---

### Task 6.3: Async Logging (не блокируем request)
**Цель:** Логировать в БД асинхронно чтобы не добавлять latency

**Что делать:**
Создай `internal/fraud/async_logger.go`:

```go
type AsyncLogger struct {
    repo   FraudRepository
    queue  chan FraudLog
    logger *slog.Logger
}

func NewAsyncLogger(repo FraudRepository, bufferSize int) *AsyncLogger {
    al := &AsyncLogger{
        repo:  repo,
        queue: make(chan FraudLog, bufferSize),
    }

    go al.worker() // запускаем воркер

    return al
}

func (al *AsyncLogger) worker() {
    for log := range al.queue {
        ctx := context.Background() // отдельный контекст, не завязан на request
        if err := al.repo.SaveLog(ctx, log); err != nil {
            al.logger.Error("failed to save fraud log", "error", err)
        }
    }
}

func (al *AsyncLogger) Log(log FraudLog) {
    select {
    case al.queue <- log:
        // успешно добавили в очередь
    default:
        // очередь переполнена - дропаем (или логируем warning)
    }
}

func (al *AsyncLogger) Shutdown(ctx context.Context) error {
    close(al.queue) // закрываем канал
    // TODO: дождись пока воркер обработает все логи
}
```

**Вопросы:**
- Почему buffered channel?
- Какой оптимальный размер буфера?
- Что будет если очередь переполнена? (back pressure!)
- Как gracefully остановить воркер?
- Зачем отдельный context в worker, а не передавать request context?

**Критерий выполнения:**
- Логи не блокируют HTTP requests
- При переполнении очереди - дропаем с warning
- Graceful shutdown дожидается записи всех логов

---

## 📋 PHASE 7: Event Streaming (NATS/Kafka)

### Task 7.1: Выбор: NATS или Kafka?
**Цель:** Понять когда что использовать

**NATS:**
- Легковесный, быстрый
- At-most-once delivery (может потерять сообщение)
- JetStream для persistence (at-least-once)
- Проще в деплое

**Kafka:**
- At-least-once / exactly-once delivery
- Persistence по дефолту (log-based)
- Тяжелее, сложнее
- Лучше для audit logs

**Рекомендация:**
- Для fraud events где важна гарантия доставки - Kafka
- Для real-time оповещений где можно потерять - NATS

**Выбери что хочешь попробовать.**

---

### Task 7.2: Event Producer
**Цель:** Публиковать fraud events в очередь

**Что делать (пример для NATS):**
Создай `internal/events/producer.go`:

```go
type EventProducer interface {
    PublishFraudEvent(ctx context.Context, event FraudEvent) error
}

type natsProducer struct {
    conn   *nats.Conn
    logger *slog.Logger
}

func (p *natsProducer) PublishFraudEvent(ctx context.Context, event FraudEvent) error {
    data, err := json.Marshal(event)
    if err != nil {
        return err
    }

    return p.conn.Publish("fraud.events", data)
}
```

**Вопросы:**
- Что если NATS недоступен?
- Нужен ли retry?
- Как протестировать?

**Критерий выполнения:**
- События публикуются
- Обработаны ошибки
- Graceful shutdown для NATS connection

---

### Task 7.3: Event Consumer (отдельный сервис)
**Цель:** Создать consumer который слушает fraud events

**Что делать:**
Создай `cmd/consumer/main.go`:

```go
func main() {
    // TODO:
    // 1. Подключись к NATS
    // 2. Подпишись на "fraud.events"
    // 3. При получении события - обработай (например, залогируй, отправь alert)
    // 4. Graceful shutdown
}
```

**Обработка сообщений:**
```go
sub, err := conn.Subscribe("fraud.events", func(msg *nats.Msg) {
    var event FraudEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        logger.Error("failed to unmarshal event", "error", err)
        return
    }

    // Обработай event
    logger.Info("fraud event received", "user_id", event.UserID, "decision", event.Decision)
})
```

**Вопросы:**
- Что если обработка сообщения упала с panic?
- Как делать retry failed messages?
- Зачем отдельный сервис consumer?

**Критерий выполнения:**
- Consumer получает события
- Graceful shutdown с Drain()

---

## 📋 PHASE 8: Observability & Monitoring

### Task 8.1: Prometheus Metrics
**Цель:** Добавить метрики для мониторинга

**Что делать:**
Используй `github.com/prometheus/client_golang/prometheus`

**Метрики:**
```go
var (
    requestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total HTTP requests",
        },
        []string{"method", "endpoint", "status"},
    )

    requestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request latency",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "endpoint"},
    )

    rateLimitChecks = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "rate_limit_checks_total",
            Help: "Rate limit check results",
        },
        []string{"result"}, // "allowed" or "blocked"
    )

    fraudDetections = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "fraud_detections_total",
            Help: "Fraud detection results",
        },
        []string{"decision", "rule"},
    )
)
```

**Endpoint для Prometheus:**
```go
http.Handle("/metrics", promhttp.Handler())
```

**Критерий выполнения:**
- Метрики собираются
- Доступны на `/metrics`
- Grafana dashboard (опционально)

---

### Task 8.2: Health Check Endpoint
**Цель:** Endpoint для проверки health сервиса

**Что делать:**
```go
func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
    defer cancel()

    health := map[string]string{
        "status": "ok",
    }

    // Проверь зависимости
    if err := s.redis.Ping(ctx).Err(); err != nil {
        health["redis"] = "down"
        health["status"] = "degraded"
    } else {
        health["redis"] = "up"
    }

    if err := s.db.PingContext(ctx); err != nil {
        health["postgres"] = "down"
        health["status"] = "degraded"
    } else {
        health["postgres"] = "up"
    }

    statusCode := http.StatusOK
    if health["status"] != "ok" {
        statusCode = http.StatusServiceUnavailable
    }

    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(health)
}
```

**Вопросы:**
- Зачем timeout на health check?
- Что если Redis down - должен ли сервис падать?
- Как Kubernetes использует health checks? (liveness vs readiness)

**Критерий выполнения:**
- `/health` endpoint работает
- Проверяет все зависимости
- Правильный status code

---

## 📋 PHASE 9: Load Testing & Optimization

### Task 9.1: Load Test Setup
**Цель:** Нагрузочное тестирование с помощью k6 или vegeta

**Что делать:**
Создай `loadtest/script.js` (для k6):

```javascript
import http from 'k6/http';
import { check, sleep } from 'k6';

export let options = {
    stages: [
        { duration: '30s', target: 100 },  // ramp up
        { duration: '1m', target: 1000 },  // 1k rps
        { duration: '30s', target: 0 },    // ramp down
    ],
};

export default function() {
    let res = http.get('http://localhost:8080/api/test');

    check(res, {
        'status is 200': (r) => r.status === 200,
        'latency < 100ms': (r) => r.timings.duration < 100,
    });

    sleep(0.01); // 100 rps per VU
}
```

**Запуск:**
```bash
k6 run loadtest/script.js
```

**Что смотреть:**
- P95, P99 latency
- Error rate
- Throughput
- CPU/Memory usage

**Критерий выполнения:**
- Выдерживает 10k rps без ошибок
- P95 latency < 50ms
- Нашёл узкие места (Redis latency? DB queries?)

---

### Task 9.2: Profiling & Optimization
**Цель:** Найти bottlenecks с помощью pprof

**Что делать:**
Добавь pprof endpoints:
```go
import _ "net/http/pprof"

// В твоём сервере:
go func() {
    http.ListenAndServe("localhost:6060", nil)
}()
```

**Профилирование:**
```bash
# CPU profile
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# Memory profile
go tool pprof http://localhost:6060/debug/pprof/heap

# Goroutine profile (ищем goroutine leaks)
go tool pprof http://localhost:6060/debug/pprof/goroutine
```

**Частые проблемы:**
- Много аллокаций (используй sync.Pool)
- JSON encoding/decoding (можно использовать easyjson)
- Reflect в hot path
- Mutex contention

**Вопросы:**
- Что такое CPU bound vs IO bound?
- Когда имеет смысл оптимизировать аллокации?
- Зачем sync.Pool?

**Критерий выполнения:**
- Нашёл самые медленные функции
- Оптимизировал hot paths
- Уменьшил аллокации

---

## 📋 PHASE 10: Production Readiness

### Task 10.1: Docker & Docker Compose
**Цель:** Контейнеризация

**Что делать:**
Создай `Dockerfile`:
```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /server cmd/server/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
COPY --from=builder /server /server
EXPOSE 8080
CMD ["/server"]
```

Создай `docker-compose.yml`:
```yaml
version: '3.8'
services:
  panopticon:
    build: .
    ports:
      - "8080:8080"
    environment:
      - REDIS_URL=redis:6379
      - POSTGRES_URL=postgres://user:pass@postgres:5432/panopticon
    depends_on:
      - redis
      - postgres

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: panopticon
      POSTGRES_USER: user
      POSTGRES_PASSWORD: pass
    ports:
      - "5432:5432"
```

**Критерий выполнения:**
- `docker-compose up` запускает весь стек
- Сервис работает

---

### Task 10.2: CI/CD (GitHub Actions)
**Цель:** Автоматизация тестов и сборки

**Что делать:**
Создай `.github/workflows/ci.yml`:
```yaml
name: CI
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.22'
      - run: go test -race -coverprofile=coverage.out ./...
      - run: go vet ./...

  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: golangci/golangci-lint-action@v3
```

**Критерий выполнения:**
- CI проходит на каждом пуше
- Тесты с race detector
- Linter проверяет код

---

### Task 10.3: Documentation
**Цель:** README с архитектурой и API docs

**Что делать:**
- Архитектурная диаграмма (можно mermaid)
- API endpoints документация (Swagger/OpenAPI)
- Инструкция по запуску

---

## 🎯 Финальный чеклист

После выполнения всех задач, у тебя должно быть:

- [ ] Production-ready rate limiter (100k rps capable)
- [ ] Fraud detection с velocity checks
- [ ] Graceful shutdown
- [ ] Structured logging
- [ ] Prometheus metrics
- [ ] Health checks
- [ ] Authentication (JWT/PASETO)
- [ ] Async event streaming (NATS/Kafka)
- [ ] Load tested и профилированный
- [ ] Контейнеризирован
- [ ] CI/CD настроен
- [ ] Нет race conditions (go test -race проходит)
- [ ] Понимание КАЖДОЙ строчки кода

---

## Как работать с этими задачами:

1. **Не спеши.** Каждая задача - это урок.
2. **Задавай вопросы.** Если что-то непонятно - спрашивай.
3. **Думай о trade-offs.** Каждое решение имеет последствия.
4. **Тестируй race conditions:** `go test -race ./...`
5. **Бенчмарки:** `go test -bench=. -benchmem`
6. **Code review:** После каждой задачи - показывай мне код, я буду критиковать.

Поехали ломать production! 🚀
