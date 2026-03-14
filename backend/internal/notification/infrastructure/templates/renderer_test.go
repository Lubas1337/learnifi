package templates

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"lubax.net/internal/domain/entities"
)

func newRenderer(t *testing.T) *HTMLRenderer {
	t.Helper()

	r, err := NewHTMLRenderer("TestApp")
	if err != nil {
		t.Fatalf("NewHTMLRenderer: %v", err)
	}

	return r
}

func TestHTMLRenderer_Render(t *testing.T) {
	tests := []struct {
		name         string
		template     entities.NotificationTemplate
		wantInHTML   []string
		wantInText   []string
		wantSubject  string
		wantNoStyle  bool
	}{
		{
			name: "welcome template with vars",
			template: entities.NotificationTemplate{
				Name:    "welcome",
				Channel: entities.ChannelEmail,
				Subject: "Welcome to TestApp",
				Body:    "",
				Vars: map[string]string{
					"UserName":  "Alice",
					"ActionURL": "https://example.com/start",
				},
			},
			wantInHTML:  []string{"Alice", "https://example.com/start", "Get Started", "TestApp"},
			wantInText:  []string{"Alice", "Get Started"},
			wantSubject: "Welcome to TestApp",
			wantNoStyle: true,
		},
		{
			name: "verification template",
			template: entities.NotificationTemplate{
				Name:    "verification",
				Channel: entities.ChannelEmail,
				Subject: "Verify Your Email",
				Body:    "",
				Vars: map[string]string{
					"VerificationURL": "https://example.com/verify?token=abc",
					"ExpiresIn":       "24 hours",
				},
			},
			wantInHTML:  []string{"Verify Email", "https://example.com/verify?token=abc", "24 hours", "TestApp"},
			wantInText:  []string{"Verify Email", "24 hours"},
			wantSubject: "Verify Your Email",
			wantNoStyle: true,
		},
		{
			name: "password_reset template",
			template: entities.NotificationTemplate{
				Name:    "password_reset",
				Channel: entities.ChannelEmail,
				Subject: "Reset Your Password",
				Body:    "",
				Vars: map[string]string{
					"ResetURL":  "https://example.com/reset?token=xyz",
					"ExpiresIn": "1 hour",
				},
			},
			wantInHTML:  []string{"Reset Password", "https://example.com/reset?token=xyz", "1 hour", "did not request"},
			wantInText:  []string{"Reset Password", "did not request"},
			wantSubject: "Reset Your Password",
			wantNoStyle: true,
		},
		{
			name: "notification template with action URL",
			template: entities.NotificationTemplate{
				Name:    "notification",
				Channel: entities.ChannelEmail,
				Subject: "New Update Available",
				Body:    "A new version has been released with important improvements.",
				Vars: map[string]string{
					"Body":      "A new version has been released with important improvements.",
					"ActionURL": "https://example.com/update",
				},
			},
			wantInHTML:  []string{"New Update Available", "new version", "https://example.com/update", "TestApp"},
			wantInText:  []string{"New Update Available", "new version"},
			wantSubject: "New Update Available",
			wantNoStyle: true,
		},
		{
			name: "notification template without action URL",
			template: entities.NotificationTemplate{
				Name:    "notification",
				Channel: entities.ChannelEmail,
				Subject: "Info Notice",
				Body:    "Just a heads up about scheduled maintenance.",
				Vars: map[string]string{
					"Body": "Just a heads up about scheduled maintenance.",
				},
			},
			wantInHTML:  []string{"Info Notice", "scheduled maintenance"},
			wantInText:  []string{"Info Notice", "scheduled maintenance"},
			wantSubject: "Info Notice",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRenderer(t)

			result, err := r.Render(tt.template)
			if err != nil {
				t.Fatalf("Render: %v", err)
			}

			if result.Subject != tt.wantSubject {
				t.Errorf("Subject = %q, want %q", result.Subject, tt.wantSubject)
			}

			for _, want := range tt.wantInHTML {
				if !strings.Contains(result.HTML, want) {
					t.Errorf("HTML does not contain %q", want)
				}
			}

			for _, want := range tt.wantInText {
				if !strings.Contains(result.Text, want) {
					t.Errorf("Text does not contain %q", want)
				}
			}

			if tt.wantNoStyle && strings.Contains(result.HTML, "<style>") {
				t.Error("HTML still contains <style> block after CSS inlining")
			}
		})
	}
}

