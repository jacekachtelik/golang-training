# GoLang Training Project

To repozytorium zawiera szkoleniowy projekt Go, w którym kod znajduje się w katalogu `src`.
Celem jest uruchamianie Go w Dockerze, zamiast instalowania Go bezpośrednio na fizycznej maszynie.

## Struktura projektu

- `src/` — katalog z modułami i plikami Go
- Każdy podkatalog może mieć własny `go.mod` i oddzielny zestaw komend do uruchomienia

## Plik Dockerfile i docker-compose

W katalogu głównym projektu znajduje się `Dockerfile` i `docker-compose.yml`, które pozwalają uruchamiać kontener Go z dostępem do katalogu `src`.

## Wymagania

- Zainstalowany Docker
- Zainstalowany Docker Compose lub wsparcie `docker compose`
- Dostęp do katalogu projektu z poziomu terminala

## Szybka konfiguracja

1. W katalogu głównym projektu uruchom:

```bash
docker compose build
```

2. Aby uruchomić kontener w tle:

```bash
docker compose up -d
```

3. Aby wejść do powłoki w kontenerze:

```bash
docker compose exec golang bash
```

4. W kontenerze możesz wykonywać standardowe polecenia Go, np. `go run`, `go test`, `go mod tidy`.

## Makefile

W katalogu głównym projektu znajduje się także plik `Makefile`, który upraszcza operacje z Dockerem:

```bash
make build
make up
make down
make shell
make run cmd="go run /go/src/app/01-basics/app.go"
make logs
```

Domyślnie `make shell` otwiera powłokę w uruchomionym serwisie, a `make run` wykonuje pojedyncze polecenie w tymczasowym kontenerze.

## Przykłady uruchamiania komend Go w Dockerze

### Uruchomienie pojedynczego programu

```bash
docker run --rm -it -v "$PWD/src/01-basics":/go/src/app -w /go/src/app golang-training go run app.go
```

```bash
docker run --rm -it -v "$PWD/src/06-control-structures":/go/src/app -w /go/src/app golang-training go run bank.go
```

### Uruchomienie testów

```bash
docker run --rm -it -v "$PWD/src/05-profit-calculator":/go/src/app -w /go/src/app golang-training go test ./...
```

### Zainstalowanie brakujących zależności / porządki w module

```bash
docker run --rm -it -v "$PWD/src/02-investment-calculator":/go/src/app -w /go/src/app golang-training go mod tidy
```

### Praca interaktywna w kontenerze

Jeśli chcesz mieć dostęp do powłoki i wykonywać wiele poleceń w jednym kontenerze:

```bash
docker compose exec golang bash
```

Następnie w powłoce możesz przejść do wybranego modułu, np. `cd 06-control-structures` i uruchamiać komendy Go.

### Przykłady uruchamiania komend z Docker Compose

```bash
docker compose run --rm golang go run /go/src/app/01-basics/app.go
```

```bash
docker compose run --rm golang go run /go/src/app/06-control-structures/bank.go
```

```bash
docker compose run --rm golang go test /go/src/app/05-profit-calculator/...
```

```bash
docker compose run --rm golang go mod tidy /go/src/app/02-investment-calculator
```

## Uwagi

- Jeżeli pracujesz na systemie innym niż Linux, ścieżka montowania może wyglądać inaczej, np. `-v "%cd%/src":/go/src/app` w PowerShell lub `-v /c/Users/.../src:/go/src/app` w Git Bash.
- Wszystkie zmiany w katalogu `src` będą widoczne natychmiast w kontenerze dzięki montowaniu wolumenu.
- Kontener działa z oficjalnym Go, więc nie musisz instalować Go lokalnie.
