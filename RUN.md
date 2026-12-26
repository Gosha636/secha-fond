# Быстрый запуск

## Через Docker (рекомендуется)

Нужен только Docker — Go и зависимости устанавливать не требуется.
При первой сборке Docker скачает публичные Go-модули.

### Docker Compose

```bash
docker compose up --build
```

Сервис будет доступен на `http://localhost:8080`. `config.yaml` подключается
в контейнер как файл, поэтому его можно менять без пересборки образа.

### Docker напрямую

```bash
docker build -t secha-fond .
docker run --rm -p 8080:8080 \
  -v "$(pwd)/config.yaml:/app/config.yaml:ro" \
  secha-fond
```

Если порт `8080` занят, измените его в `config.yaml` и в пробросе порта:

```bash
docker run --rm -p 8081:8080 \
  -v "$(pwd)/config.yaml:/app/config.yaml:ro" \
  secha-fond
```

### Проверка

```bash
curl http://localhost:8080/tech/state
```

Ожидаемый ответ:

```text
ok
```

Пример поиска:

```bash
curl -X POST http://localhost:8080/api/v1/companies/search \
  -H 'Content-Type: application/json' \
  -d '{"okveds":["21"],"limit":5}'
```

Полное описание API — в `README.md`.

## Локальный запуск через Go

Требуется Go 1.26 или новее.

```bash
go mod download
go run .
```

Бинарник:

```bash
go build -o secha-fond .
./secha-fond
```

Запускать нужно из корня проекта, где находится `config.yaml`. Остановка —
`Ctrl+C`.

Проверка тестов:

```bash
go test ./...
go vet ./...
```

## Частые проблемы

- **`address already in use`** — измените порт в
  `Adapters.Primary.HttpAdapter.Server.Addr` в `config.yaml`.
- **`не удалось прочитать конфигурацию`** — для локального запуска убедитесь,
  что команда выполняется из корня проекта, где лежит `config.yaml`.
- **Внешний источник вернул `source_unavailable`** — проверьте сетевой доступ
  к ГИР БО (`bo.nalog.gov.ru`), ЭКГ-рейтингу
  (`xn----etbbhpfd3axw8i.xn--p1ai`) и реестру общественного капитала
  (`ano-capital.ru`).
