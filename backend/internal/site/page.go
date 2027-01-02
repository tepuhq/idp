package site

import (
	"bytes"
	"fmt"
	"html/template"
)

var pageTemplate = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>{{.}}</title>
</head>
<body>
<h1>{{.}}</h1>
</body>
</html>
`))

func RenderPage(title string) ([]byte, error) {
	var buf bytes.Buffer
	if err := pageTemplate.Execute(&buf, title); err != nil {
		return nil, fmt.Errorf("render page: %w", err)
	}
	return buf.Bytes(), nil
}
