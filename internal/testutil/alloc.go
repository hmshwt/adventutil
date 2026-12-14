package testutil

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// AllocCase is one pinned zero-allocation scenario. Scenario documents the
// exact measured shape: zero allocations depend on escape analysis and on how
// the result is used, not on the method alone, so a case without a scenario
// would overclaim.
type AllocCase struct {
	Name     string
	Scenario string
	Fn       func()
}

// RunAllocCases asserts that every case allocates nothing.
func RunAllocCases(t *testing.T, cases []AllocCase) {
	t.Helper()
	for _, c := range cases {
		AssertZeroAllocs(t, c.Name, c.Fn)
	}
}

// updateEnv makes CheckAllocDocs rewrite the golden file instead of comparing.
// It is an environment variable rather than a flag so that every test binary
// does not have to register the same flag.
const updateEnv = "AUTIL_UPDATE_DOCS"

// CheckAllocDocs renders the markdown section for cases and compares it with
// the golden file at path (relative to the test's working directory). When
// AUTIL_UPDATE_DOCS is set it rewrites the golden file instead, so published
// allocation claims are always generated from the same registry the tests run.
func CheckAllocDocs(t *testing.T, pkg string, cases []AllocCase, path string) {
	t.Helper()
	want := RenderAllocDocs(pkg, cases)
	if os.Getenv(updateEnv) != "" {
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			t.Fatalf("update %s: %v", path, err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v (run `just docs`)", path, err)
	}
	if string(got) != want {
		t.Fatalf("%s is stale: run `just docs`\n--- file ---\n%s\n--- registry ---\n%s", path, got, want)
	}
}

// RenderAllocDocs renders one markdown section for pkg; an empty case list
// renders nothing, so packages that pin no allocations produce no docs.
func RenderAllocDocs(pkg string, cases []AllocCase) string {
	if len(cases) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "## %s\n\n", pkg)
	b.WriteString("| Method | Pinned scenario |\n| --- | --- |\n")
	for _, c := range cases {
		fmt.Fprintf(&b, "| `%s` | %s |\n", c.Name, c.Scenario)
	}
	b.WriteString("\n")
	return b.String()
}
