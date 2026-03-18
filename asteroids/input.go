package main

import "github.com/hajimehoshi/ebiten/v2"

// prevKeys and currKeys hold key states for the previous and current tick.
// Swapping maps each tick avoids allocations.
var (
	prevKeys = map[ebiten.Key]bool{}
	currKeys = map[ebiten.Key]bool{}
)

// updateInput snapshots key states each tick.
// Must be called exactly once at the top of Game.Update(), before any
// isJustPressed calls. It swaps the maps so prevKeys becomes last tick's
// state and currKeys is freshly sampled from the OS.
func updateInput() {
	// Rotate: what was current becomes previous.
	prevKeys, currKeys = currKeys, prevKeys

	// Clear and refill currKeys in place (avoids allocation).
	for k := range currKeys {
		delete(currKeys, k)
	}
	for _, k := range watchedKeys {
		if ebiten.IsKeyPressed(k) {
			currKeys[k] = true
		}
	}
}

// isJustPressed returns true when k was up last tick and is down this tick.
func isJustPressed(k ebiten.Key) bool {
	return currKeys[k] && !prevKeys[k]
}

// watchedKeys is the set of keys we track for edge detection.
var watchedKeys = []ebiten.Key{
	ebiten.KeySpace,
	ebiten.KeyEnter,
	ebiten.KeyEscape,
}
