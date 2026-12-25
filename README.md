# go-reservation-api

Go reservation API Poc

API local de reserva de salas, para praticar a criação de um servidor MCP.
Usa só a biblioteca padrão do Go e salva tudo em um arquivo JSON.

## Rodar

```sh
go run .
```

Sobe em `http://127.0.0.1:8080` e cria o `data.json` com três salas de exemplo.
Para mudar: `go run . -addr 127.0.0.1:9000 -data outro.json`.

Para zerar as reservas, pare a API e apague o `data.json`. Para mudar as salas,
pare a API e edite a lista `rooms` nesse arquivo.

## Endpoints

| Endpoint | O que faz | Tool que usa |
| --- | --- | --- |
| `GET /rooms` | Lista as salas | `find_available_rooms` |
| `GET /bookings?day=YYYY-MM-DD` | Lista as reservas do dia (sem `day`, lista todas) | `find_available_rooms` |
| `POST /bookings` | Cria uma reserva | `book_room` |
| `DELETE /bookings/{id}` | Cancela uma reserva | nenhuma |

```sh
curl localhost:8080/rooms
curl 'localhost:8080/bookings?day=2027-01-10'
curl -X POST localhost:8080/bookings \
  -d '{"room_id":"ipanema","day":"2027-01-10","start":"09:00","end":"10:00","title":"Daily"}'
curl -X DELETE localhost:8080/bookings/1
```

Erros voltam como `{"error": "mensagem"}`: `400` para dados inválidos, `404` para
sala ou reserva inexistente e `409` para conflito de horário.

## Testes

```sh
go test ./...
```
