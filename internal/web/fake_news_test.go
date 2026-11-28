package web

import "testing"

// TestContentHTMLEscapesModelOutput: the generated article is swapped in as
// HTML, so markup the model emits must arrive as text; only newlines become <br />.
func TestContentHTMLEscapesModelOutput(t *testing.T) {
	got := contentHTML("Breaking<img src=x onerror=alert(1)>\n\"quoted\" & more")
	want := "Breaking&lt;img src=x onerror=alert(1)&gt;<br />&#34;quoted&#34; &amp; more"
	if got != want {
		t.Fatalf("contentHTML =\n  %q\nwant\n  %q", got, want)
	}
}
