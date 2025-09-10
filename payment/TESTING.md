# Тестирование Payment Микросервиса

## Быстрый старт

### 1. Проверка доступности
```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{}' \
  http://127.0.0.1:8080/v1/payment/method/search
```

### 2. Создание метода платежа
```bash
curl -X PUT -H "Content-Type: application/json" \
  -d '{"name": "VISA", "type": "card", "description": "Visa карта"}' \
  http://127.0.0.1:8080/v1/payment/method/
```

### 3. Получение по ID
```bash
curl http://127.0.0.1:8080/v1/payment/method/1
```

### 4. Поиск
```bash
# По названию
curl -X POST -H "Content-Type: application/json" \
  -d '{"name": "VISA"}' \
  http://127.0.0.1:8080/v1/payment/method/search

# По типу
curl -X POST -H "Content-Type: application/json" \
  -d '{"type": "card"}' \
  http://127.0.0.1:8080/v1/payment/method/search

# Активные методы
curl -X POST -H "Content-Type: application/json" \
  -d '{"is_active": "true"}' \
  http://127.0.0.1:8080/v1/payment/method/search
```

### 5. Обновление
```bash
curl -X PUT -H "Content-Type: application/json" \
  -d '{"name": "VISA Updated"}' \
  http://127.0.0.1:8080/v1/payment/method/1
```

### 6. Удаление
```bash
curl -X DELETE http://127.0.0.1:8080/v1/payment/method/1
```

## API Endpoints

- `GET /v1/payment/method/{id}` - Получить метод платежа
- `POST /v1/payment/method/search` - Поиск методов платежей  
- `PUT /v1/payment/method/` - Создать метод платежа
- `PUT /v1/payment/method/{id}` - Обновить метод платежа
- `DELETE /v1/payment/method/{id}` - Удалить метод платежа

## Параметры поиска

```json
{
  "name": "string",           // Поиск по названию
  "type": "string",           // Поиск по типу (card, digital)
  "description": "string",    // Поиск по описанию
  "is_active": "true/false",  // Фильтр по активности
  "order_by": "string",       // Сортировка
  "limit": 10,               // Лимит результатов
  "offset": 0                // Смещение
}
```

## Типы методов платежей

- `card` - Банковские карты
- `digital` - Цифровые кошельки
- `bank` - Банковские переводы
- `crypto` - Криптовалюты 