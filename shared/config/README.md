# Config Package

The `config` package provides a centralized mechanism for loading and validating application configuration.

## Features

- Environment variable support
- Strongly typed configuration
- Default values
- Validation
- Small public API

## Usage

```go
cfg, err := config.Load()
if err != nil {
	log.Fatal(err)
}
```

## Supported Environment Variables

| Variable | Default |
|----------|----------|
| SERVER_PORT | 8080 |
| DB_HOST | localhost |
| DB_PORT | 5432 |
| DB_USER | postgres |
| DB_PASSWORD | "" |
| DB_NAME | postgres |
| DB_SSLMODE | disable |
| APP_ENV | development |
