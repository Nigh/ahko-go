package config

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Config struct {
	WatchFolder, Hotkey       string
	Fullscreen                bool
	ShowAt                    int
	AutoStart                 bool
	AutoStartAdmin            bool
	AutoUpdate                bool
	Scale                     float64
	Opacity                   uint8
	Theme, Background, Border string
	Extra                     map[string]map[string]string
}

type Hotkey struct {
	Modifiers string
	Key       string
}

func Defaults() Config {
	return Config{Hotkey: "!q", ShowAt: 10, Scale: 1, Opacity: 86, Theme: "simple", Extra: map[string]map[string]string{}}
}

func ValidateAppearance(theme, background, border string) error {
	switch theme {
	case "simple", "sakura", "neon", "cyberpunk", "ice", "starry", "blueprint", "magical", "tarot":
	default:
		return fmt.Errorf("unknown launcher theme %q", theme)
	}
	if err := validateColor(background); err != nil {
		return err
	}
	return validateColor(border)
}

func validateColor(color string) error {
	if color == "" {
		return nil
	}
	if (len(color) == 7 || len(color) == 9) && color[0] == '#' {
		if _, err := strconv.ParseUint(color[1:], 16, 32); err == nil {
			return nil
		}
	}
	return fmt.Errorf("Use #RRGGBB or #RRGGBBAA, or leave blank for the default.")
}

func ParseHotkey(s string) (Hotkey, error) {
	var h Hotkey
	seen := [4]bool{}
	for len(s) > 0 {
		index := -1
		switch s[0] {
		case '^':
			index = 0
		case '!':
			index = 1
		case '+':
			index = 2
		case '#':
			index = 3
		default:
			goto key
		}
		if seen[index] {
			return Hotkey{}, fmt.Errorf("duplicate hotkey modifier %q", s[0])
		}
		seen[index] = true
		s = s[1:]
	}
key:
	if len(s) == 1 && ((s[0] >= 'a' && s[0] <= 'z') || (s[0] >= 'A' && s[0] <= 'Z') || (s[0] >= '0' && s[0] <= '9')) {
		h.Key = strings.ToUpper(s)
	} else if len(s) >= 2 && (s[0] == 'f' || s[0] == 'F') {
		n, err := strconv.Atoi(s[1:])
		if err != nil || n < 1 || n > 12 || strconv.Itoa(n) != s[1:] {
			return Hotkey{}, fmt.Errorf("invalid hotkey key %q", s)
		}
		h.Key = "F" + strconv.Itoa(n)
	} else {
		return Hotkey{}, fmt.Errorf("invalid hotkey key %q", s)
	}
	for i, mod := range []string{"Ctrl", "Alt", "Shift", "Win"} {
		if seen[i] {
			if h.Modifiers != "" {
				h.Modifiers += "+"
			}
			h.Modifiers += mod
		}
	}
	return h, nil
}

func (h Hotkey) AHK() string {
	var b strings.Builder
	for _, mod := range strings.Split(h.Modifiers, "+") {
		switch mod {
		case "Ctrl":
			b.WriteByte('^')
		case "Alt":
			b.WriteByte('!')
		case "Shift":
			b.WriteByte('+')
		case "Win":
			b.WriteByte('#')
		}
	}
	return b.String() + h.Key
}

var legacyThemes = map[string]struct{ fill, border string }{
	"dark":   {},
	"light":  {"#F7F9FD", "#7789A6"},
	"ocean":  {"#0A2C45", "#4DC9F5"},
	"forest": {"#14332A", "#79D19F"},
}

