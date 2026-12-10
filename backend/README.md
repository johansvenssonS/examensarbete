# Backend

Go-backend för kameraprojektet. Just nu en enkel HTTP-server med en health-endpoint.

## Krav

- **Go 1.27** eller senare. Kontrollera med:
  ```
  go version
  ```
  Installera från [go.dev/dl](https://go.dev/dl) (tarball till `/usr/local/go`), inte via `apt`, eftersom Ubuntus paket är för gammalt.

## Starta

Stå i `backend/` och kör:

```
go run .
```

Servern lyssnar på port **8080**. Porten är just nu hårdkodad i `main.go`. Byt den där om 8080 redan används.

## Testa

I en annan terminal:

```
curl -i localhost:8080/api/health
```

Förväntat svar: `HTTP/1.1 200 OK`.

Stoppa servern med `Ctrl+C`.
