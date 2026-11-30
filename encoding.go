package linkedin

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// EscapeString follows DataEncoder plus AndroidUriCodec. It is not QueryEscape:
// spaces are %20, and literal Rest.li structure is assembled separately.
func EscapeString(value string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.ContainsRune("-_.!~*", rune(c)) {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}

func RestLi(value any) (string, error) { return encodeRestLi(value, 0) }
func encodeRestLi(value any, depth int) (string, error) {
	if depth > 64 {
		return "", errors.New("Rest.li variables exceed nesting limit")
	}
	switch v := value.(type) {
	case string:
		if len(v) > 4096 {
			return "", errors.New("Rest.li string exceeds limit")
		}
		if v == "" {
			return "''", nil
		}
		return EscapeString(v), nil
	case bool:
		return strconv.FormatBool(v), nil
	case int:
		return strconv.Itoa(v), nil
	case int32:
		return strconv.FormatInt(int64(v), 10), nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "", errors.New("invalid Rest.li number")
		}
		return strconv.FormatFloat(v, 'f', -1, 64), nil
	case json.Number:
		if !numberPattern.MatchString(string(v)) {
			return "", errors.New("invalid Rest.li number")
		}
		return string(v), nil
	case map[string]any:
		if len(v) > 10000 {
			return "", errors.New("Rest.li map exceeds limit")
		}
		keys := make([]string, 0, len(v))
		for k := range v {
			if !variablePattern.MatchString(k) {
				return "", errors.New("invalid Rest.li map key")
			}
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			encoded, err := encodeRestLi(v[k], depth+1)
			if err != nil {
				return "", err
			}
			parts = append(parts, k+":"+encoded)
		}
		return "(" + strings.Join(parts, ",") + ")", nil
	case nil:
		return "", errors.New("null Rest.li encoding is not specified; omit the optional variable")
	default:
		rv := reflect.ValueOf(value)
		if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
			if rv.Len() > 10000 {
				return "", errors.New("Rest.li list exceeds limit")
			}
			parts := make([]string, rv.Len())
			for i := range parts {
				item, err := encodeRestLi(rv.Index(i).Interface(), depth+1)
				if err != nil {
					return "", err
				}
				parts[i] = item
			}
			return "List(" + strings.Join(parts, ",") + ")", nil
		}
		return "", fmt.Errorf("unsupported Rest.li variable type %T", value)
	}
}

func GraphQLQuery(id, name string, variables map[string]any) (string, error) {
	encoded, err := RestLi(variables)
	if err != nil {
		return "", err
	}
	return "queryId=" + EscapeString(id) + "&queryName=" + EscapeString(name) + "&variables=" + encoded, nil
}

var identifier = regexp.MustCompile(`^[A-Za-z0-9_:(),-]{1,512}$`)
var variablePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)
var numberPattern = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)
var urnPattern = regexp.MustCompile(`^urn:li:[A-Za-z0-9_:(),-]+$`)

func segment(value string) (string, error) {
	if !identifier.MatchString(value) {
		return "", errors.New("expected an identifier, not a URL or path")
	}
	return EscapeString(value), nil
}
func validURN(value string, conversation bool) bool {
	parts := strings.SplitN(value, ":", 4)
	return len(value) <= 1024 && len(parts) == 4 && parts[2] != "" && parts[3] != "" && urnPattern.MatchString(value) && (!conversation || strings.HasPrefix(value, "urn:li:msg_conversation:"))
}
