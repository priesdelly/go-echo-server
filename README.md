# Go HTTP Request Echo Server (Request -> Response)
This simple Go application demonstrates how to create an HTTP server that echoes back the request details (method, URL, headers, and body) in JSON format.

**Features:**

- Handles all HTTP methods (GET, POST, PUT, etc.)
- Uses only native Go libraries for dependencies
- GET Param (like http://localhost:8080/test1/test2?sleep=1000&status=202)
  - status - return with HTTP code
  - sleep - sleep response in ms (eg. 1000)

**Running the Application:**

1. Save the code as `main.go`.
2. Run the application using: `go run main.go`
3. The server listens on port 8080 by default. Set `ECHO_PORT` to change it (see [Configuration](#configuration)).

**Testing:**

You can test the application using tools like curl or Postman. Send a request to `http://localhost:8080` (or the appropriate URL if running on a different machine) with any HTTP method and optional body content. The response will be a JSON object containing the request details.


## Build Requirements:

Go version 1.22 or later (instructions on installing Go can be found at https://go.dev/doc/install)

**Installation:**

Clone this repository:
``` bash
git clone https://github.com/priesdelly/go-echo-server.git
```
Navigate to the project directory:
``` bash
cd go-echo-server
```
Run go mod download to download dependencies:
```bash
go mod download
```
Build the application:
```bash
go build -o app
```

## Running the Application:

Execute the built binary:
```bash
./app
```
**Example Usage:**
```bash
curl --location 'http://localhost:8080/call/req-res'
```

## Configuration

The server reads the port from the `ECHO_PORT` environment variable. If it is not set, the server uses `8080`.

```bash
ECHO_PORT=9191 ./app
```

To use a `.env` file, copy the example file and load it into your shell before you run the app. The app does not read `.env` by itself.

```bash
cp .env.example .env
set -a && source .env && set +a
./app
```

## License

This project is licensed under the MIT License - see the [LICENSE.md](LICENSE.md) file for details.

Author(s):
- [Priesdelly](https://github.com/priesdelly)

