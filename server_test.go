package linkedin

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func assertMCPContract(t *testing.T, ctx context.Context, session *mcp.ClientSession) {
	t.Helper()
	tools, e := session.ListTools(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	got := []string{}
	for _, tool := range tools.Tools {
		got = append(got, tool.Name)
		encoded, _ := json.Marshal(tool.InputSchema)
		if strings.Contains(string(encoded), "password") || strings.Contains(string(encoded), "session_key") {
			t.Fatal("MCP schema accepts credentials")
		}
		if tool.Name == "execute_action" && !tool.Annotations.IdempotentHint {
			t.Fatal("missing replay annotation")
		}
	}
	want := []string{}
	for _, name := range golden(t)["mcp_tools"].([]any) {
		want = append(want, name.(string))
	}
	sort.Strings(want)
	sort.Strings(got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MCP tool contract differs: %v", got)
	}
	status, e := session.CallTool(ctx, &mcp.CallToolParams{Name: "connection_status", Arguments: Object{}})
	if e != nil || status.IsError {
		t.Fatalf("connection status failed: %v, %v", status, e)
	}
	data, _ := json.Marshal(status.StructuredContent)
	var result Object
	if e = json.Unmarshal(data, &result); e != nil {
		t.Fatal(e)
	}
	if result["writes_enabled"] != false {
		t.Fatal("writes not disabled by default")
	}
	for _, tc := range []struct {
		name     string
		args     Object
		expected string
	}{
		{"get_me", Object{"account": "unconfigured"}, "not connected"},
		{"connect_account", Object{"account": "unconfigured"}, "no native login staged"},
		{"execute_action", Object{"account": "unconfigured", "action_id": "00000000-0000-4000-8000-000000000002"}, "writes are disabled"},
	} {
		response, e := session.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
		if e != nil {
			t.Fatal(e)
		}
		encoded, _ := json.Marshal(response)
		if !response.IsError || !strings.Contains(string(encoded), tc.expected) {
			t.Fatalf("%s did not return expected safe setup error: %s", tc.name, encoded)
		}
	}
}
func TestMCP01ToolsAndDefaultWritePolicy(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	server := NewServer(testStore(t), false)
	ss, e := server.Connect(ctx, serverTransport, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "contract-tests", Version: "1"}, nil)
	session, e := client.Connect(ctx, clientTransport, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer session.Close()
	assertMCPContract(t, ctx, session)
}
func TestMCP01CompiledCLIOverStdio(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "mcp-linkedin")
	build := exec.Command("go", "build", "-o", binary, "./cmd/mcp-linkedin")
	if output, e := build.CombinedOutput(); e != nil {
		t.Fatalf("build: %s: %v", output, e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, binary, "--config-dir", filepath.Join(t.TempDir(), "config"), "serve")
	var stderr bytes.Buffer
	command.Stderr = &stderr
	client := mcp.NewClient(&mcp.Implementation{Name: "stdio-contract-tests", Version: "1"}, nil)
	session, e := client.Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
	if e != nil {
		t.Fatalf("MCP initialize failed: %v; stderr: %s", e, stderr.String())
	}
	assertMCPContract(t, ctx, session)
	if e = session.Close(); e != nil {
		t.Fatal(e)
	}
	login := exec.CommandContext(ctx, binary, "--config-dir", filepath.Join(t.TempDir(), "config"), "auth", "login", "--account", "test")
	output, e := login.CombinedOutput()
	if e == nil || !strings.Contains(string(output), "local interactive terminal") {
		t.Fatalf("noninteractive credential input not rejected: %s", output)
	}
}
func TestSkillInstallerIncludesAssetsAndPreservesUserChanges(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "skills")
	installed, e := InstallSkills(dir)
	if e != nil || len(installed) != 2 {
		t.Fatal("skill installation failed", e)
	}
	if _, e = InstallSkills(dir); e != nil {
		t.Fatal("identical skills cannot be installed again", e)
	}
	path := filepath.Join(dir, "linkedin-connect", "SKILL.md")
	if e = os.WriteFile(path, []byte("local edits"), 0644); e != nil {
		t.Fatal(e)
	}
	_, e = InstallSkills(dir)
	requireError(t, e)
	data, _ := os.ReadFile(path)
	if string(data) != "local edits" {
		t.Fatal("local skill edits overwritten")
	}
	os.Remove(path)
	os.Symlink(filepath.Join(t.TempDir(), "target"), path)
	_, e = InstallSkills(dir)
	requireError(t, e)
}