func TestHTMLRenderer_Render_FallbackTemplate(t *testing.T) {
	r := newRenderer(t)

	tmpl := entities.NotificationTemplate{
		Name:    "nonexistent_template",
		Channel: entities.ChannelEmail,
		Subject: "Fallback Test",
		Body:    "This should use the notification template.",
		Vars:    map[string]string{},
	}

	result, err := r.Render(tmpl)
	if err != nil {
		t.Fatalf("Render with fallback: %v", err)
	}

	if !strings.Contains(result.HTML, "Fallback Test") {
		t.Error("Fallback HTML does not contain subject")
	}

	if !strings.Contains(result.HTML, "This should use the notification template.") {
		t.Error("Fallback HTML does not contain body")
	}

	if result.Subject != "Fallback Test" {
		t.Errorf("Subject = %q, want %q", result.Subject, "Fallback Test")
	}
}

func TestHTMLRenderer_Render_ContainsYear(t *testing.T) {
	r := newRenderer(t)

	tmpl := entities.NotificationTemplate{
		Name:    "welcome",
		Channel: entities.ChannelEmail,
		Subject: "Test",
		Body:    "",
		Vars: map[string]string{
			"UserName":  "Bob",
			"ActionURL": "https://example.com",
		},
	}

	result, err := r.Render(tmpl)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}

	year := fmt.Sprintf("%d", time.Now().Year())
	if !strings.Contains(result.HTML, year) {
		t.Errorf("HTML does not contain current year %s", year)
	}
}

func TestStripHTML(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "simple tags",
			input: "<p>Hello <b>World</b></p>",
			want:  "Hello World",
		},
		{
			name:  "nested tags with whitespace",
			input: "<div>  <p>  Hello  </p>  <p>  World  </p>  </div>",
			want:  "Hello World",
		},
		{
			name:  "empty string",
			input: "",
			want:  "",
		},
		{
			name:  "no tags",
			input: "plain text content",
			want:  "plain text content",
		},
		{
			name:  "self-closing tags",
			input: "line1<br/>line2<hr/>line3",
			want:  "line1 line2 line3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stripHTML(tt.input)
			if got != tt.want {
				t.Errorf("stripHTML(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestRenderSubject(t *testing.T) {
	tests := []struct {
		name    string
		subject string
		vars    map[string]string
		want    string
	}{
		{
			name:    "no variables",
			subject: "Simple Subject",
			vars:    nil,
			want:    "Simple Subject",
		},
		{
			name:    "single variable",
			subject: "Hello {{.UserName}}",
			vars:    map[string]string{"UserName": "Alice"},
			want:    "Hello Alice",
		},
		{
			name:    "multiple variables",
			subject: "{{.AppName}}: {{.Action}} for {{.UserName}}",
			vars: map[string]string{
				"AppName":  "MyApp",
				"Action":   "Notification",
				"UserName": "Bob",
			},
			want: "MyApp: Notification for Bob",
		},
		{
			name:    "variable not in vars",
			subject: "Hello {{.Missing}}",
			vars:    map[string]string{"Other": "value"},
			want:    "Hello {{.Missing}}",
		},
		{
			name:    "empty vars map",
			subject: "Hello {{.UserName}}",
			vars:    map[string]string{},
			want:    "Hello {{.UserName}}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderSubject(tt.subject, tt.vars)
			if got != tt.want {
				t.Errorf("renderSubject(%q, %v) = %q, want %q", tt.subject, tt.vars, got, tt.want)
			}
		})
	}
}

func TestNewHTMLRenderer(t *testing.T) {
	r, err := NewHTMLRenderer("MyApp")
	if err != nil {
		t.Fatalf("NewHTMLRenderer: %v", err)
	}

	if r == nil {
		t.Fatal("NewHTMLRenderer returned nil")
	}

	if r.appName != "MyApp" {
		t.Errorf("appName = %q, want %q", r.appName, "MyApp")
	}

	if r.templates == nil {
		t.Fatal("templates is nil")
	}
}
