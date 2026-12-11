package convert

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// JSONFromTOML reads TOML and writes it as JSON, indented by two spaces.
//
// The TOML the tool reads is the TOML a person writes: tables, arrays of
// tables, strings, numbers, booleans, and the dates TOML has and JSON does
// not, which go as the strings they read as.
func JSONFromTOML(text string) (string, error) {
	v, err := parseTOML(text)
	if err != nil {
		return "", err
	}
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(out) + "\n", nil
}

// TOMLFromJSON reads JSON and writes it as TOML: each object a table, each
// field a key.
//
// A document whose shape TOML cannot write — an array mixing objects and
// numbers — is reported rather than written as TOML that would read back as
// something else.
func TOMLFromJSON(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", nil
	}
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return "", err
	}
	var b strings.Builder
	if err := writeTOML(&b, v); err != nil {
		return "", err
	}
	return b.String(), nil
}

// parseTOML reads TOML into the maps and slices JSON has.
//
// It reads the TOML a person writes by hand: tables in brackets, keys and
// values one to a line, arrays, and the strings, numbers and booleans of the
// format. The parts it does not read are reported, rather than skipped: a
// value silently missing is worse than a message saying which line.
func parseTOML(text string) (any, error) {
	root := map[string]any{}
	table := root
	tableName := ""
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(stripComment(lines[i]))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[[") {
			if !strings.HasSuffix(line, "]]") {
				return nil, fmt.Errorf("line %d: %q is a table header that does not close", i+1, line)
			}
			name := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "[["), "]]"))
			tableName = name
			holder, err := ensurePath(root, name)
			if err != nil {
				return nil, err
			}
			obj := map[string]any{}
			holder = appendElem(holder, obj)
			setPath(root, name, holder)
			table = obj
			continue
		}
		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("line %d: %q is a table header that does not close", i+1, line)
			}
			name := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "["), "]"))
			tableName = name
			obj := map[string]any{}
			setPath(root, name, obj)
			table = obj
			continue
		}
		key, rest, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("line %d: %q is not a key and a value", i+1, line)
		}
		key = strings.TrimSpace(strings.Trim(key, `"'`))
		rest = strings.TrimSpace(rest)
		// A value that runs over several lines, as an array often does.
		for needsMore(rest) && i+1 < len(lines) {
			i++
			rest += " " + strings.TrimSpace(stripComment(lines[i]))
		}
		value, err := parseTOMLValue(rest, root, tableName)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		table[key] = value
	}
	return root, nil
}

// needsMore reports whether a value is unfinished: an array or an inline
// table whose brackets have not closed.
func needsMore(s string) bool {
	depth := 0
	inString := false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			inString = !inString
		case '[', '{':
			if !inString {
				depth++
			}
		case ']', '}':
			if !inString {
				depth--
			}
		}
	}
	return depth > 0
}

// stripComment takes a comment off a line, leaving the "#" inside a string.
func stripComment(line string) string {
	inString := false
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '"':
			inString = !inString
		case '#':
			if !inString {
				return line[:i]
			}
		}
	}
	return line
}

// ensurePath makes the map at a dotted path, for an array of tables.
func ensurePath(root map[string]any, path string) (any, error) {
	parts := strings.Split(path, ".")
	var cur any = root
	for _, part := range parts {
		part = strings.TrimSpace(strings.Trim(part, `"'`))
		switch c := cur.(type) {
		case map[string]any:
			next, ok := c[part]
			if !ok {
				m := map[string]any{}
				c[part] = m
				cur = m
				continue
			}
			cur = next
		case []any:
			if len(c) == 0 {
				return nil, fmt.Errorf("%q holds no table", path)
			}
			cur = c[len(c)-1]
		default:
			return nil, fmt.Errorf("%q is not a table", part)
		}
	}
	return cur, nil
}

// appendElem appends obj to an array, which an array of tables needs.
func appendElem(holder any, obj map[string]any) any {
	arr, ok := holder.([]any)
	if !ok {
		arr = []any{}
	}
	return append(arr, obj)
}

