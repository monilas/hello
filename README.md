# Task

Conduct a code review of the repo. Point of the issues you see, big or small. It's a collaborative process, so feel free to discuss and ask questions. It's a good idea to spend a few minutes first to understand what the service is supposed to do and how it's structured.

### Structure

The [postgres](./postgres/postgres.go) package implements storage using postgres.

# Sensor store

Sensor store is a small server for all your sensor needs! It can be used for storing and retrieving sensor measurements.

## Developing

The server can be started with `go run ./...`. Migrations are defined in
[the ./migrations folder](./migrations).

Endpoints are defined by the `Server` struct. The `postgres` package has a PostgreSQL implementation
of a storage backend.

## Functionality

The sever implements 2 endpoints.

`GET /state/{device_id}`: Returns the current state for a device, or `404 Not Found` if the device has no stored state

`POST /record`: Record a metric for a device

## Example

```
❯ curl -X POST -d '{"device_id": "device-1", "metric": "humidity", "value": 32}' localhost:8080/record

❯ curl -X POST -d '{"device_id": "device-1", "metric": "humidity", "value": 31}' localhost:8080/record

❯ curl localhost:8080/state/device-1 | jq
{
  "device_id": "device-1",
  "state": {
    "metrics": {
      "humidity": [
        {
          "value": 32,
          "timestamp": "2026-08-04T10:39:58.534578135+02:00"
        },
        {
          "value": 31,
          "timestamp": "2026-08-04T10:40:01.623640538+02:00"
        }
      ]
    },
    "update_count": 2,
    "last_update_time": "2026-08-04T10:40:01.623640852+02:00"
  }
}
```