func Load(path string) (Config, error) {
	data, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer data.Close()
	c := Defaults()
	c.Extra = make(map[string]map[string]string)
	section := ""
	scanner := bufio.NewScanner(data)
	for line := 1; scanner.Scan(); line++ {
		s := strings.TrimSpace(scanner.Text())
		if s == "" || strings.HasPrefix(s, ";") || strings.HasPrefix(s, "#") {
			continue
		}
		if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
			section = strings.TrimSpace(s[1 : len(s)-1])
			if section == "" {
				return Config{}, fmt.Errorf("%s:%d: empty section", path, line)
			}
			continue
		}
		key, value, ok := strings.Cut(s, "=")
		if !ok || section == "" {
			return Config{}, fmt.Errorf("%s:%d: malformed setting", path, line)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if key == "" {
			return Config{}, fmt.Errorf("%s:%d: empty key", path, line)
		}
		if err := c.set(section, key, value); err != nil {
			return Config{}, fmt.Errorf("%s:%d: %w", path, line, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return Config{}, err
	}
	// Migrate old presets after reading overrides, regardless of INI key order.
	if old, ok := legacyThemes[c.Theme]; ok {
		c.Theme = "simple"
		if c.Background == "" {
			c.Background = old.fill
		}
		if c.Border == "" {
			c.Border = old.border
		}
	}
	return c, nil
}

func (c *Config) set(section, key, value string) error {
	boolean := func() (bool, error) { return strconv.ParseBool(value) }
	integer := func() (int, error) { return strconv.Atoi(value) }
	decimal := func() (float64, error) { return strconv.ParseFloat(value, 64) }
	var err error
	normalized := strings.ToLower(section + "." + key)
	switch normalized {
	case "dir.path":
		c.WatchFolder = value
	case "hotkey.key":
		c.Hotkey = value
	case "hotkey.fullscreen":
		c.Fullscreen, err = boolean()
	case "settings.showat":
		c.ShowAt, err = integer()
	case "settings.autostart":
		c.AutoStart, err = boolean()
	case "settings.autostart_admin":
		c.AutoStartAdmin, err = boolean()
	case "settings.scale":
		c.Scale, err = decimal()
		if err == nil && (math.IsNaN(c.Scale) || math.IsInf(c.Scale, 0) || c.Scale < 0.5 || c.Scale > 2) {
			err = fmt.Errorf("scale out of range: %v", c.Scale)
		}
	case "settings.opacity":
		var n int
		n, err = integer()
		if err == nil && (n < 1 || n > 100) {
			err = fmt.Errorf("opacity out of range: %d", n)
		}
		c.Opacity = uint8(n)
	case "settings.theme":
		c.Theme = strings.ToLower(value)
		if _, ok := legacyThemes[c.Theme]; ok {
			return nil
		}
		return ValidateAppearance(c.Theme, "", "")
	case "settings.background":
		c.Background = value
		return validateColor(value)
	case "settings.border":
		c.Border = value
		return validateColor(value)
	case "update.autoupdate":
		c.AutoUpdate, err = boolean()
	default:
		if c.Extra[section] == nil {
			c.Extra[section] = make(map[string]string)
		}
		c.Extra[section][key] = value
	}
	return err
}

func Save(path string, c Config) error {
	if err := ValidateAppearance(c.Theme, c.Background, c.Border); err != nil {
		return err
	}
	sections := map[string]map[string]string{
		"dir":    {"path": c.WatchFolder},
		"hotkey": {"key": c.Hotkey, "fullscreen": strconv.FormatBool(c.Fullscreen)},
		"settings": {
			"showat":          strconv.Itoa(c.ShowAt),
			"autostart":       strconv.FormatBool(c.AutoStart),
			"autostart_admin": strconv.FormatBool(c.AutoStartAdmin),
			"scale":           strconv.FormatFloat(c.Scale, 'f', -1, 64),
			"opacity":         strconv.Itoa(int(c.Opacity)),
			"theme":           c.Theme,
			"background":      c.Background,
			"border":          c.Border,
		},
		"update": {"autoupdate": strconv.FormatBool(c.AutoUpdate)},
	}
	extraNames := make([]string, 0, len(c.Extra))
	for section := range c.Extra {
		extraNames = append(extraNames, section)
	}
	sort.Strings(extraNames)
	for _, section := range extraNames {
		target := section
		switch strings.ToLower(section) {
		case "dir", "hotkey", "settings", "update":
			target = strings.ToLower(section)
		}
		if sections[target] == nil {
			sections[target] = make(map[string]string)
		}
		for key, value := range c.Extra[section] {
			if !known(section, key) {
				sections[target][key] = value
			}
		}
	}
	var b strings.Builder
	order := []string{"dir", "hotkey", "settings", "update"}
	extraSections := make([]string, 0, len(sections)-len(order))
	for section := range sections {
		if !contains(order, section) {
			extraSections = append(extraSections, section)
		}
	}
	sort.Strings(extraSections)
	order = append(order, extraSections...)
	for _, section := range order {
		values, ok := sections[section]
		if !ok {
			continue
		}
		fmt.Fprintf(&b, "[%s]\n", section)
		keys := make([]string, 0, len(values))
		for key := range values {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			fmt.Fprintf(&b, "%s=%s\n", key, values[key])
		}
		b.WriteByte('\n')
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err = tmp.WriteString(b.String()); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

func known(section, key string) bool {
	switch strings.ToLower(section + "." + key) {
	case "dir.path", "hotkey.key", "hotkey.fullscreen", "settings.showat", "settings.autostart", "settings.autostart_admin",
		"settings.scale", "settings.opacity", "settings.theme", "settings.background", "settings.border", "update.autoupdate":
		return true
	default:
		return false
	}
}

func contains(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}
