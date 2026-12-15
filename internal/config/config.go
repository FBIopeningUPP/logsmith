// Package config reads the optional .logsmith.json file at a project root.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// FileName is the optional per-project config.
const FileName = ".logsmith.json"

// DefaultGoalHours is the target Hack Club asks for.
const DefaultGoalHours = 10

// Config is the on-disk shape. Missing fields keep their defaults.
type Config struct {
	GoalHours float64 `json:"goal_hours"`
}

// Load reads .logsmith.json under root, falling back to defaults.
func Load(root string) Config {
	cfg := Config{GoalHours: DefaultGoalHours}

	b, err := os.ReadFile(filepath.Join(root, FileName))
	if errors.Is(err, os.ErrNotExist) || err != nil {
		return cfg
	}
	var parsed Config
	if err := json.Unmarshal(b, &parsed); err != nil {
		return cfg
	}
	if parsed.GoalHours > 0 {
		cfg.GoalHours = parsed.GoalHours
	}
	return cfg
}
