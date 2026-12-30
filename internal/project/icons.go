package project

import (
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"slices"

	"github.com/stevetosak/booster/internal/icon"
	"github.com/stevetosak/booster/internal/jsonfile"
)

// iconsName is a file of its own for the reason of marksName. An icon belongs to the
// letters of a mark, which stay with a Project through a new name and a new folder.
const iconsName = "project-icons.json"

var iconsForm = jsonfile.Form{Reads: 1, Writes: 1}

type iconsFile struct {
	Version int        `json:"version"`
	Icons   []KeptIcon `json:"icons"`
}

type KeptIcon struct {
	Mark    string     `json:"mark"`
	Icon    *icon.Icon `json:"icon,omitempty"`
	Before  *icon.Icon `json:"before,omitempty"`
	Letters bool       `json:"letters,omitempty"`
}

func (k KeptIcon) shown() *icon.Icon {
	if k.Letters {
		return nil
	}
	return k.Icon
}

type Look string

const (
	LookLetters Look = "letters"
	LookIcon    Look = "icon"
	LookBefore  Look = "before"
)

var (
	ErrNoIcon = errors.New("the Project has no such icon")
	errNoMark = errors.New("the Project has no mark now, so it can keep no icon")
)

func (r *Registry) iconsPath() string { return filepath.Join(filepath.Dir(r.path), iconsName) }

func (r *Registry) loadIcons() (iconsFile, error) {
	f := iconsFile{Version: iconsForm.Writes}
	if _, err := jsonfile.Read(r.iconsPath(), &f); err != nil {
		return f, err
	}
	if err := iconsForm.Check(r.iconsPath(), f.Version); err != nil {
		return f, err
	}
	f.Version = iconsForm.Writes
	for n := range f.Icons {
		f.Icons[n].Icon, f.Icons[n].Before = sound(f.Icons[n].Icon), sound(f.Icons[n].Before)
	}
	return f, nil
}

func sound(i *icon.Icon) *icon.Icon {
	if i == nil || i.Check() != nil {
		return nil
	}
	return i
}

func (f *iconsFile) of(mark string) *KeptIcon {
	i := slices.IndexFunc(f.Icons, func(k KeptIcon) bool { return k.Mark == mark })
	if i < 0 {
		f.Icons = append(f.Icons, KeptIcon{Mark: mark})
		i = len(f.Icons) - 1
	}
	return &f.Icons[i]
}

func (r *Registry) icons(marks []*Mark) []*icon.Icon {
	f, err := r.loadIcons()
	fault := ""
	if err != nil {
		f, fault = iconsFile{}, err.Error()
	}
	if fault != r.iconsFault && fault != "" {
		log.Printf("project: the Projects show no icons: %s", fault)
	}
	r.iconsFault = fault
	out := make([]*icon.Icon, len(marks))
	for i, m := range marks {
		if m != nil {
			out[i] = f.of(m.Letters).shown()
		}
	}
	return out
}

// IconOf is what a Project keeps of its icon, and the icons of the others.
func (r *Registry) IconOf(name string) (kept KeptIcon, others []icon.Icon, err error) {
	err = r.changeIcon(name, func(k *KeptIcon, all []KeptIcon) error {
		kept = *k
		for _, other := range all {
			if other.Mark != k.Mark && other.Icon != nil {
				others = append(others, *other.Icon)
			}
		}
		return errNoChange
	})
	return kept, others, err
}

func (r *Registry) KeepIcon(name string, i icon.Icon) error {
	if err := i.Check(); err != nil {
		return err
	}
	return r.changeIcon(name, func(k *KeptIcon, _ []KeptIcon) error {
		if k.Icon != nil {
			k.Before = k.Icon
		}
		k.Icon, k.Letters = &i, false
		return nil
	})
}

func (r *Registry) ShowIcon(name string, look Look) error {
	return r.changeIcon(name, func(k *KeptIcon, _ []KeptIcon) error {
		switch {
		case look == LookLetters:
			k.Letters = true
		case look == LookIcon && k.Icon != nil:
			k.Letters = false
		case look == LookBefore && k.Before != nil:
			k.Icon, k.Before, k.Letters = k.Before, k.Icon, false
		case look == LookIcon || look == LookBefore:
			return ErrNoIcon
		default:
			return fmt.Errorf("%w: %q is no look of a mark", ErrInvalid, look)
		}
		return nil
	})
}

var errNoChange = errors.New("nothing changes")

func (r *Registry) changeIcon(name string, change func(k *KeptIcon, all []KeptIcon) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	f, err := r.load()
	if err != nil {
		return err
	}
	p := f.index(name)
	if p < 0 {
		return fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	mark := r.marks(f.Projects)[p]
	if mark == nil {
		return errNoMark
	}
	icons, err := r.loadIcons()
	if err != nil {
		return err
	}
	kept := icons.of(mark.Letters)
	switch err := change(kept, icons.Icons); {
	case errors.Is(err, errNoChange):
		return nil
	case err != nil:
		return err
	}
	return jsonfile.WriteDurable(r.iconsPath(), icons)
}
