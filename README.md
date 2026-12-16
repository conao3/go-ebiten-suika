# go-ebiten-suika

A Suika Game clone built with Go and the Ebiten game engine. Aim, drop, and stack balls of different sizes in an open bin.

![](./.github/capture1.gif)

## Features

- Physics-based ball collision and stacking
- Ball sizes that affect momentum in collisions
- A next-ball preview to help plan each drop
- Instant restart without reopening the game

## Requirements

- Go 1.27.4 or later (see [go.mod](go.mod))
- A graphical session. On Linux, Ebitengine needs an X11 server and OpenGL libraries.

## Installation

```sh
go install github.com/conao3/go-ebiten-suika@latest
```

Or clone and build from source:

```sh
git clone https://github.com/conao3/go-ebiten-suika.git
cd go-ebiten-suika
go build
```

## Usage

Run the game:

```sh
go run .
```

### Controls

| Key | Action |
|-----|--------|
| Left/Right Arrow | Move ball horizontally |
| Space (release) | Drop the aimed ball |
| R | Clear the bin and start a new stack |

The red ball above the bin is the one you control. The “Next” preview shows
which ball will replace it after your next drop. The red ball stays
inside the bin's sides; the opening is not a lid.

## Development

```sh
go test ./...
go vet ./...
```

The tests do not need a network once the Go modules are cached. On headless Linux,
run them under a virtual X11 display, for example `xvfb-run -a go test ./...`.

## License

Apache License 2.0. See [LICENSE](LICENSE) for details.