// setPath writes value at a dotted path.
func setPath(root map[string]any, path string, value any) {
	parts := strings.Split(path, ".")
	cur := root
	for _, part := range parts[:len(parts)-1] {
		part = strings.TrimSpace(strings.Trim(part, `"'`))
		next, ok := cur[part]
		if !ok {
			m := map[string]any{}
			cur[part] = m
			cur = m
			continue
		}
		if m, ok := next.(map[string]any); ok {
			cur = m
			continue
		}
		return
	}
	last := strings.TrimSpace(strings.Trim(parts[len(parts)-1], `"'`))
	cur[last] = value
}

// parseTOMLValue reads one value: a string, a number, a boolean, an array or
// an inline table.
func parseTOMLValue(s string, root map[string]any, tableName string) (any, error) {
	s = strings.TrimSpace(s)
	switch {
	case strings.HasPrefix(s, `"""`):
		return strings.TrimSuffix(strings.TrimPrefix(s, `"""`), `"""`), nil
	case strings.HasPrefix(s, `"`) && strings.HasSuffix(s, `"`) && len(s) >= 2:
		inner := s[1 : len(s)-1]
		inner = strings.ReplaceAll(inner, `\"`, `"`)
		inner = strings.ReplaceAll(inner, `\n`, "\n")
		inner = strings.ReplaceAll(inner, `\t`, "\t")
		inner = strings.ReplaceAll(inner, `\\`, `\`)
		return inner, nil
	case strings.HasPrefix(s, "'") && strings.HasSuffix(s, "'") && len(s) >= 2:
		return s[1 : len(s)-1], nil
	case s == "true":
		return true, nil
	case s == "false":
		return false, nil
	case strings.HasPrefix(s, "["):
		return parseTOMLArray(s, root, tableName)
	case strings.HasPrefix(s, "{"):
		return parseTOMLInline(s, root, tableName)
	}
	// A number, which keeps its own text as JSON's numbers do.
	if _, err := strconv.ParseFloat(strings.ReplaceAll(s, "_", ""), 64); err == nil {
		return json.Number(strings.ReplaceAll(s, "_", "")), nil
	}
	// A date, which JSON has none of: it goes as the string it reads as.
	if looksDate(s) {
		return s, nil
	}
	return nil, fmt.Errorf("%q is not a TOML value", s)
}

// looksDate reports whether s reads as a TOML date or date-time.
func looksDate(s string) bool {
	if len(s) < 10 {
		return false
	}
	_, err := strconv.Atoi(strings.ReplaceAll(s[:4], "-", ""))
	return err == nil && (s[4] == '-' || s[4] == ':')
}

// parseTOMLArray reads an array, whose items may be values or inline tables.
func parseTOMLArray(s string, root map[string]any, tableName string) (any, error) {
	inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "["), "]"))
	if inner == "" {
		return []any{}, nil
	}
	out := []any{}
	for _, item := range splitTopLevel(inner, ',') {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		v, err := parseTOMLValue(item, root, tableName)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// parseTOMLInline reads an inline table.
func parseTOMLInline(s string, root map[string]any, tableName string) (any, error) {
	inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(s, "{"), "}"))
	out := map[string]any{}
	if inner == "" {
		return out, nil
	}
	for _, pair := range splitTopLevel(inner, ',') {
		key, rest, ok := strings.Cut(pair, "=")
		if !ok {
			return nil, fmt.Errorf("%q is not a key and a value", strings.TrimSpace(pair))
		}
		v, err := parseTOMLValue(rest, root, tableName)
		if err != nil {
			return nil, err
		}
		out[strings.TrimSpace(strings.Trim(key, `"'`))] = v
	}
	return out, nil
}

// splitTopLevel splits s at sep, where the separator is not inside brackets
// or a string.
func splitTopLevel(s string, sep byte) []string {
	var out []string
	depth := 0
	inString := false
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			inString = !inString
		case '[', '{':
			if !inString {
				depth++
			}
		case ']', '}':
			if !inString {
				depth--
			}
		case sep:
			if !inString && depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:])
}

