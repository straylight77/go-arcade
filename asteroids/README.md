# Asteroids in Go

A faithful arcade Asteroids clone built with [Ebiten](https://ebitengine.org/).  
All assets (sprites + font) are embedded into the binary — no extra files needed at runtime.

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

A **bonus life** is awarded every **10,000 points**.  
Difficulty increases each level — one extra large asteroid per level.

## Building

### Prerequisites

Install Go 1.22+ from https://go.dev/dl/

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
# Download dependencies and generate go.sum
go mod tidy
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
├── ship.go        # Player ship entity
├── bullet.go      # Bullet entity
├── asteroid.go    # Asteroid entity — size tiers, physics, split logic
├── particles.go   # Particle explosion system
├── hud.go         # Score, lives, and level overlay
├── input.go       # Edge-triggered key detection helpers
├── constants.go   # Shared constants, Vec2 math, game-state enum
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
