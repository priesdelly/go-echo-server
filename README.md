# Go HTTP Request Echo Server

An HTTP server that returns the request method, URL, headers and body as JSON. It accepts any method on any path. It uses only the Go standard library.

## Run

Requires Go 1.27 or later.

```bash
git clone https://github.com/priesdelly/go-echo-server.git
cd go-echo-server
go run .
```

The server listens on port `8080`. Set `ECHO_PORT` to use a different port:

```bash
ECHO_PORT=9191 go run .
```

The app does not read `.env` by itself. To use one, load it into your shell first:

```bash
cp .env.example .env
set -a && source .env && set +a
go run .
```

## Usage

```bash
curl -X POST 'http://localhost:8080/test?status=202&sleep=1000' -d 'hello'
```

```json
{"method":"POST","path":"/test?status=202&sleep=1000","header":{...},"body":"hello"}
```

Query parameters:

| Parameter | Effect | Invalid value |
| --- | --- | --- |
| `status` | Respond with this HTTP code (100–599) | 400 |
| `sleep` | Delay the response by this many milliseconds | 400 |

## Make targets

| Command | Does |
| --- | --- |
| `make build` | Build the `app` binary |
| `make test` | Run the unit tests |
| `make tidy` | Run `go mod tidy` |
| `make docker-build` | Build the `go-echo-server` image |

## Docker

```bash
make docker-build
docker run -p 8080:8080 go-echo-server
```

To use a different port, pass `ECHO_PORT` and publish the same port:

```bash
docker run -e ECHO_PORT=9191 -p 9191:9191 go-echo-server
```

## License

MIT. See [LICENSE.md](LICENSE.md).

Author: [Priesdelly](https://github.com/priesdelly)
