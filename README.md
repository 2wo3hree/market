# HTTP-API

Сервис, предоставляющий API для взаимодействия с сервисами Market Flow по RPC(gRPC) протоколу
- --
Для запуска приложения требуется запустить поочерёдно:
- auth
- catalog
- orders
- store
- supplier
- warehouse
- --
- payment
- pubsub
- notification
- --
- httpapi
- --

## Локальный запуск в контейнере

### Для локального запуска системы необходимо выполнить следующий действия:

Проверить существующие SSH-ключи (лежат в .ssh)
```bash
cd home
ls -al ~/.ssh
cat id_rsa.pub
```

Копировать ключ, использовать его.

Иначе - сгенерировать новый ключ 
```bash
ssh-keygen
cd .ssh
ls -la
cat id_rsa.pub
```
Копировать ключ, использовать его.

### Добавить публичный ключ в https://studentgit.kata.academy/ 
Проект --> User Settings --> SSH Keys --> Вставить ключ --> Дать название

### Клонировать сервисы:
Перейти в папку проекта market_system
```bash
git clone ssh://git@studentgit.kata.academy/o.mukhamadullina/market_system_2.git
```

### Запустить сервисы:

Создать сеть:
```bash
sudo docker network create market_network
```

Поочередно запустить контейнеры:
```bash
cd <service name>
docker compose up
// docker compose up --build catalog
```

### Тестирование сервисов с помощью Golang Plugin HTTP Client:

```bash
cd requests
cp http-client.env.example.json http-client.env.json 
```

```
Открыть <service name>.http
Выбрать Environment (сверху) run with local
Запустить поочерёдно запросы
Изменения для локального тестирования можно вносить в http-client.env.json 
Эти изменения коммититься в git не будут.
```

# Генерация сваггер документации:
```bash
cd httpapi
make swagger-gw
```
посмотреть документацию http://127.0.0.1:8080/swagger/index.html

# Примеры запросов для интеграционного тестирования сущности:
создать категорию:
```bash
curl -X PUT http://127.0.0.1:8080/v1/catalog/category/ -H 'Content-Type:application/json' -d '{"name":"toys", "parent_id":0, "description":"some text"}'
```

получить категорию:
```bash
curl -X GET http://127.0.0.1:8080/v1/catalog/category/1 -H 'Content-Type:application/json'
```

получить список категорий по фильтру:
```bash
curl -X POST http://127.0.0.1:8080/v1/catalog/category/search -H 'Content-Type:application/json' -d '{"name":"toys"}'
```

обновить информацию о категории:
```bash
curl -X PUT http://127.0.0.1:8080/v1/catalog/category/1 -H 'Content-Type:application/json' -d '{"description":"test test"}'
```

удалить категорию:
```bash
curl -X DELETE http://127.0.0.1:8080/v1/catalog/category/1 -H 'Content-Type:application/json'
```


# Работа с gRPC:

### Установка:

```bash
go install \
   github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway \
   github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2 \
   google.golang.org/protobuf/cmd/protoc-gen-go \
   google.golang.org/grpc/cmd/protoc-gen-go-grpc
```

### Генерация proto в tools:
```bash
cd tools/pkg
protoc -I catalog catalog/catalog.proto --go_out=./catalog/grpc/gen --go_opt=paths=source_relative --go-grpc_out=./catalog/grpc/gen --go-grpc_opt=paths=source_relative
```


# Стандартные рекомендации по работе с проектом
```bash
cd existing_repo
git remote add origin https://studentgit.kata.academy/o.mukhamadullina/market_system_2.git
git branch -M main
git push -uf origin main
```


