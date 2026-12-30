package store

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuranqiu/cfpctl/data"
	"github.com/yuranqiu/cfpctl/internal/model"
	"gopkg.in/yaml.v3"
)

// Store manages conference data loading and querying.
type Store struct {
	conferences []model.Conference
	index       map[string]*model.Conference // slug -> conference
}

// New prefers the last complete, validated update. Embedded data works offline.
func New() (*Store, error) {
	if dir, err := os.UserConfigDir(); err == nil {
		path := filepath.Join(dir, "cfpctl", CacheName)
		if raw, err := os.ReadFile(path); err == nil {
			if dataset, err := OpenArchive(raw); err == nil {
				return load(dataset)
			} else {
				fmt.Fprintf(os.Stderr, "Ignoring invalid cache: %v\n", err)
			}
		} else if !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "Cannot read cache: %v\n", err)
		}
	}
	return load(data.FS)
}

func load(dataset fs.FS) (*Store, error) {
	s := &Store{
		index: make(map[string]*model.Conference),
	}

	entries, err := fs.ReadDir(dataset, ".")
	if err != nil {
		return nil, fmt.Errorf("reading data dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		raw, err := fs.ReadFile(dataset, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", entry.Name(), err)
		}
		var confs []model.Conference
		if err := yaml.Unmarshal(raw, &confs); err != nil {
			return nil, fmt.Errorf("parsing %s: %w", entry.Name(), err)
		}
		for i := range confs {
			s.conferences = append(s.conferences, confs[i])
		}
	}

	for i := range s.conferences {
		c := &s.conferences[i]
		s.index[c.Slug] = c
	}
	return s, nil
}

// All returns all loaded conferences.
func (s *Store) All() []model.Conference {
	return s.conferences
}

// GetBySlug returns a conference by its slug, or nil if not found.
func (s *Store) GetBySlug(slug string) *model.Conference {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if c, ok := s.index[slug]; ok {
		return c
	}
	if slug == "" {
		return nil
	}
	var match *model.Conference
	for k, c := range s.index {
		if strings.Contains(k, slug) {
			if match != nil {
				return nil
			}
			match = c
		}
	}
	return match
}

// Search returns conferences matching the keyword in name, slug, or fields.
func (s *Store) Search(keyword string) []model.Conference {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	var results []model.Conference
	for _, c := range s.conferences {
		if matchesKeyword(c, kw) {
			results = append(results, c)
		}
	}
	return results
}

func matchesKeyword(c model.Conference, kw string) bool {
	if strings.Contains(strings.ToLower(c.Name), kw) {
		return true
	}
	if strings.Contains(strings.ToLower(c.Slug), kw) {
		return true
	}
	for _, f := range c.Fields {
		if strings.Contains(strings.ToLower(f), kw) {
			return true
		}
	}
	return false
}

// Filter returns conferences matching the given CCF rank and/or field.
func (s *Store) Filter(ccfRank string, fields []string) []model.Conference {
	var results []model.Conference
	for _, c := range s.conferences {
		if ccfRank != "" && !strings.EqualFold(c.Rank.CCF, ccfRank) {
			continue
		}
		if len(fields) > 0 && !matchesAnyField(c.Fields, fields) {
			continue
		}
		results = append(results, c)
	}
	return results
}

func matchesAnyField(confFields, filterFields []string) bool {
	for _, cf := range confFields {
		for _, ff := range filterFields {
			if strings.EqualFold(cf, ff) {
				return true
			}
		}
	}
	return false
}
