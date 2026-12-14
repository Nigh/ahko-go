package scanner

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const MaxItems = 16

var DefaultKeys = []string{"1", "2", "3", "q", "w", "e", "a", "s", "d", "4", "r", "f", "z", "x", "c", "v"}

type Privilege uint8

const (
	Standard Privilege = iota
	Admin
)

type Item struct {
	Name, Path, Icon, Key string
	Privilege             Privilege
	Directory             bool
	Children              []Item
}

type entry struct {
	name, path string
	dir        bool
}

func Scan(root string) ([]Item, error) {
	entries, err := readEntries(root)
	if err != nil {
		return nil, err
	}
	icons := iconNames(entries)
	items := make([]Item, 0, MaxItems)
	for _, e := range entries {
		if !e.dir && strings.EqualFold(filepath.Ext(e.name), ".png") {
			continue
		}
		item := newItem(e, Standard)
		if e.dir {
			children, icon, err := scanChildren(e.path, item.Privilege)
			if err != nil {
				return nil, err
			}
			if len(children) == 0 {
				continue
			}
			item.Children, item.Icon = children, icon
			if custom := icons[strings.ToLower(item.Name)]; custom != "" {
				item.Icon = custom
			}
		} else {
			item.Icon = icons[strings.ToLower(strings.TrimSuffix(item.Name, filepath.Ext(item.Name)))]
		}
		items = append(items, item)
		if len(items) == MaxItems {
			break
		}
	}
	assignKeys(items)
	return items, nil
}

func scanChildren(dir string, privilege Privilege) ([]Item, string, error) {
	entries, err := readEntries(dir)
	if err != nil {
		return nil, "", err
	}
	icons := iconNames(entries)
	items := make([]Item, 0, min(len(entries), MaxItems))
	for _, e := range entries {
		if !e.dir && strings.EqualFold(filepath.Ext(e.name), ".png") {
			continue
		}
		item := newItem(e, privilege)
		item.Icon = icons[strings.ToLower(strings.TrimSuffix(item.Name, filepath.Ext(item.Name)))]
		items = append(items, item)
		if len(items) == MaxItems {
			break
		}
	}
	assignKeys(items)
	return items, icons["_icon"], nil
}

func readEntries(root string) ([]entry, error) {
	files, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	entries := make([]entry, 0, len(files))
	for _, f := range files {
		entries = append(entries, entry{name: f.Name(), path: filepath.Join(root, f.Name()), dir: f.IsDir()})
	}
	sort.Slice(entries, func(i, j int) bool {
		a, b := strings.ToLower(entries[i].name), strings.ToLower(entries[j].name)
		if a == b {
			return entries[i].name < entries[j].name
		}
		return a < b
	})
	return entries, nil
}

func iconNames(entries []entry) map[string]string {
	icons := make(map[string]string)
	for _, e := range entries {
		if e.dir || !strings.EqualFold(filepath.Ext(e.name), ".png") {
			continue
		}
		key := strings.ToLower(strings.TrimSuffix(e.name, filepath.Ext(e.name)))
		if _, ok := icons[key]; !ok {
			icons[key] = e.path
		}
	}
	return icons
}

func validKey(key string) bool {
	key = strings.ToLower(key)
	for _, candidate := range DefaultKeys {
		if candidate == key {
			return true
		}
	}
	return false
}

func newItem(e entry, inherited Privilege) Item {
	item := Item{Name: e.name, Path: e.path, Directory: e.dir, Privilege: inherited}
	forceStandard := false
	for strings.HasPrefix(item.Name, "[") {
		prefix, rest, ok := strings.Cut(item.Name[1:], "]")
		if !ok {
			break
		}
		key := strings.ReplaceAll(strings.ReplaceAll(prefix, "+", ""), "-", "")
		if key != "" && item.Key == "" && validKey(key) {
			item.Key = strings.ToLower(key)
		} else if key != "" || prefix == "" {
			break
		}
		// A minus wins even when the signs are in separate prefixes.
		if strings.Contains(prefix, "-") {
			item.Privilege = Standard
			forceStandard = true
		} else if !forceStandard && strings.Contains(prefix, "+") {
			item.Privilege = Admin
		}
		item.Name = rest
	}
	return item
}

func assignKeys(items []Item) {
	reserved := make(map[string]bool, len(DefaultKeys))
	for i := range items {
		key := items[i].Key
		if reserved[key] {
			items[i].Key = ""
		} else if key != "" {
			reserved[key] = true
		}
	}
	for i := range items {
		if items[i].Key != "" {
			continue
		}
		for _, candidate := range DefaultKeys {
			if !reserved[candidate] {
				items[i].Key = candidate
				reserved[candidate] = true
				break
			}
		}
	}
}
