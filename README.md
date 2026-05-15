# fw

Общие утилиты для сервисов: HTTP (Gin), GORM, OpenTelemetry, логирование, клиенты к другим сервисам.

## Установка

Публичный модуль:

```shell
go get github.com/kirgolovin/fw@latest
```

Импорты вида `github.com/kirgolovin/fw/<пакет>`, например:

```go
import "github.com/kirgolovin/fw/database"
```

### Приватный репозиторий

Если репозиторий приватный, один раз настройте Go:

```shell
go env -w GOPRIVATE=github.com/kirgolovin/*
```

Для `go` по HTTPS к GitHub обычно достаточно [личного access token](https://github.com/settings/tokens) в `~/.netrc` или credential helper; для SSH-клонов используйте `insteadOf` в `git config` или `GOPRIVATE` + `git` по SSH.

## Разработка

```shell
go test ./...
```

CI: GitHub Actions (`.github/workflows/go.yml`).
