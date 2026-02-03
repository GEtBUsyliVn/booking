# Meeting Room Booking Service

## Описание проекта

REST API сервис для бронирования переговорных комнат с автоматической проверкой доступности и фоновыми задачами. Проект демонстрирует API-first подход, работу с PostgreSQL через чистый SQL, продвинутые паттерны многопоточности и observability в Go.

## Технологический стек

- **Go 1.21+**
- **Chi router** - HTTP маршрутизация
- **PostgreSQL** - основная БД (чистый SQL, без ORM)
- **OpenAPI 3.0** - спецификация API
- **oapi-codegen** - генерация кода из OpenAPI
- **Prometheus** - метрики

## Архитектура сервиса

```
cmd/
  api/          - точка входа API сервера
  scheduler/    - фоновые задачи (очистка, напоминания)
internal/
  api/          - HTTP handlers
  service/      - бизнес-логика
  storage/      - работа с БД (чистый SQL)
  scheduler/    - scheduler логика
  models/       - доменные модели
  metrics/      - Prometheus метрики
migrations/     - SQL миграции
api/
  openapi.yaml  - OpenAPI спецификация
```

## Пришел системный аналитик и добавил еще требований

Также надо самостоятельно продумать JWT Claims. В таблицу users надо добавить поле role (user или admin). Создать два типа токенов (access и refresh). Надо использовать подобный JWTMiddleware и реализовать RBAC.

