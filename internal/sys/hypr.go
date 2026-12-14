package sys

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Bind is one Hyprland keybind.
type Bind struct {
	Mods        string
	Modmask     int
	Key         string
	Dispatcher  string
	RawDispatch string
	Arg         string
	Description string
	Submap      string
	Executable  bool
}

// Combo is the human readable key combination.
func (b Bind) Combo() string {
	if b.Mods == "" || b.Mods == "-" {
		return b.Key
	}
	return b.Mods + " + " + b.Key
}

// Action merges the argument and the description for display.
func (b Bind) Action() string {
	arg := strings.TrimSpace(b.Arg)
	desc := strings.TrimSpace(b.Description)
	switch {
	case arg != "" && desc != "":
		return arg + "  ·  " + desc
	case desc != "":
		return desc
	default:
		return arg
	}
}

type rawBind struct {
	Modmask     int             `json:"modmask"`
	Key         string          `json:"key"`
	Dispatcher  string          `json:"dispatcher"`
	Arg         json.RawMessage `json:"arg"`
	Description string          `json:"description"`
	Submap      string          `json:"submap"`
}

// LoadBinds reads the active binds from Hyprland and enriches them with
// comments found in the Hyprland configuration.
func LoadBinds() ([]Bind, error) {
	if !Exists("hyprctl") {
		return nil, errors.New("hyprctl is not installed")
	}
	out, err := Run(8*time.Second, "hyprctl", "binds", "-j")
	if err != nil {
		return nil, err
	}
	binds, err := ParseBinds([]byte(out))
	if err != nil {
		return nil, err
	}
	comments := LoadBindComments()
	for i := range binds {
		if binds[i].Description == "" {
			if c, ok := comments[comboKey(binds[i].Mods, binds[i].Key)]; ok {
				binds[i].Description = c
			}
		}
	}
	sort.SliceStable(binds, func(i, j int) bool {
		if binds[i].Modmask != binds[j].Modmask {
			return binds[i].Modmask > binds[j].Modmask
		}
		return strings.ToLower(binds[i].Key) < strings.ToLower(binds[j].Key)
	})
	return binds, nil
}

// ParseBinds parses the JSON array printed by "hyprctl binds -j".
func ParseBinds(data []byte) ([]Bind, error) {
	var raw []rawBind
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	binds := make([]Bind, 0, len(raw))
	for _, r := range raw {
		dispatcher, executable := NormalizeDispatcher(r.Dispatcher)
		binds = append(binds, Bind{
			Mods:        ModsString(r.Modmask),
			Modmask:     r.Modmask,
			Key:         displayKey(r.Key),
			Dispatcher:  dispatcher,
			RawDispatch: r.Dispatcher,
			Arg:         rawArg(r.Arg),
			Description: r.Description,
			Submap:      r.Submap,
			Executable:  executable,
		})
	}
	return binds, nil
}

func rawArg(raw json.RawMessage) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return strings.Trim(trimmed, `"`)
}

// NormalizeDispatcher converts the JSON dispatcher value to a name that
// "hyprctl dispatch" understands. The second result reports whether the bind
// can be replayed safely.
func NormalizeDispatcher(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "HL.Dispatcher(") && strings.HasSuffix(s, ")") {
		inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "HL.Dispatcher("), ")"))
		if inner == "exec_cmd" {
			inner = "exec"
		}
		// Hyprland 0.5x reports typed dispatchers with index arguments that
		// cannot be replayed outside the internal config state.
		return inner, false
	}
	if s == "" || strings.HasPrefix(s, "function:") || strings.ContainsAny(s, " \t") {
		return "", false
	}
	if strings.Contains(s, "0x") {
		return "", false
	}
	return s, true
}

// ModsString renders a Hyprland modmask.
func ModsString(mask int) string {
	parts := make([]string, 0, 4)
	for _, mod := range []struct {
		bit  int
		name string
	}{
		{64, "SUPER"},
		{4, "CTRL"},
		{8, "ALT"},
		{1, "SHIFT"},
		{2, "CAPS"},
		{16, "MOD2"},
		{32, "MOD3"},
		{128, "MOD5"},
	} {
		if mask&mod.bit != 0 {
			parts = append(parts, mod.name)
		}
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, " + ")
}

func displayKey(key string) string {
	if key == "" {
		return "(mouse)"
	}
	return key
}

// LoadBindComments maps key combinations to inline comments found in the
// Hyprland configuration files.
func LoadBindComments() map[string]string {
	comments := map[string]string{}
	home, err := os.UserHomeDir()
	if err != nil {
		return comments
	}
	dir := filepath.Join(home, ".config", "hypr")
	paths := []string{filepath.Join(dir, "hyprland.conf")}
	if matches, err := filepath.Glob(filepath.Join(dir, "*.conf")); err == nil {
		paths = append(paths, matches...)
	}

	seen := map[string]bool{}
	for _, path := range paths {
		if seen[path] {
			continue
		}
		seen[path] = true
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "bind") {
				continue
			}
			eq := strings.Index(line, "=")
			if eq < 0 {
				continue
			}
			body := line[eq+1:]
			comment := ""
			if idx := strings.LastIndex(body, " #"); idx >= 0 {
				comment = strings.TrimSpace(body[idx+1:])
				comment = strings.TrimPrefix(comment, "#")
				comment = strings.TrimSpace(comment)
				body = body[:idx]
			}
			if comment == "" {
				continue
			}
			fields := strings.Split(body, ",")
			if len(fields) < 2 {
				continue
			}
			mods := strings.TrimSpace(fields[0])
			key := strings.TrimSpace(fields[1])
			comments[comboKey(mods, key)] = comment
		}
	}
	return comments
}

// comboKey normalizes a modifier list and key so config and hyprctl values
// match each other.
func comboKey(mods, key string) string {
	modifiers := strings.FieldsFunc(strings.ToLower(mods), func(r rune) bool {
		return r == ' ' || r == '+' || r == ',' || r == '_'
	})
	sort.Strings(modifiers)
	return strings.Join(modifiers, "+") + "|" + strings.ToLower(strings.TrimSpace(key))
}

// DispatchBind runs the bind through hyprctl.
func DispatchBind(b Bind) (string, error) {
	if !b.Executable {
		return "", errors.New("this bind uses a Hyprland callback and cannot be replayed with hyprctl dispatch")
	}
	if b.Dispatcher == "" {
		return "", errors.New("unknown dispatcher for this bind")
	}
	args := []string{"dispatch", b.Dispatcher}
	if arg := strings.TrimSpace(b.Arg); arg != "" {
		args = append(args, arg)
	}
	return Run(8*time.Second, "hyprctl", args...)
}
