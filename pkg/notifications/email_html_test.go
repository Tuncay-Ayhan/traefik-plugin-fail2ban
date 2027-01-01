package notifications

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func htmlEvent() Event {
	at := time.Date(2027, 1, 1, 14, 42, 3, 0, time.UTC)

	return Event{
		Type: EventTypeBan, IP: "192.0.2.10", Message: "5 requests", Timestamp: at, Duration: time.Hour,
		Details: &BanDetails{
			Count: 3, MaxRetry: 3, Findtime: 10 * time.Minute,
			Counted: []Request{
				{Time: at.Add(-5 * time.Second), Host: "mail.example.com", Method: "GET", Path: "/.env", Status: 403},
				{Time: at, Host: "example.com", Method: "GET", Path: "/<img src=x onerror=alert(1)>", Status: 401},
			},
			Others: []Request{{Time: at, Host: "example.com", Method: "GET", Path: "/phpinfo.php", Status: 404}},
		},
	}
}

func TestBuiltinTemplatesMatchFiles(t *testing.T) {
	t.Parallel()

	for name, builtin := range map[string]string{"ban.html": DefaultHTMLBanTemplate, "unban.html": DefaultHTMLUnbanTemplate} {
		content, err := os.ReadFile(filepath.Join("..", "..", "templates", name))
		require.NoError(t, err)
		assert.Equal(t, string(content), builtin)
	}
}

func TestHTML_ban(t *testing.T) {
	t.Parallel()

	n := NewEmailNotifier(EmailConfig{Timezone: "Europe/Amsterdam"}, NewTemplateHandler(TemplateConfig{}))
	body, err := n.render(htmlEvent())
	require.NoError(t, err)

	for _, want := range []string{
		"01 Jan 2027 15:42:03", "01 Jan 2027 16:42:03", "1 hour", "10 minutes", "5 seconds",
		"mail.example.com (1x)", "/.env", "/phpinfo.php", "404", "2 recorded", "was at 3",
		"automated scan", "2 requests were", "&lt;img src=x",
	} {
		assert.Contains(t, body, want)
	}

	assert.NotContains(t, body, "<img")
	assert.NotContains(t, body, "{{")
	assert.NotContains(t, body, "ZgotmplZ")
}

func TestHTML_templateFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "ban.html")
	n := NewEmailNotifier(EmailConfig{TemplateFiles: TemplateFilesConfig{Ban: path}}, NewTemplateHandler(TemplateConfig{}))

	render := func() string {
		body, err := n.render(htmlEvent())
		require.NoError(t, err)

		return body
	}

	assert.Contains(t, render(), "Cause of the ban", "missing file")

	for content, want := range map[string]string{
		"ONE {{.IP}}":  "ONE 192.0.2.10",
		"TWO {{.IP}}":  "TWO 192.0.2.10",
		"{{.IP":        "Cause of the ban",
		"{{.Missing}}": "Cause of the ban",
		"":             "Cause of the ban",
	} {
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		assert.Contains(t, render(), want)
	}
}

func TestHTML_inlineTemplateStillWorks(t *testing.T) {
	t.Parallel()

	cfg := EmailConfig{Templates: TemplateConfig{Ban: "old {{.IP}} {{.Duration}}"}}
	n := NewEmailNotifier(cfg, NewTemplateHandler(cfg.Templates))

	body, err := n.render(htmlEvent())
	require.NoError(t, err)
	assert.Equal(t, "old 192.0.2.10 1h0m0s", body)
}

func TestHTML_noDetailsAndUnban(t *testing.T) {
	t.Parallel()

	n := NewEmailNotifier(EmailConfig{}, NewTemplateHandler(TemplateConfig{}))

	body, err := n.render(BanEvent("192.0.2.10", "5 requests", time.Hour))
	require.NoError(t, err)
	assert.Contains(t, body, "No separate requests were recorded")

	body, err = n.render(UnbanEvent("192.0.2.10", "bantime ended"))
	require.NoError(t, err)
	assert.Contains(t, body, "no longer banned")
}

func TestFindPattern(t *testing.T) {
	t.Parallel()

	login := Request{Host: "a", Path: "/login", Status: 401}
	assert.Equal(t, patternLogin, findPattern([]Request{login, login}, 0))
	assert.Equal(t, patternUnknown, findPattern([]Request{login}, 0))
	assert.Equal(t, patternUnknown, findPattern([]Request{login, {Host: "b", Path: "/login"}}, 0))
	assert.Equal(t, patternScan, findPattern([]Request{login, login}, 1))
}

func TestDurationText(t *testing.T) {
	t.Parallel()

	for d, want := range map[time.Duration]string{
		0:                                        "less than 1 second",
		time.Minute:                              "1 minute",
		90 * time.Minute:                         "1 hour and 30 minutes",
		49*time.Hour + time.Minute + time.Second: "2 days, 1 hour, 1 minute and 1 second",
	} {
		assert.Equal(t, want, durationText(d))
	}
}
