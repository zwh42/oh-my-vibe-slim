package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDiffSummary(t *testing.T) {
	sample := `diff --git a/app.py b/app.py
index 111..222 100644
--- a/app.py
+++ b/app.py
@@ -4,3 +4,3 @@ def filter_items(items, query):
     if not query:
-        return []
+        return list(items)
     return items
diff --git a/old.txt b/old.txt
deleted file mode 100644
--- a/old.txt
+++ /dev/null
@@ -1 +0,0 @@
-gone
`
	var out bytes.Buffer
	if err := diffSummary(strings.NewReader(sample), &out, 32000); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"Files changed: 2 (+1 -2)", "app.py (+1 -1)", "old.txt (+0 -1)", "+        return list(items)", "-gone"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "if not query:") {
		t.Errorf("unchanged context lines should be omitted:\n%s", got)
	}
	// Truncates cleanly when exceeding limit and returns nonzero error.
	var short bytes.Buffer
	if err := diffSummary(strings.NewReader(sample), &short, 40); err == nil || len(short.Bytes()) > 40 {
		t.Fatalf("expected truncation at 40 bytes, got len=%d err=%v", len(short.Bytes()), err)
	}
	for _, bad := range []string{"", "   \n", "not a diff at all\n", string([]byte{0xff, 0xfe})} {
		if err := diffSummary(strings.NewReader(bad), &bytes.Buffer{}, 1024); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}
