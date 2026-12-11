package scanner

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const MaxItems = 16

var DefaultKeys = []string{"1", "2", "3", "q", "w", "e", "a", "s", "d", "4", "r", "f", "z", "x", "c", "v"}

type Item struct {
	Name, Path, Icon, Key string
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
	candidates := make([]entry, 0, MaxItems)
	childrenByPath := make(map[string][]Item)
	categoryIcons := make(map[string]string)
	for _, e := range entries {
		if !e.dir && strings.EqualFold(filepath.Ext(e.name), ".png") {
			continue
		}
		if e.dir {
			children, icon, err := scanChildren(e.path)
			if err != nil {
				return nil, err
			}
			if len(children) == 0 {
				continue
			}
			childrenByPath[e.path] = children
			categoryIcons[e.path] = icon
		}
		candidates = append(candidates, e)
		if len(candidates) == MaxItems {
			break
		}
	}
	assignKeys(candidates)
	items := make([]Item, 0, len(candidates))
	for _, e := range candidates {
		name, key := parseKey(e.name)
		item := Item{Name: name, Path: e.path, Key: key}
		if e.dir {
			item.Directory = true
			item.Children = childrenByPath[e.path]
			item.Icon = categoryIcons[e.path]
			if custom := icons[strings.ToLower(name)]; custom != "" {
				item.Icon = custom
			}
		} else {
			item.Icon = icons[strings.ToLower(strings.TrimSuffix(name, filepath.Ext(name)))]
		}
		items = append(items, item)
	}
	return items, nil
}

func scanChildren(dir string) ([]Item, string, error) {
	entries, err := readEntries(dir)
	if err != nil {
		return nil, "", err
	}
	icons := iconNames(entries)
	targets := make([]entry, 0, len(entries))
	for _, e := range entries {
		if e.dir || !strings.EqualFold(filepath.Ext(e.name), ".png") {
			targets = append(targets, e)
		}
	}
	if len(targets) > MaxItems {
		targets = targets[:MaxItems]
	}
	assignKeys(targets)
	items := make([]Item, 0, len(targets))
	for _, e := range targets {
		name, key := parseKey(e.name)
		items = append(items, Item{
			Name: name, Path: e.path, Icon: icons[strings.ToLower(strings.TrimSuffix(name, filepath.Ext(name)))],
			Key: key, Directory: e.dir,
		})
	}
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

func parseKey(name string) (string, string) {
	if len(name) >= 3 && name[0] == '[' && name[2] == ']' && validKey(name[1:2]) {
		return name[3:], strings.ToLower(name[1:2])
	}
	return name, ""
}

func assignKeys(entries []entry) {
	reserved := make(map[string]bool, len(DefaultKeys))
	for _, e := range entries {
		_, key := parseKey(e.name)
		if key != "" {
			reserved[key] = true
		}
	}
	claimed := make(map[string]bool, len(reserved))
	for i := range entries {
		name, key := parseKey(entries[i].name)
		if key != "" && !claimed[key] {
			claimed[key] = true
			entries[i].name = "[" + key + "]" + name
			continue
		}
		entries[i].name = name
		for _, candidate := range DefaultKeys {
			if !reserved[candidate] {
				entries[i].name = "[" + candidate + "]" + name
				reserved[candidate] = true
				break
			}
		}
	}
}
