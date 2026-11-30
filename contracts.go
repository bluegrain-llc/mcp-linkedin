// Package linkedin implements the extracted Android client API in JSON mode.
// See docs/api/client-api-specification.md for evidence and unsupported transports.
package linkedin

import (
	"embed"
	"encoding/json"
	"errors"
	"sort"
)

//go:embed docs/api/contracts.json docs/api/operations.json docs/api/routes.json skills
var assets embed.FS

// Contract is the independently reviewed protocol specification embedded in the binary.
type Contract struct {
	SpecVersion  string            `json:"spec_version"`
	Origins      map[string]string `json:"origins"`
	UserAgents   map[string]string `json:"user_agents"`
	Headers      map[string]any    `json:"headers"`
	Requests     map[string]any    `json:"requests"`
	Requirements map[string]string `json:"client_requirements"`
	LiveVerified bool              `json:"live_verified"`
	App          struct {
		Package       string `json:"package"`
		Version       string `json:"version"`
		VersionCode   int    `json:"version_code"`
		CronetVersion string `json:"cronet_version"`
		BaseAPKSHA256 string `json:"base_apk_sha256"`
	} `json:"app"`
	Content struct {
		Mode                string `json:"mode"`
		APIAccept           string `json:"api_accept"`
		GraphQLAccept       string `json:"graphql_accept"`
		NativeAPIAccept     string `json:"native_api_accept"`
		NativeGraphQLAccept string `json:"native_graphql_accept"`
		SymbolTableSize     int    `json:"symbol_table_size"`
	} `json:"content_negotiation"`
	Messenger map[string]struct {
		ID        string   `json:"query_id"`
		Name      string   `json:"query_name"`
		Field     string   `json:"response_field"`
		Variables []string `json:"variables"`
	} `json:"messenger"`
}

type Variable struct {
	Name    string `json:"name"`
	Binding any    `json:"binding"`
}
type Operation struct {
	QueryID         string     `json:"query_id"`
	Name            string     `json:"query_name"`
	Method          string     `json:"method"`
	TransportStatus string     `json:"transport_status"`
	VariablesScope  string     `json:"variables_scope"`
	Variables       []Variable `json:"variables"`
	ResponseFields  []string   `json:"response_fields"`
	Evidence        string     `json:"evidence"`
}
type Route struct {
	Name string `json:"name"`
	Path string `json:"relative_path"`
}

var protocol Contract
var operations []Operation
var queryIDs map[string]bool
var routes []Route

func init() {
	data, err := assets.ReadFile("docs/api/contracts.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, &protocol); err != nil {
		panic(err)
	}
	var records []struct {
		ID       string      `json:"query_id"`
		Variants []Operation `json:"variants"`
	}
	data, err = assets.ReadFile("docs/api/operations.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, &records); err != nil {
		panic(err)
	}
	queryIDs = make(map[string]bool)
	for _, record := range records {
		queryIDs[record.ID] = true
		for _, op := range record.Variants {
			op.QueryID = record.ID
			operations = append(operations, op)
		}
	}
	sort.Slice(operations, func(i, j int) bool {
		if operations[i].Name == operations[j].Name {
			return operations[i].QueryID < operations[j].QueryID
		}
		return operations[i].Name < operations[j].Name
	})
	data, err = assets.ReadFile("docs/api/routes.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(data, &routes); err != nil {
		panic(err)
	}
}

func clone[T any](value T) T {
	data, _ := json.Marshal(value)
	var result T
	_ = json.Unmarshal(data, &result)
	return result
}
func Protocol() Contract { return clone(protocol) }
func Operations() []Operation {
	return clone(operations)
}
func Routes() []Route { result := make([]Route, len(routes)); copy(result, routes); return result }

// FindOperation accepts the observed query name, or queryID#queryName when ambiguous.
func FindOperation(name string) (Operation, error) {
	var found *Operation
	for _, op := range operations {
		if op.Name != name && op.QueryID+"#"+op.Name != name {
			continue
		}
		if found != nil && (found.QueryID != op.QueryID || found.Method != op.Method) {
			return Operation{}, errors.New("operation name is ambiguous; use queryID#queryName")
		}
		if found == nil {
			copy := clone(op)
			found = &copy
		} else {
			seen := map[string]bool{}
			for _, v := range found.Variables {
				seen[v.Name] = true
			}
			for _, v := range op.Variables {
				if !seen[v.Name] {
					found.Variables = append(found.Variables, clone(v))
					seen[v.Name] = true
				}
			}
		}
	}
	if found == nil {
		return Operation{}, errors.New("no resolved operation contract; inspect the API catalog")
	}
	return *found, nil
}
