package remind

import (
	"os"
	"path/filepath"
	"time"

	"github.com/yuranqiu/cfpctl/internal/local"
	"github.com/yuranqiu/cfpctl/internal/model"
	"gopkg.in/yaml.v3"
)

const fileName = "reminders.yaml"

// Config holds all reminder configurations.
type Config struct {
	before  []byte
	path    string
	Entries []Entry `yaml:"entries"`
}

// Entry represents a reminder configuration for a conference.
type Entry struct {
	Slug   string   `yaml:"slug"`
	Before []string `yaml:"before"` // e.g., ["30d", "14d", "7d", "1d"]
}

func configDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "cfpctl"), nil
}

// Load reads the reminder config from disk.
func Load() (*Config, error) {
	dir, err := configDir()
	if err != nil {
		return nil, err
	}

	cfg := &Config{path: filepath.Join(dir, fileName)}
	data, err := os.ReadFile(cfg.path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}

	cfg.before = data
	if err := yaml.Unmarshal(data, &cfg.Entries); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// Save persists the reminder config to disk.
func (cfg *Config) Save() error {
	data, err := yaml.Marshal(cfg.Entries)
	if err != nil {
		return err
	}
	if err := local.Replace(cfg.path, cfg.before, data); err != nil {
		return err
	}
	cfg.before = data
	return nil
}

// Set sets or updates reminders for a conference slug.
func (cfg *Config) Set(slug string, before []string) {
	for i, e := range cfg.Entries {
		if e.Slug == slug {
			cfg.Entries[i].Before = before
			return
		}
	}
	cfg.Entries = append(cfg.Entries, Entry{Slug: slug, Before: before})
}

// Remove removes reminders for a conference slug.
func (cfg *Config) Remove(slug string) {
	var filtered []Entry
	for _, e := range cfg.Entries {
		if e.Slug != slug {
			filtered = append(filtered, e)
		}
	}
	cfg.Entries = filtered
}

// Get returns the reminder intervals for a slug, or nil if not configured.
func (cfg *Config) Get(slug string) []string {
	for _, e := range cfg.Entries {
		if e.Slug == slug {
			return e.Before
		}
	}
	return nil
}

func ParseBefore(before []string) ([]time.Duration, error) {
	var durations []time.Duration
	for _, s := range before {
		d, err := model.ParseInterval(s, true)
		if err != nil {
			return nil, err
		}
		durations = append(durations, d)
	}
	return durations, nil
}
