1. Авторизация (Login)

curl -X POST http://localhost:8080/login \
     -H "Content-Type: application/json" \
     -d '{"name": "Admin", "password": "1234"}'


2. Работа с проектами
Получить список всех проектов:

curl -X GET http://localhost:8080/projects \
     -H "X-User-Id: 1"

Создать новый проект (доступно admin/member):

curl -X POST http://localhost:8080/projects \
     -H "X-User-Id: 1" \
     -H "Content-Type: application/json" \
     -d '{"name": "Новый проект", "description": "Описание через cURL"}'

3. Работа с задачами
Создать задачу в проекте (например, в проекте №1):

curl -X POST http://localhost:8080/projects/1/tasks \
     -H "X-User-Id: 1" \
     -H "Content-Type: application/json" \
     -d '{
           "title": "Купить сервер",
           "description": "Нужен мощный сервер для БД",
           "status": "todo",
           "priority": "high",
           "assignee_id": 1,
           "due_date": "2026-12-31T00:00:00Z"
         }'

Поиск и фильтрация задач:

curl -X GET "http://localhost:8080/projects/1/tasks?status=todo&search=сервер" \
     -H "X-User-Id: 1"

Обновить задачу (смена статуса):
Помни про твою валидацию: нельзя прыгать из todo сразу в done!

curl -X PUT http://localhost:8080/tasks/1 \
     -H "X-User-Id: 1" \
     -H "Content-Type: application/json" \
     -d '{
           "title": "Купить сервер (обновлено)",
           "status": "in_progress",
           "priority": "high"
         }'
4. Комментарии и история
Добавить комментарий к задаче №1:

curl -X POST http://localhost:8080/tasks/1/comments \
     -H "X-User-Id: 1" \
     -H "Content-Type: application/json" \
     -d '{"text": "Это важная задача, не забудьте!"}'

Посмотреть историю изменений задачи:

curl -X GET http://localhost:8080/tasks/1/history \
     -H "X-User-Id: 1"