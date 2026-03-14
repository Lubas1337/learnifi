package templates

import (
	"bytes"
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"time"

	"github.com/vanng822/go-premailer/premailer"

	"lubax.net/internal/application/ports"
	"lubax.net/internal/domain/entities"
)

// HTMLRenderer рендерит шаблоны нотификаций в HTML с CSS inlining.
type HTMLRenderer struct {
	templates *template.Template
	appName   string
}

// NewHTMLRenderer создаёт HTMLRenderer, парся embedded шаблоны.
func NewHTMLRenderer(appName string) (*HTMLRenderer, error) {
	tmpl, err := template.ParseFS(embeddedFS, "embedded/*.html")
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	return &HTMLRenderer{
		templates: tmpl,
		appName:   appName,
	}, nil
}

// Render рендерит шаблон нотификации в HTML с CSS inlining и генерирует plain text fallback.
func (r *HTMLRenderer) Render(t entities.NotificationTemplate) (ports.RenderedContent, error) {
	templateName := t.Name + ".html"

	data := make(map[string]interface{})
	for k, v := range t.Vars {
		data[k] = v
	}
	data["Subject"] = t.Subject
	data["AppName"] = r.appName
	data["Year"] = fmt.Sprintf("%d", time.Now().Year())

	var buf bytes.Buffer

	err := r.templates.ExecuteTemplate(&buf, templateName, data)
	if err != nil {
		data["Body"] = t.Body
		buf.Reset()

		if fallbackErr := r.templates.ExecuteTemplate(&buf, "notification.html", data); fallbackErr != nil {
			return ports.RenderedContent{}, fmt.Errorf("render template %s: %w", t.Name, err)
		}
	}

	htmlContent := buf.String()

	inlined, err := inlineCSS(htmlContent)
	if err != nil {
		inlined = htmlContent
	}

	textContent := stripHTML(inlined)
	subject := renderSubject(t.Subject, t.Vars)

	return ports.RenderedContent{
		Subject: subject,
		HTML:    inlined,
		Text:    textContent,
	}, nil
}

func inlineCSS(html string) (string, error) {
	prem, err := premailer.NewPremailerFromString(html, premailer.NewOptions())
	if err != nil {
		return "", fmt.Errorf("create premailer: %w", err)
	}

	return prem.Transform()
}

var (
	htmlTagRe    = regexp.MustCompile(`<[^>]*>`)
	whitespaceRe = regexp.MustCompile(`\s+`)
)

func stripHTML(html string) string {
	text := htmlTagRe.ReplaceAllString(html, " ")
	text = whitespaceRe.ReplaceAllString(text, " ")

	return strings.TrimSpace(text)
}

func renderSubject(subject string, vars map[string]string) string {
	result := subject
	for k, v := range vars {
		result = strings.ReplaceAll(result, "{{."+k+"}}", v)
	}

	return result
}
