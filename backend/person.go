package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"gopkg.in/yaml.v3"
)

// Person is one people/<id>.md file, in the shape family-chart wants.
type Person struct {
	ID   string     `yaml:"-"       json:"id"` // from the file name
	Data PersonData `yaml:",inline" json:"data"`
	Rels Rels       `yaml:",inline" json:"rels"`
}

type PersonData struct {
	First         string     `yaml:"first"     json:"first name"`
	Middle        string     `yaml:"middle"    json:"middle name"`
	Last          string     `yaml:"last"      json:"last name"`
	Gender        string     `yaml:"gender"    json:"gender"`
	Birthday      string     `yaml:"birthday"  json:"birthday"`
	BirthdayPlace string     `yaml:"birthplace" json:"birthplace"`
	Death         string     `yaml:"death"      json:"death"`
	DeathPlace    string     `yaml:"deathplace" json:"deathplace"`
	Avatar        string     `yaml:"-"          json:"avatar,omitempty"` // from avatars/<id>.*
	Families      []string   `yaml:"families"   json:"families,omitempty"`
	Photos        []string   `yaml:"photos"     json:"photos,omitempty"`
	Marriages     []Marriage `yaml:"marriages" json:"marriages,omitempty"`
	Bio           string     `yaml:"-"          json:"bio"` // bio rendered from Markdown to HTML
}

type Rels struct {
	Parents  []string `yaml:"parents" json:"parents,omitempty"`
	Spouses  []string `yaml:"-"       json:"spouses,omitempty"`  // worked out from marriages
	Children []string `yaml:"-"       json:"children,omitempty"` // worked out in loadPeople
}

type Marriage struct {
	Spouse string `yaml:"spouse" json:"spouse"`
	Name   string `yaml:"-"      json:"name"` // spouse's name, filled in by loadPeople
	Date   string `yaml:"date"   json:"date,omitempty"`
	Place  string `yaml:"place"  json:"place,omitempty"`
}

// loadPerson reads "---\n<yaml header>\n---\n<markdown bio>".
func loadPerson(path string) (Person, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Person{}, err
	}
	parts := strings.SplitN(string(raw), "---\n", 3) // ["", header, body]
	if len(parts) != 3 || parts[0] != "" {
		return Person{}, fmt.Errorf("%s: must start with a --- header", path)
	}
	var p Person
	if err := yaml.Unmarshal([]byte(parts[1]), &p); err != nil {
		return Person{}, fmt.Errorf("%s: %w", path, err)
	}
	p.ID = strings.TrimSuffix(filepath.Base(path), ".md")
	var bio bytes.Buffer
	if err := goldmark.Convert([]byte(parts[2]), &bio); err != nil {
		return Person{}, fmt.Errorf("%s: %w", path, err)
	}
	// Open bio links in a new tab.
	p.Data.Bio = strings.ReplaceAll(bio.String(), "<a href=", `<a target="_blank" href=`)
	return p, nil
}

// loadPeople reads every people/*.md and fills in the relationships family-chart needs.
func (cfg *config) loadPeople() ([]Person, error) {
	paths, err := filepath.Glob(filepath.Join(cfg.dataPath, "people", "*.md"))
	if err != nil {
		return nil, err
	}
	people := make([]Person, len(paths))
	byID := map[string]*Person{}
	for i, path := range paths {
		if people[i], err = loadPerson(path); err != nil {
			return nil, err
		}
		p := &people[i]
		if m, _ := filepath.Glob(filepath.Join(cfg.dataPath, "avatars", p.ID+".*")); len(m) > 0 {
			p.Data.Avatar = "/data/avatars/" + filepath.Base(m[0])
		}
		byID[p.ID] = p
	}

	// Drop ids that have no file yet: family-chart breaks on them.
	known := func(p *Person, rel string, ids []string) []string {
		return slices.DeleteFunc(ids, func(id string) bool {
			if byID[id] == nil {
				cfg.logger.Warn("unknown id", "person", p.ID, rel, id)
				return true
			}
			return false
		})
	}

	for i := range people {
		p := &people[i]
		if p.Data.Gender != "M" && p.Data.Gender != "F" {
			cfg.logger.Warn("gender must be M or F", "person", p.ID, "gender", p.Data.Gender)
		}
		p.Rels.Parents = known(p, "parent", p.Rels.Parents)
		p.Data.Marriages = slices.DeleteFunc(p.Data.Marriages, func(m Marriage) bool {
			if byID[m.Spouse] == nil {
				cfg.logger.Warn("unknown id", "person", p.ID, "spouse", m.Spouse)
				return true
			}
			return false
		})

		for _, id := range p.Rels.Parents {
			parent := byID[id]
			parent.Rels.Children = append(parent.Rels.Children, p.ID)
		}
		// Marriages go both ways, so only one of the two files has to list it.
		for j := range p.Data.Marriages {
			m := &p.Data.Marriages[j]
			spouse := byID[m.Spouse]
			m.Name = spouse.Data.First + " " + spouse.Data.Last
			if !slices.Contains(p.Rels.Spouses, m.Spouse) {
				p.Rels.Spouses = append(p.Rels.Spouses, m.Spouse)
			}
			if !slices.ContainsFunc(spouse.Data.Marriages, func(o Marriage) bool { return o.Spouse == p.ID }) {
				name := p.Data.First + " " + p.Data.Last
				spouse.Data.Marriages = append(spouse.Data.Marriages, Marriage{Spouse: p.ID, Name: name, Date: m.Date, Place: m.Place})
			}
			if !slices.Contains(spouse.Rels.Spouses, p.ID) {
				spouse.Rels.Spouses = append(spouse.Rels.Spouses, p.ID)
			}
		}
	}
	return people, nil
}

// GET /api/people
func (cfg *config) handlerPeople(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cfg.people)
}

// GET /api/people/{id}
func (cfg *config) handlerPerson(w http.ResponseWriter, r *http.Request) {
	i := slices.IndexFunc(cfg.people, func(p Person) bool { return p.ID == r.PathValue("id") })
	if i == -1 {
		http.Error(w, "no person found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cfg.people[i])
}