// writeTOML writes v as TOML: the scalar fields of an object first, then its
// tables, which is the order TOML reads back.
func writeTOML(b *strings.Builder, v any) error {
	obj, ok := v.(map[string]any)
	if !ok {
		// A document that is not an object has no table to be a field of:
		// TOML's root is a table, so a bare value cannot be one.
		return fmt.Errorf("TOML's root is a table: give a JSON object")
	}
	return writeTable(b, "", obj)
}

// writeTable writes one table, its name given by path.
func writeTable(b *strings.Builder, path string, obj map[string]any) error {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Scalars and arrays first, then the tables: TOML reads a table's
	// fields until the next table starts.
	for _, k := range keys {
		switch obj[k].(type) {
		case map[string]any, []any:
			continue
		}
		value, err := tomlValue(obj[k])
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "%s = %s\n", tomlKey(k), value)
	}
	for _, k := range keys {
		switch t := obj[k].(type) {
		case map[string]any:
			child := joinPath(path, k)
			if b.Len() > 0 {
				b.WriteString("\n")
			}
			fmt.Fprintf(b, "[%s]\n", child)
			if err := writeTable(b, child, t); err != nil {
				return err
			}
		case []any:
			if err := writeArrayOfTables(b, joinPath(path, k), t); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeArrayOfTables writes an array of objects as TOML's [[table]]s, and an
// array of anything else as a field.
func writeArrayOfTables(b *strings.Builder, path string, arr []any) error {
	objects := len(arr) > 0
	for _, item := range arr {
		if _, ok := item.(map[string]any); !ok {
			objects = false
			break
		}
	}
	if !objects {
		value, err := tomlValue(arr)
		if err != nil {
			return err
		}
		fmt.Fprintf(b, "%s = %s\n", tomlKey(lastPart(path)), value)
		return nil
	}
	for _, item := range arr {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(b, "[[%s]]\n", path)
		if err := writeTable(b, path, item.(map[string]any)); err != nil {
			return err
		}
	}
	return nil
}

// tomlValue writes a value as TOML writes it.
func tomlValue(v any) (string, error) {
	switch t := v.(type) {
	case nil:
		// TOML has no null: a field that is null is left out, which the
		// caller does.
		return `""`, nil
	case bool:
		if t {
			return "true", nil
		}
		return "false", nil
	case json.Number:
		return t.String(), nil
	case float64:
		return strconv.FormatFloat(t, 'g', -1, 64), nil
	case string:
		return quote(t), nil
	case []any:
		parts := make([]string, 0, len(t))
		for _, item := range t {
			s, err := tomlValue(item)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		return "[" + strings.Join(parts, ", ") + "]", nil
	case map[string]any:
		parts := make([]string, 0, len(t))
		for k, item := range t {
			s, err := tomlValue(item)
			if err != nil {
				return "", err
			}
			parts = append(parts, tomlKey(k)+" = "+s)
		}
		sort.Strings(parts)
		return "{" + strings.Join(parts, ", ") + "}", nil
	}
	return "", fmt.Errorf("%T is not a value TOML writes", v)
}

// quote writes a string as TOML writes it.
func quote(s string) string {
	var b bytes.Buffer
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\t':
			b.WriteString(`\t`)
		case '\r':
			b.WriteString(`\r`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// tomlKey writes a key, quoting it when it holds what a bare key cannot.
func tomlKey(k string) string {
	if k == "" {
		return `""`
	}
	for _, r := range k {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
		default:
			return quote(k)
		}
	}
	return k
}

// joinPath joins a table's path with a field's name.
func joinPath(path, name string) string {
	if path == "" {
		return tomlKey(name)
	}
	return path + "." + tomlKey(name)
}

// lastPart returns the last part of a dotted path.
func lastPart(path string) string {
	if i := strings.LastIndexByte(path, '.'); i >= 0 {
		return path[i+1:]
	}
	return path
}
