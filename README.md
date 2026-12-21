# PDP-Backend-Go

## Основы языка (basics)

- Переменные, константы, iota, zero values
- Базовые типы и преобразование типов
- Область видимости и затенение (shadowing)
- Условия, switch, цикл for, range
- Функции: несколько возвращаемых значений, variadic
- Анонимные функции и замыкания
- defer
- Указатели

## Типы данных (dataTypes)

- Массивы
- Слайсы: устройство, len и cap, append, copy
- Map
- Строки, byte и rune, UTF-8
- Пакеты strings, strconv, slices, maps
- Time и Duration

## Структуры, методы, интерфейсы (types)

- Структуры и теги
- Методы: value и pointer receiver
- Встраивание (embedding)
- Интерфейсы и неявная реализация
- any, type assertion, type switch
- nil-интерфейс и интерфейс с nil внутри
- Стандартные интерфейсы: Stringer, error, Reader, Writer

## Обработка ошибок (errors)

- error как значение
- Оборачивание ошибок: fmt.Errorf и %w
- errors.Is, errors.As, errors.Join
- Sentinel-ошибки и свои типы ошибок
- panic и recover

## Дженерики и итераторы (generics)

- Параметры типов и constraints
- Обобщённые функции и типы
- Дженерик-методы (Go 1.27)
- Итераторы: range over func, пакет iter

## Модули и структура проекта (modules)

- go.mod и go.sum
- Зависимости, версионирование
- internal-пакеты, структура cmd/internal
- Workspaces (go.work)

## Конкурентность (concurrency)

- Горутины
- Каналы: буферизированные и небуферизированные, закрытие
- select
- sync: WaitGroup, Mutex, RWMutex, Once, Pool
- sync/atomic
- context: отмена, таймауты, значения
- Паттерны: worker pool, pipeline, fan-in, fan-out
- errgroup, semaphore
- Гонки данных, race detector
- Deadlock и утечки горутин

## Внутреннее устройство (internals)

- Планировщик GMP
- Стек и куча, escape analysis
- Сборщик мусора, GOGC, GOMEMLIMIT
- Модель памяти Go
- Устройство слайсов, map, каналов и интерфейсов

***

## Стандартная библиотека (stdlib)

- fmt
- io и bufio
- os, файлы, filepath
- encoding/json и encoding/json/v2
- flag и переменные окружения
- log/slog
- regexp
- embed
- reflect и unsafe (основы)

## Тестирование и качество (testing)

- Пакет testing, table-driven тесты
- Subtests, t.Parallel, t.Cleanup
- Моки и фейки через интерфейсы
- httptest
- testing/synctest
- Бенчмарки
- Fuzzing
- Покрытие
- go vet, golangci-lint

## Производительность (performance)

- pprof: CPU, память, горутины
- go tool trace
- Уменьшение аллокаций
- PGO

***

## Сеть и веб (web)

- Основы HTTP и TCP
- net/http: сервер, клиент, таймауты
- Роутинг в ServeMux
- Middleware
- REST API, валидация, пагинация
- Graceful shutdown
- gRPC и Protocol Buffers
- WebSocket
- OpenAPI

## Базы данных (databases)

- SQL: join, индексы, транзакции, уровни изоляции
- PostgreSQL, EXPLAIN
- database/sql и pgx
- Пул соединений
- Миграции
- sqlc или GORM
- Redis и кеширование

## Архитектура (architecture)

- SOLID в контексте Go
- Dependency injection
- Слоистая, чистая и гексагональная архитектура
- Паттерны: functional options, repository, adapter
- Конфигурация приложения
- Монолит и микросервисы

## Безопасность (security)

- Аутентификация и авторизация: сессии, JWT, OAuth 2.0
- Хеширование паролей
- TLS
- SQL-инъекции, CORS, CSRF
- Rate limiting
- govulncheck

## Распределённые системы (distributed)

- Kafka, RabbitMQ или NATS
- Идемпотентность, retry, backoff
- Circuit breaker
- Outbox и Saga
- CAP-теорема, репликация, шардирование

## Инфраструктура (devops)

- Git
- Linux и командная строка
- Docker, multi-stage сборка
- Docker Compose
- CI/CD
- Метрики, логи, трейсы: Prometheus, Grafana, OpenTelemetry
- Kubernetes (основы)

***

## Разное (others)

- Кодогенерация: go generate
- Build tags и кросс-компиляция
- cgo (обзорно)
- CLI-приложения (cobra)
- Effective Go и Go Code Review Comments
