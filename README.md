# go-arcade

A collection of classic arcade games, rebuilt in [Go](https://go.dev/) as a personal
learning project — for practice, experimentation, and enjoyment.

This isn't about shipping polished products. It's about digging into how classic
games actually worked: the game loops, the physics, the collision math, the
feel of the controls — and getting a little better at Go along the way.

## Games

| Game | Status | Location |
|------|--------|----------|
| Asteroids | Playable | [`asteroids/`](asteroids/) |

Each game is a self-contained Go module in its own directory, so they can be
built and run independently.

## Running a game

Every game follows the same pattern — `cd` into its directory and:

```bash
go mod tidy   # first time only: fetch dependencies
go run .
```

See each game's own README for controls, scoring, and build details.

## Requirements

- **Go 1.27+** — install from https://go.dev/dl/
- **Linux only**: Ebiten needs a few system libraries (OpenGL, X11, ALSA).
  Exact packages for Ubuntu/Debian and Fedora are listed in the
  [Asteroids README](asteroids/).
- **macOS and Windows**: no extra dependencies.

## Tech

Most games here are built with [Ebiten](https://ebitengine.org/), a 2D game
library for Go. Assets (sprites, fonts) are embedded into the binary at compile
time with `go:embed`, so there are no loose files to ship at runtime.

## Project layout

```
go-arcade/
├── asteroids/     # Asteroids clone
└── ...            # future games
```

## License

See [LICENSE](LICENSE).
