# Asteroids

A faithful arcade-style [Asteroids](https://en.wikipedia.org/wiki/Asteroids_(video_game)) clone
built with [Ebiten](https://ebitengine.org/).

Vector-style gameplay with ship inertia, screen-edge wrapping, split-on-hit
asteroids, particle explosions, and a level-based difficulty curve. All sprites
and the font are embedded into the binary at compile time — no loose files
needed at runtime.

## Controls

| Key | Action |
|-----|--------|
| `↑` / `W` | Thrust |
| `←` / `A` | Rotate left |
| `→` / `D` | Rotate right |
| `Space` | Fire |
| `Enter` | Start / restart |
| `Escape` | Return to title (from Game Over) |

## Scoring

| Target | Points |
|--------|--------|
| Large asteroid | 20 |
| Medium asteroid | 50 |
| Small asteroid | 100 |

A **bonus life** is awarded every **10,000 points**, starting with 3 lives.

Difficulty ramps up each level — more large asteroids spawn as the level
number climbs, and they split into medium then small fragments as you shoot them.

## How it plays

The game runs through a simple state machine:

```
Title Screen → Playing → Level Clear → Playing → ...
                ↓
             Player Dead (brief pause, respawn with invincibility)
                ↓
             Game Over → Title Screen
```

## Building

### Prerequisites

Install Go from https://go.dev/dl/ (this module targets Go 1.27 — see `go.mod`).

**Linux only** — install Ebiten's system dependencies:

```bash
# Ubuntu / Debian
sudo apt install libc6-dev libgl1-mesa-dev libxcursor-dev libxi-dev \
                 libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev

# Fedora / RHEL
sudo dnf install mesa-libGL-devel libXcursor-devel libXi-devel \
                 libXinerama-devel libXrandr-devel libXxf86vm-devel alsa-lib-devel
```

macOS and Windows require no extra dependencies.

### First-time setup

```bash
go mod tidy   # download dependencies and generate go.sum
```

### Run directly

```bash
go run .
```

### Build a binary

```bash
# Linux / macOS
go build -o asteroids .
./asteroids

# Windows (hides the console window)
go build -ldflags="-H windowsgui" -o asteroids.exe .
```

## Project structure

```
asteroids/
├── main.go        # Entry point — window setup, run loop
├── game.go        # Game struct (ebiten.Game), state machine, collision
├── ship.go        # Player ship entity — thrust, rotation, firing
├── bullet.go      # Bullet entity
├── asteroid.go    # Asteroid entity — size tiers, physics, split logic
├── body.go        # Shared Body struct — movement, screen-edge wrapping
├── particles.go   # Particle explosion system
├── hud.go         # Score, lives, and level overlays
├── vec.go         # Vec2 math helpers
├── constants.go   # Shared constants and game-state tuning values
├── assets.go      # Embedded asset loading (go:embed, images + font)
├── go.mod
└── assets/        # Embedded at compile time — must stay alongside source
    ├── small_ship_on.png
    ├── small_ship_off.png
    ├── bullet1.png
    ├── bullet2.png
    ├── asteroid1_large.png
    ├── asteroid1_med.png
    ├── asteroid1_small.png
    └── HyperspaceBold.ttf
```

## Tuning

Nearly every gameplay value — thrust, drag, rotation speed, bullet velocity
and lifetime, spawn counts, score thresholds — lives in `constants.go`.
The constants carry comments referencing original arcade values where the
numbers were modeled on them, so it's a good place to start if you want to
tweak how the game feels.
