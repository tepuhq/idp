package site

import (
	"strings"
	"testing"
)

func TestRenderPage_EscapesTitle(t *testing.T) {
	page, err := RenderPage("<script>alert(1)</script>")
	if err != nil {
		t.Fatal(err)
	}

	want := "<h1>&lt;script&gt;alert(1)&lt;/script&gt;</h1>"
	if !strings.Contains(string(page), want) {
		t.Errorf("page does not contain %q:\n%s", want, page)
	}
}
