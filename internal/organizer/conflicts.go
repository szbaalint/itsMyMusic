package organizer

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Conflict struct {
	Target   string
	Versions []Proposal
}

func (p *Plan) add(item Proposal) {
	p.Items = append(p.Items, item)
	p.Count++
	for _, extra := range item.extras {
		p.Removed = append(p.Removed, extra.Source)
	}
}

func (item Proposal) hash(root string) (string, error) {
	if err := item.validateSource(root); err != nil {
		return "", err
	}
	f, err := os.Open(filepath.Join(root, item.Source))
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", err
	}
	if n != item.original.Size() {
		return "", fmt.Errorf("Megváltozott a fájl: %s", item.Source)
	}
	return fmt.Sprintf("%d:%x", n, h.Sum(nil)), item.validateSource(root)
}

func (item Proposal) verify(root string) error {
	digest, err := item.hash(root)
	if err != nil {
		return err
	}
	if digest != item.digest {
		return fmt.Errorf("Megváltozott a fájl tartalma: %s", item.Source)
	}
	return nil
}

func (p *Plan) compare(group []Proposal) {
	conflict := Conflict{Target: group[0].Target}
	seen := map[string]int{}
	for _, item := range group {
		digest, err := item.hash(p.root)
		if err != nil {
			for _, file := range group {
				file.Reason = "Nem sikerült összehasonlítani: " + err.Error()
				p.Items = append(p.Items, file)
			}
			return
		}
		item.digest = digest
		if i, ok := seen[digest]; ok {
			v := &conflict.Versions[i]
			v.extras = append(v.extras, item)
		} else {
			seen[digest] = len(conflict.Versions)
			conflict.Versions = append(conflict.Versions, item)
		}
	}
	if len(conflict.Versions) == 1 {
		p.add(conflict.Versions[0])
		return
	}
	p.Conflicts = append(p.Conflicts, conflict)
}

// Keep is a one-based version number. Zero requires a name for every version.
type ConflictDecision struct {
	Keep  int
	Names []string
}

// Validate every group before modifying the preview.
func (p *Plan) ResolveConflicts(decisions []ConflictDecision) error {
	invalid := fmt.Errorf("Válassz egy változatot vagy adj külön nevet minden fájlnak.")
	if len(decisions) != len(p.Conflicts) || len(decisions) == 0 {
		return invalid
	}
	used := map[string]bool{}
	for _, item := range p.Items {
		if item.Reason == "" {
			used[strings.ToUpper(item.Target)] = true
		}
	}
	var approved []Proposal
	for i, c := range p.Conflicts {
		d := decisions[i]
		if d.Keep < 0 || d.Keep > len(c.Versions) || (d.Keep == 0 && len(d.Names) != len(c.Versions)) || (d.Keep != 0 && len(d.Names) != 0) {
			return invalid
		}
		var keep, drop []Proposal
		for j, v := range c.Versions {
			name := filepath.Base(c.Target)
			if d.Keep == 0 {
				name = d.Names[j]
			} else if d.Keep != j+1 {
				drop = append(drop, v)
				drop = append(drop, v.extras...)
				continue
			}
			if name == "" || deviceName.MatchString(name) || ValidateCollectionFolder(name) != nil || !strings.EqualFold(filepath.Ext(name), filepath.Ext(v.Source)) || name == filepath.Ext(name) {
				return fmt.Errorf("Érvénytelen fájlnév vagy megváltozott kiterjesztés: %s", name)
			}
			v.Target = filepath.Join(filepath.Dir(c.Target), name)
			key := strings.ToUpper(v.Target)
			if used[key] {
				return fmt.Errorf("Foglalt célnév: %s", name)
			}
			used[key] = true
			if err := v.validate(p.root); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			keep = append(keep, v)
		}
		if len(keep) == 0 || len(drop) > 0 && len(keep) != 1 {
			return invalid
		}
		if len(drop) > 0 {
			keep[0].extras = append(append([]Proposal(nil), keep[0].extras...), drop...)
		}
		approved = append(approved, keep...)
	}
	for _, v := range approved {
		p.add(v)
	}
	p.Conflicts = nil
	return nil
}