```go
func JWTMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := extractToken(r)
        claims, err := validateToken(token)
        if err != nil {
            respondError(w, 401, "Invalid token")
            return
        }
        ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
        ctx = context.WithValue(ctx, "role", claims.Role)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

```go
func RequireAdmin(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        role := r.Context().Value("role").(string)
        if role != "admin" {
            respondError(w, 403, "Admin access required")
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

---

## 1. Требования к OpenAPI спецификации

### Основные эндпоинты

ВЫ НЕ САМИ ДОЛЖНЫ ЭТО НАПИСАТЬ! Вы должны создать openapi спеку, и из нее при помощи oapi-codegen сгенерить гошный код.

**Rooms (Переговорные):**
- `POST /api/v1/rooms` - создание комнаты
- `GET /api/v1/rooms` - список комнат с фильтрацией
- `GET /api/v1/rooms/{id}` - получение комнаты
- `PATCH /api/v1/rooms/{id}` - обновление комнаты
- `DELETE /api/v1/rooms/{id}` - удаление комнаты
- `GET /api/v1/rooms/{id}/availability` - проверка доступности с временными слотами

**Bookings (Бронирования):**
- `POST /api/v1/bookings` - создание бронирования
- `GET /api/v1/bookings` - список бронирований с фильтрацией
- `GET /api/v1/bookings/{id}` - получение бронирования
- `PATCH /api/v1/bookings/{id}` - изменение бронирования
- `DELETE /api/v1/bookings/{id}` - отмена бронирования
- `GET /api/v1/bookings/my` - мои бронирования

**Equipment (Оборудование):**
- `GET /api/v1/equipment` - список доступного оборудования
- `POST /api/v1/equipment` - добавление оборудования

**Analytics:**
- `GET /api/v1/stats/rooms` - статистика по комнатам
- `GET /api/v1/stats/usage` - статистика использования

**Health:**
- `GET /api/v1/health` - health check
- `GET /api/v1/metrics` - Prometheus метрики

### Модели данных

**Room:**
```yaml
type: object
properties:
  id: string (uuid)
  name: string
  capacity: integer (min: 1)
  floor: integer
  equipment: array of strings (projector, whiteboard, video_conf)
  is_active: boolean
  created_at: string (datetime)
  updated_at: string (datetime)
```

**Booking:**
```yaml
type: object
properties:
  id: string (uuid)
  room_id: string (uuid)
  user_id: string
  title: string
  description: string
  start_time: string (datetime)
  end_time: string (datetime)
  status: enum [pending, confirmed, cancelled, completed]
  attendees_count: integer
  created_at: string (datetime)
  updated_at: string (datetime)
  version: integer (для optimistic locking)
```

**AvailabilitySlot:**
```yaml
type: object
properties:
  start_time: string (datetime)
  end_time: string (datetime)
  is_available: boolean
  booking_id: string (uuid, nullable)
```

### Требования к спецификации

1. Использовать OpenAPI 3.0
2. Все эндпоинты должны иметь описания и примеры
3. Определить схемы ошибок (400, 404, 409, 500)
4. Использовать `$ref` для переиспользования схем
5. Указать коды ответов: 409 для конфликтов бронирования
6. Query параметры для фильтрации:
   - Временной диапазон (date_from, date_to)
   - Фильтр по этажу, вместимости
   - Пагинация (limit, offset)
7. Использовать теги: rooms, bookings, equipment, analytics

---

## 2. Требования к базе данных

### Таблицы

Based on your SQL schema, here's how to present the database requirements in table format without revealing the SQL syntax directly:

## Структура таблиц

### Таблица: rooms (Комнаты)

| Поле | Тип данных | Ограничения | Значение по умолчанию | Описание |
|------|-----------|-------------|----------------------|----------|
| id | UUID | PRIMARY KEY | auto-generated | Уникальный идентификатор |
| name | Строка (до 100 символов) | NOT NULL, UNIQUE | - | Название комнаты |
| capacity | Целое число | NOT NULL, > 0 | - | Вместимость |
| floor | Целое число | NOT NULL | - | Этаж |
| equipment | Массив строк | - | пустой массив | Список оборудования |
| is_active | Логический | NOT NULL | true | Активность комнаты |
| created_at | Временная метка | NOT NULL | текущее время | Время создания |
| updated_at | Временная метка | NOT NULL | текущее время | Время обновления |

### Таблица: bookings (Бронирования)

| Поле | Тип данных | Ограничения | Значение по умолчанию | Описание |
|------|-----------|-------------|----------------------|----------|
| id | UUID | PRIMARY KEY | auto-generated | Уникальный идентификатор |
| room_id | UUID | NOT NULL, FOREIGN KEY → rooms(id), CASCADE DELETE | - | Ссылка на комнату |
| user_id | Строка (до 100 символов) | NOT NULL | - | Идентификатор пользователя |
| title | Строка (до 255 символов) | NOT NULL | - | Название бронирования |
| description | Текст | - | - | Описание |
| start_time | Временная метка | NOT NULL | - | Время начала |
| end_time | Временная метка | NOT NULL | - | Время окончания |
| status | Строка (до 20 символов) | NOT NULL, допустимые значения: 'pending', 'confirmed', 'cancelled', 'completed' | 'confirmed' | Статус бронирования |
| attendees_count | Целое число | NOT NULL | 1 | Количество участников |
| created_at | Временная метка | NOT NULL | текущее время | Время создания |
| updated_at | Временная метка | NOT NULL | текущее время | Время обновления |
| version | Целое число | NOT NULL | 0 | Версия записи |

**Дополнительные ограничения:**
- end_time должно быть больше start_time
- Продолжительность бронирования не должна превышать 8 часов

### Таблица: equipment (Оборудование)

| Поле | Тип данных | Ограничения | Значение по умолчанию | Описание |
|------|-----------|-------------|----------------------|----------|
| id | UUID | PRIMARY KEY | auto-generated | Уникальный идентификатор |
| name | Строка (до 100 символов) | NOT NULL, UNIQUE | - | Название оборудования |
| description | Текст | - | - | Описание |
| is_available | Логический | NOT NULL | true | Доступность |

### Таблица: booking_history (История бронирований)

| Поле | Тип данных | Ограничения | Значение по умолчанию | Описание |
|------|-----------|-------------|----------------------|----------|
| id | Автоинкремент (большое целое) | PRIMARY KEY | auto-generated | Уникальный идентификатор |
| booking_id | UUID | NOT NULL, FOREIGN KEY → bookings(id), CASCADE DELETE | - | Ссылка на бронирование |
| action | Строка (до 50 символов) | NOT NULL | - | Тип действия |
| old_status | Строка (до 20 символов) | - | - | Предыдущий статус |
| new_status | Строка (до 20 символов) | - | - | Новый статус |
| changed_by | Строка (до 100 символов) | - | - | Кто изменил |
| changed_at | Временная метка | NOT NULL | текущее время | Время изменения |
| details | JSON | - | - | Дополнительные детали |

## Требования к индексам

### Обязательные индексы

| Название | Таблица | Поля | Условие | Назначение |
|----------|---------|------|---------|------------|
| idx_bookings_room_time | bookings | room_id, start_time, end_time | только для status IN ('pending', 'confirmed') | Быстрый поиск конфликтов бронирований |
| idx_bookings_user | bookings | user_id, start_time (DESC) | - | Поиск бронирований пользователя |
| idx_bookings_room_status | bookings | room_id, status | - | Статистика по комнатам |
| idx_rooms_active | rooms | is_active | только где is_active = true | Поиск активных комнат |
| idx_history_booking | booking_history | booking_id, changed_at (DESC) | - | История изменений |
| idx_bookings_time_range | bookings | room_id, временной диапазон (start_time, end_time) | только для status IN ('pending', 'confirmed') | Эффективный поиск пересечений временных интервалов (требуется расширение btree_gist) |

**Примечание:** Для последнего индекса необходимо включить расширение PostgreSQL `btree_gist` и использовать тип индекса GiST с функцией tsrange для работы с временными диапазонами.

### Требования к SQL

1. **Только чистый SQL** - никаких ORM или query builders
2. **Транзакции** для атомарного бронирования
3. **Prepared statements** использовать
4. **Optimistic locking** через version для конкурентных обновлений
5. **Range types** для проверки пересечений времени
6. **Миграции** через отдельные SQL файлы с up/down

### Примеры ключевых запросов

- **Проверка доступности комнаты (нет конфликтов)**
- **Атомарное создание бронирования с проверкой**
- **Обновление с optimistic lock**
- **Статистика использования комнат**
- **Получение свободных слотов на день**

---

## 3. Требования к многопоточности

### Background Scheduler

**Задачи для выполнения:**
1. **Cleanup Job** - отмена просроченных неподтвержденных бронирований
2. **Completion Job** - автоматическое завершение прошедших встреч
3. **Reminder Job** - отправка уведомлений за N минут до встречи
4. **Stats Aggregation** - предрасчет статистики

**Структура (пример):**
```go
type Scheduler struct {
    jobs        []Job
    stopCh      chan struct{}
    wg          sync.WaitGroup
    db          *sql.DB
    logger      *log.Logger
}

type Job interface {
    Name() string
    Schedule() time.Duration  // Интервал запуска
    Run(ctx context.Context) error
}
```

### Паттерны конкурентности

1. **Ticker-based Scheduler**
   - Каждая задача - отдельная горутина с ticker
   - Graceful shutdown через context
   
2. **Database Connection Pool**
   - Настройка MaxOpenConns, MaxIdleConns
   - Правильная обработка connection exhaustion
   
3. **Concurrent Booking Handling**
   - Middleware для rate limiting на эндпоинт создания бронирований
   - Retry логика при optimistic lock conflicts
   - Timeout на длинные запросы

4. **Context Propagation**
   - Передача trace ID через context
   - Timeout для каждого HTTP request
   - Cancellation при shutdown

### Пример Cleanup Job

```go
type CleanupJob struct {
    db     *sql.DB
    logger *log.Logger
}

func (j *CleanupJob) Schedule() time.Duration {
    return 5 * time.Minute
}

func (j *CleanupJob) Run(ctx context.Context) error {
    span := tracing.StartSpan(ctx, "cleanup_job")
    defer span.Finish()
    
    result, err := j.db.ExecContext(ctx, `
        UPDATE bookings
        SET status = 'cancelled', updated_at = NOW()
        WHERE status = 'pending'
          AND created_at < NOW() - INTERVAL '15 minutes'
    `)
    
    if err != nil {
        return fmt.Errorf("cleanup failed: %w", err)
    }
    
    rows, _ := result.RowsAffected()
    metrics.CleanedBookings.Add(float64(rows))
    j.logger.Printf("Cleaned up %d expired bookings", rows)
    
    return nil
}
```

### Требования

1. Минимум 3 фоновых задачи (cleanup, completion, reminder)
2. Graceful shutdown за максимум 30 сек
3. Каждая задача логирует старт/завершение
4. Обработка паники в горутинах (recovery)
5.  Правильная работа с database/sql pool
6. Отсутствие data races (`go test -race`)

---

## 4. Требования к Prometheus метрикам

### Обязательные метрики

**HTTP метрики:**
```go
// Количество запросов по эндпоинтам
http_requests_total counter
  labels: method, endpoint, status_code

// Latency запросов
http_request_duration_seconds histogram
  labels: method, endpoint
  buckets: [0.001, 0.01, 0.1, 0.5, 1, 5]

// Активные запросы
http_requests_active gauge
  labels: method, endpoint
```

**Бизнес метрики:**
```go
// Созданные бронирования
bookings_created_total counter
  labels: room_floor

// Отмененные бронирования
bookings_cancelled_total counter
  labels: reason (conflict, user_cancelled, expired)

// Конфликты при бронировании
booking_conflicts_total counter

// Занятость комнат (процент)
rooms_utilization_percent gauge
  labels: room_id, floor

// Очищенные просроченные бронирования
bookings_cleaned_total counter
```

**Системные метрики:**
```go
// Подключения к БД
db_connections_open gauge
db_connections_in_use gauge

// Горутины
goroutines_count gauge

// Ошибки БД
db_errors_total counter
  labels: operation (query, exec, tx)
```

### Middleware для автоматических метрик

```go
func PrometheusMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        
        wrapped := &responseWriter{ResponseWriter: w, statusCode: 200}
        next.ServeHTTP(wrapped, r)
        
        duration := time.Since(start).Seconds()
        
        metrics.HTTPRequestsTotal.
            WithLabelValues(r.Method, r.URL.Path, strconv.Itoa(wrapped.statusCode)).
            Inc()
            
        metrics.HTTPRequestDuration.
            WithLabelValues(r.Method, r.URL.Path).
            Observe(duration)
    })
}
```

### Эндпоинт метрик

```go
// GET /metrics для Prometheus
router.Handle("/metrics", promhttp.Handler())
```
---

## 7. Требования к тестам

### Unit тесты

**Storage слой:**
- CRUD операции для rooms и bookings
- Проверка конфликтов бронирования
- Тестирование optimistic locking
- Проверка временных пересечений (tsrange)
- Использовать testcontainers для PostgreSQL

**Service слой:**
- Моки для storage
- Валидация входных данных
- Граничные случаи (слишком длинное бронирование, прошедшее время)
- Проверка business rules

**Scheduler Jobs:**
- Тестирование cleanup job
- Проверка корректного завершения встреч
- Моки для времени

### Integration тесты

```go
func TestConcurrentBooking(t *testing.T) {
    // Создать комнату
    // Запустить 10 горутин, пытающихся забронировать одно время
    // Проверить, что только одно бронирование успешно
    // Остальные получили 409 Conflict
}

func TestBookingLifecycle(t *testing.T) {
    // 1. Создать комнату через API
    // 2. Создать бронирование
    // 3. Изменить бронирование
    // 4. Проверить историю изменений
    // 5. Отменить бронирование
}

func TestAvailabilityCheck(t *testing.T) {
    // Создать бронирование 10:00-11:00
    // Проверить доступность 09:30-10:30 (конфликт)
    // Проверить доступность 11:00-12:00 (свободно)
}
```

### Load тесты

```go
func TestConcurrentBookingLoad(t *testing.T) {
    // 100 горутин пытаются создать бронирования
    // Проверить, что нет data races
    // Проверить, что нет дубликатов
    // Измерить latency
}
```

### Требования к покрытию

- Unit тесты: минимум 70% coverage
- Критические пути (создание, проверка конфликтов) - 100%
- Все публичные функции storage покрыты

### Проверки

```bash
# Race detector
go test -race ./...

# Coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Vet + Staticcheck
go vet ./...
staticcheck ./...
```

---

## Структура конфигурации

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 15s
  write_timeout: 15s
  shutdown_timeout: 30s

database:
  host: "localhost"
  port: 5432
  database: "roombooking"
  user: "postgres"
  password: "postgres"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 5m

scheduler:
  cleanup_interval: 5m
  completion_interval: 1m
  reminder_interval: 1m

rate_limit:
  requests_per_second: 10
  burst: 20

prometheus:
  enabled: true
  path: "/metrics"

logging:
  level: "info"
  format: "json"
```

---

## Запуск проекта

```bash
# Генерация кода из OpenAPI
make generate

# Запуск БД через docker-compose
docker-compose up -d postgres

# Миграции
make migrate-up

# Запуск API сервера
make run-api

# Запуск scheduler
make run-scheduler

# Тесты
make test

# Load тесты
make test-load
```

### Проверка observability

```bash
# Метрики Prometheus
curl http://localhost:8080/metrics
```# booking
