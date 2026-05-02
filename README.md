# Тестовое задание

http-сервер на языке Go

## Локальный запуск

1. Клонируйте репозиторий:
   ```bash
   git clone https://github.com/MihailMurdasov/http-server-go.git
   cd http-server-go/
   ```

2. Запустите сервер:
   ```bash
   go run ./server
   ```
   Можно слушать другой порт, для этого нужно изменить переменную окружения `TODO_ADDR`:
   ```bash
   TODO_ADDR=":9090" go run ./server
   ```
   Для остановки сервера используйте `Ctrl+C`

## Запуск в Docker

1. Соберите образ:
   ```bash
   docker build -t todo-api .
   ```

2. Запустите контейнер:
   ```bash
   docker run -p 8080:8080 todo-api
   ```
   Сервер будет доступен на `http://localhost:8080`.

## Примеры использования

Создание задачи
```bash
curl -i -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -d '{"title":"Купить хлеб","description":"Бородинский","completed":false}'
```

Получение списка
```bash
curl -i http://localhost:8080/todos
```

Получение одной задачи
```bash
curl -i http://localhost:8080/todos/1
```

Обновление задачи
```bash
curl -i -X PUT http://localhost:8080/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Купить батон","completed":true}'
```

Удаление задачи
```bash
curl -i -X DELETE http://localhost:8080/todos/1
```

## Тестирование
```bash
go test -v -cover ./todo
```
