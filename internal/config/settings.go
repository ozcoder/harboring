package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Settings struct {
	Theme              string `toml:"theme"`
	Truecolor          bool   `toml:"truecolor"`
	GraphSymbol        string `toml:"graph_symbol"`
	DefaultMode        string `toml:"default_mode"`
	CompactMode        bool   `toml:"compact_mode"`
	Emoji              bool   `toml:"emoji"`
	CookieSizeWarn     int    `toml:"cookie_size_warn_bytes"`
	TTFBSlowMs         int    `toml:"ttfb_slow_ms"`
}

func DefaultSettings() *Settings {
	return &Settings{
		Theme:              "dark",
		Truecolor:          true,
		GraphSymbol:        "block",
		DefaultMode:        "tree",
		CompactMode:        false,
		Emoji:              false,
		CookieSizeWarn:     4096,
		TTFBSlowMs:         1800,
	}
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "harboring", "settings.toml"), nil
}

func Load() *Settings {
	s := DefaultSettings()
	path, err := configPath()
	if err != nil {
		return s
	}
	if _, err := toml.DecodeFile(path, s); err != nil {
		return s
	}
	return s
}

func (s *Settings) Save() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := toml.NewEncoder(f)
	return enc.Encode(s)
}

func (s *Settings) BlockChar() string {
	switch s.GraphSymbol {
	case "braille":
		return "\u28ff"
	case "ascii":
		return "#"
	default:
		return "\u2588"
	}
}

var ThemeOptions = []string{
	"dark",
	"light",
	"spectrum",
	"turbo",
	"goth",
}

var (
	TruecolorOptions   = []string{"on", "off"}
	GraphSymbolOptions = []string{"block", "braille", "ascii"}
	DefaultModeOptions = []string{"tree", "requests", "timings", "summary", "cache", "timeline"}
	CompactModeOptions = []string{"off", "on"}
)
