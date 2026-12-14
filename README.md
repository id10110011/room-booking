# Бронирование переговорных

Учебный проект на Go, Protobuf и gRPC. На первом этапе сервис показывает две переговорные, создаёт бронь и возвращает её по ID. Данные хранятся в памяти и сбрасываются при перезапуске.

## Установка

Понадобятся [Go 1.24 или новее](https://go.dev/dl/), [Git](https://git-scm.com/downloads) и [компилятор Protobuf](https://protobuf.dev/installation/). Команды ниже рассчитаны на Bash. Проверьте, что `go` и `protoc` доступны в `PATH`.

```bash
git clone https://github.com/id10110011/room-booking.git
cd room-booking
go version
protoc --version

go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@v1.9.3
export PATH="$(go env GOPATH)/bin:$PATH"
```

Если в Go задан нестандартный каталог `GOBIN`, добавьте в `PATH` его вместо `$(go env GOPATH)/bin`. Для запросов из второго терминала убедитесь, что `grpcurl` доступен в его `PATH`.

Сгенерируйте Go-типы сообщений, клиент и сервер из контракта, затем загрузите зависимости. Если `protoc` не находит `google/protobuf/timestamp.proto`, добавьте `-I /путь/к/protoc/include`.

```bash
protoc -I . \
  --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  api/booking/v1/booking.proto
go mod tidy
```

## Запуск

```bash
go run ./cmd/booking-server
```

Сервер слушает `127.0.0.1:50051` без TLS для локальной разработки. Адрес можно изменить флагом `-addr`. Благодаря gRPC reflection клиент `grpcurl` получает схему от запущенного сервера.

В другом терминале выполните запросы. Для чтения подставьте ID из ответа на создание. В свежем процессе первая бронь получит ID `1`.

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

## Тесты

```bash
go test ./...
go test -race ./...
```

Для `-race` нужен C-компилятор. Тест проверяет, что из 16 одновременных попыток проходит одна, а соседний интервал можно забронировать.

## Следующий этап

Перенесём комнаты и брони в PostgreSQL. Ограничение на пересечение интервалов защитит от двойной брони, когда запросы идут в разные экземпляры сервиса.
