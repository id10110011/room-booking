# Бронирование переговорных

Учебный проект на Go, Protobuf и gRPC. На первом этапе сервис показывает две переговорные, создаёт бронь и возвращает её по ID. Данные хранятся в памяти и сбрасываются при перезапуске.

## Установка и запуск

Понадобятся [Go 1.24 или новее](https://go.dev/dl/) и [Git](https://git-scm.com/downloads/). Команды подходят для PowerShell и Bash.

```text
git clone https://github.com/id10110011/room-booking.git
cd room-booking
go version
go mod download
go run ./cmd/booking-server
```

Если репозиторий уже клонирован, выполните `git pull --ff-only` из его корня. В VS Code откройте папку `room-booking`, в которой находится `go.mod`. Команда `go env GOMOD` должна показать путь к этому файлу. Сгенерированные файлы Protobuf входят в репозиторий, поэтому для запуска достаточно Go.

Сервер слушает `127.0.0.1:50051` без TLS для локальной разработки. Адрес можно изменить флагом `-addr`. Благодаря gRPC reflection клиент `grpcurl` получает схему от запущенного сервера.

## Проверка gRPC

Для ручной проверки установите `grpcurl` в отдельном терминале.

```text
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@v1.9.3
```

Если `grpcurl` не находится, добавьте каталог из `go env GOBIN` в `PATH`. Если `GOBIN` пуст, используйте подкаталог `bin` внутри каталога из `go env GOPATH`. В PowerShell это можно сделать для текущего терминала.

```powershell
$goBin = go env GOBIN
if (-not $goBin) { $goBin = Join-Path (go env GOPATH) bin }
$env:Path = "$goBin;$env:Path"
grpcurl -plaintext 127.0.0.1:50051 booking.v1.BookingService/ListRooms
```

Ниже приведены примеры для Bash. Для чтения подставьте ID из ответа на создание. В свежем процессе первая бронь получит ID `1`.

```bash
grpcurl -plaintext 127.0.0.1:50051 list

grpcurl -plaintext 127.0.0.1:50051 booking.v1.BookingService/ListRooms

grpcurl -plaintext -d '{
  "roomId": "atlas",
  "organizer": "Анна",
  "startsAt": "2027-01-12T09:00:00Z",
  "endsAt": "2027-01-12T10:00:00Z"
}' 127.0.0.1:50051 booking.v1.BookingService/CreateBooking

grpcurl -plaintext -d '{"bookingId":"1"}' \
  127.0.0.1:50051 booking.v1.BookingService/GetBooking
```

Повторный запрос с тем же интервалом вернёт `AlreadyExists`. Бронь в той же комнате может начаться ровно в момент окончания предыдущей. Некорректные поля дают `InvalidArgument`, неизвестная комната или бронь дают `NotFound`. `Z` в примерах означает UTC.

## Как проходит запрос

1. [Контракт](api/booking/v1/booking.proto) определяет методы и типы сообщений. Номера полей входят в бинарный формат Protobuf, поэтому их сохраняют при совместимом развитии API.
2. [gRPC-обработчик](internal/booking/server.go) проверяет входные значения, преобразует `google.protobuf.Timestamp` в `time.Time` и переводит ошибки хранилища в gRPC-статусы.
3. [Хранилище](internal/booking/store.go) проверяет пересечения и записывает бронь под одним `sync.Mutex`. Так два параллельных запроса не могут одновременно пройти проверку для одной комнаты и пересекающихся интервалов.

## Генерация Protobuf после изменения контракта

Установите [`protoc`](https://protobuf.dev/installation/) и Go-плагины. Добавьте каталог плагинов в `PATH` так же, как для `grpcurl`.

```text
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
protoc -I . --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative api/booking/v1/booking.proto
```

Если `protoc` не находит `google/protobuf/timestamp.proto`, передайте путь к каталогу `include` из установки Protobuf через дополнительный аргумент `-I`.

## Тесты

```bash
go test ./...
go test -race ./...
```

Для `-race` нужен C-компилятор. Тест проверяет, что из 16 одновременных попыток проходит одна, а соседний интервал можно забронировать.

## Следующий этап

Перенесём комнаты и брони в PostgreSQL. Ограничение на пересечение интервалов защитит от двойной брони, когда запросы идут в разные экземпляры сервиса.
