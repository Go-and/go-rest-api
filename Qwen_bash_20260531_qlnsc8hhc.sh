# 1. Получить пустой список
curl http://localhost:8080/users

# 2. Создать пользователя
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Алексей","email":"alex@example.com"}'

# 3. Создать второго
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Мария","email":"maria@example.com"}'

# 4. Получить всех
curl http://localhost:8080/users

# 5. Получить по ID (например, 1)
curl http://localhost:8080/users/1

# 6. Обновить пользователя
curl -X PUT http://localhost:8080/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Алексей Обновлённый","email":"newalex@example.com"}'

# 7. Удалить пользователя
curl -X DELETE http://localhost:8080/users/1

# 8. Проверить, что удалён
curl http://localhost:8080/users/1