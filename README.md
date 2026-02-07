# Event Burst Detection System (Training Project)

## Цель проекта

Создать учебный, но инженерно корректный проект, демонстрирующий:
- где Go применяется по делу
- как Go работает с потоками, состоянием и конкуренцией
- как Go взаимодействует с Python как с downstream-сервисом

Проект не бизнесовый и не продакшн, используется исключительно для обучения Go.

## Архитектура системы

Система состоит из трёх контейнеров, запускаемых через Docker Compose.

```
Event Generator (Go)  -->  Event Processor (Go)  -->  Python Analyzer (FastAPI)
       HTTP                     HTTP                        HTTP
```

## Контейнер 1: Event Generator (Go)

Назначение: имитировать внешний источник событий (пользователи / боты / шум). Это тестовый инструмент, не часть бизнес-логики.

Поведение:
- генерирует события в бесконечном цикле
- использует несколько `user_id`
- может создавать burst-нагрузку
- отправляет события в Go Event Processor по HTTP

Формат события (HTTP POST)

Endpoint:
`POST http://processor:8080/event`

Пример:
```json
{
  "user_id": "user_1",
  "event_type": "action",
  "timestamp": 1710000000
}
```

Требования:
- язык: Go
- без внешних зависимостей (кроме стандартной библиотеки)
- конфигурация через env:
  - `TARGET_URL`
  - `EVENTS_PER_SECOND`
- без сохранения состояния

## Контейнер 2: Event Processor (Go) — CORE

Назначение: основной учебный компонент проекта.

Отвечает за:
- приём большого потока событий
- хранение состояния в памяти
- агрегацию по пользователям
- sliding window
- применение правил
- отправку агрегатов в Python Analyzer

HTTP API

1) Приём события  
`POST /event`

```json
{
  "user_id": "user_1",
  "event_type": "action",
  "timestamp": 1710000000
}
```

Ответ: `200 OK`

Внутренняя логика

State:
- хранить события по `user_id`
- использовать in-memory структуру
- sliding window: 2 секунды

Пример структуры:
```
map[userID][]timestamp
```

Aggregation Rule (infra rule):
Если:
- за последние 2 секунды
- у одного `user_id`
- количество событий > 120

👉 считается burst-событием

Поведение при burst:
- сформировать агрегированный объект
- отправить его в Python Analyzer
- не блокировать приём новых событий

Формат агрегата (POST → Python)

Endpoint:
`POST http://analyzer:8000/analyze`

```json
{
  "user_id": "user_1",
  "window_seconds": 2,
  "events_count": 128,
  "detected_at": 1710000002
}
```

Технические требования:

Concurrency:
- использовать goroutines
- использовать channel или mutex
- обеспечить thread-safety

Performance:
- приём событий не должен блокироваться
- обработка burst-ов — асинхронная

Graceful shutdown:
- корректно завершать goroutines
- не терять уже принятые события

Ограничения:
- без БД
- без очередей (RabbitMQ — позже, опционально)
- только HTTP

## Контейнер 3: Python Analyzer (Dummy)

Назначение: заглушка downstream-сервиса.

Поведение:
- принимает `POST /analyze`
- логирует входящие данные
- отвечает `200 OK`

Реализация:
- язык: Python
- framework: FastAPI
- минимум кода

## Docker & Docker Compose

Запуск:
```bash
docker compose up --build
```

Список сервисов:
- `generator` → имитирует события
- `processor` → принимает и агрегирует события
- `analyzer` → принимает агрегаты и отвечает 200 OK

## Scope проекта (жёстко)

В scope:
- Go concurrency
- in-memory state
- sliding window
- threshold detection
- HTTP взаимодействие сервисов
- Docker

Вне scope:
- БД
- Kafka / RabbitMQ
- Auth
- Business logic
- ML
- UI
- Metrics (Prometheus — опционально позже)
