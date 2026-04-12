# Планировщик задач

## Описание проекта

Это веб-приложение для ведения списка задач с хранением данных в SQLite.

Проект позволяет:
- добавлять задачи;
- редактировать задачи;
- удалять задачи;
- отмечать задачи выполненными;
- задавать дату выполнения, комментарий и правило повторения;
- автоматически рассчитывать следующую дату выполнения для повторяющихся задач;
- работать через веб-интерфейс в браузере.

Серверная часть написана на Go, клиентская часть находится в директории `web`.

## Выполненные задания со звёздочкой

В проекте выполнены следующие задания повышенной сложности:
- поддержка правил повторения `w` и `m` в расчёте следующей даты;
- поиск задач по параметру `search`, включая поиск по дате;
- аутентификация через пароль из переменной окружения `TODO_PASSWORD`;
- выдача и проверка JWT-токена;
- Dockerfile для сборки и запуска приложения в контейнере.

## Запуск проекта локально

### Требования

- Go `1.26+`

### Установка зависимостей

```bash
go mod tidy
```

### Запуск без пароля

```bash
go run main.go
```

После запуска приложение будет доступно по адресу:

```text
http://localhost:7540
```

### Поддерживаемые переменные окружения

- `TODO_PORT` — порт веб-сервера;
- `TODO_DBFILE` — путь к SQLite-файлу;
- `TODO_PASSWORD` — пароль для входа в приложение.

### Пример запуска с переменными окружения

```bash
TODO_PORT=7540 TODO_DBFILE=scheduler.db go run main.go
```

### Пример запуска с аутентификацией

```bash
TODO_PORT=7540 TODO_DBFILE=scheduler.db TODO_PASSWORD=12345 go run main.go
```

Если задана переменная `TODO_PASSWORD`, для входа нужно открыть страницу:

```text
http://localhost:7540/login.html
```

После успешного входа фронтенд сохранит JWT-токен в cookie и откроет главную страницу приложения:

```text
http://localhost:7540
```

## Запуск тестов

Тесты находятся в директории `tests`.

Важно: тесты обращаются к уже запущенному серверу по HTTP, поэтому перед запуском тестов нужно сначала запустить приложение.

### Настройки в `tests/settings.go`

Для проекта используются такие параметры:

```go
var Port = 7540
var DBFile = "../scheduler.db"
var FullNextDate = true
var Search = true
var Token = ``
```

Что важно:
- `Port` должен совпадать со значением `TODO_PORT`;
- `DBFile` должен указывать на используемую SQLite-базу;
- `FullNextDate = true` включает проверку правил `w` и `m`;
- `Search = true`, так как в проекте реализован поиск задач;
- `Token = ""`, если сервер запущен без `TODO_PASSWORD`.

Если сервер запущен с паролем, нужно получить JWT-токен через `/api/signin` и вставить его в `tests/settings.go`:

```go
var Token = `ваш_jwt_токен`
```

### Примеры запуска тестов

Запуск отдельных тестов:

```bash
go test -run ^TestNextDate$ ./tests
go test -run ^TestAddTask$ ./tests
go test -run ^TestTasks$ ./tests
go test -run ^TestTask$ ./tests
go test -run ^TestEditTask$ ./tests
go test -run ^TestDone$ ./tests
go test -run ^TestDelTask$ ./tests
```

Запуск всех тестов:

```bash
go test ./tests
```

## Аутентификация

Если переменная `TODO_PASSWORD` не задана, API работает без аутентификации.

Если `TODO_PASSWORD` задана:
- фронтенд отправляет пароль на `POST /api/signin`;
- сервер возвращает JWT-токен в поле `token`;
- фронтенд сохраняет токен в cookie `token`;
- запросы к защищённым API проходят через middleware.

Защищены следующие маршруты:
- `/api/task`
- `/api/tasks`
- `/api/task/done`

Если токен отсутствует или невалиден, сервер возвращает `401 Unauthorized`.

## Сборка и запуск через Docker

В проекте добавлены:
- `Dockerfile`
- `.dockerignore`

### Сборка образа

```bash
docker build -t todo-planner .
```

### Запуск контейнера

Пример запуска контейнера с подключением базы данных с хоста:

```bash
docker run --rm \
  -p 7540:7540 \
  -e TODO_PORT=7540 \
  -e TODO_DBFILE=/data/scheduler.db \
  -v "$PWD:/data" \
  todo-planner
```

После запуска приложение будет доступно по адресу:

```text
http://localhost:7540
```

### Запуск контейнера с паролем

```bash
docker run --rm \
  -p 7540:7540 \
  -e TODO_PORT=7540 \
  -e TODO_DBFILE=/data/scheduler.db \
  -e TODO_PASSWORD=12345 \
  -v "$PWD:/data" \
  todo-planner
```

## Структура проекта

- `main.go` — точка входа в приложение;
- `pkg/server` — запуск HTTP-сервера;
- `pkg/api` — обработчики API и аутентификация;
- `pkg/db` — работа с SQLite;
- `web` — фронтенд;
- `tests` — тесты проекта;
- `Dockerfile` — сборка Docker-образа.

## Реализованные API-обработчики

- `GET /api/nextdate`
- `POST /api/task`
- `GET /api/task?id=<id>`
- `PUT /api/task`
- `DELETE /api/task?id=<id>`
- `GET /api/tasks`
- `POST /api/task/done?id=<id>`
- `POST /api/signin`
