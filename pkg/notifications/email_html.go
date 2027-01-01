package notifications

import (
	"bytes"
	"fmt"
	"html/template"
	"mime/quotedprintable"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/tomMoulard/fail2ban/pkg/logger"
)

const dateFormat = "02 Jan 2006 15:04:05"

// The values of emailView.Pattern.
const (
	patternScan    = "scan"
	patternLogin   = "login"
	patternUnknown = "unknown"
)

// emailView is the data of the HTML templates. The templates can only use its
// fields: Yaegi does not show the methods of its types to html/template.
type emailView struct {
	// Type, IP, Message, Timestamp and Duration are the fields of Event.
	Type      string
	IP        string
	Message   string
	Timestamp time.Time
	Duration  time.Duration

	Date         string
	DurationText string
	Until        string

	HasDetails   bool
	Attempts     int
	PluginCount  int
	CountDiffers bool
	MaxRetry     int
	FindtimeText string
	First        string
	Last         string
	SpanText     string

	Websites        []websiteView
	Requests        []requestView
	OmittedRequests int
	OtherRequests   []requestView
	OmittedOthers   int

	Pattern    string
	KnownPaths int
}

type websiteView struct {
	Name  string
	Count int
}

type requestView struct {
	Date     string
	Time     string
	Website  string
	Method   string
	Endpoint string
	Status   int
}

type htmlTemplates struct {
	files    map[EventType]string
	builtin  map[EventType]string
	location *time.Location
}

func newHTMLTemplates(cfg EmailConfig) *htmlTemplates {
	h := &htmlTemplates{
		files:    make(map[EventType]string),
		builtin:  make(map[EventType]string),
		location: time.Local,
	}

	if cfg.TemplateFiles.Ban != "" {
		h.files[EventTypeBan] = cfg.TemplateFiles.Ban
	}

	if cfg.TemplateFiles.Unban != "" {
		h.files[EventTypeUnban] = cfg.TemplateFiles.Unban
	}

	if cfg.Templates.Ban == "" || cfg.TemplateFiles.Ban != "" {
		h.builtin[EventTypeBan] = DefaultHTMLBanTemplate
	}

	if cfg.Templates.Unban == "" || cfg.TemplateFiles.Unban != "" {
		h.builtin[EventTypeUnban] = DefaultHTMLUnbanTemplate
	}

	if cfg.Timezone != "" {
		location, err := time.LoadLocation(cfg.Timezone)
		if err != nil {
			logger.Error("Plugin: FailToBan: unknown email timezone, the time zone of Traefik is used",
				logger.WithErr(err.Error()))
		} else {
			h.location = location
		}
	}

	return h
}

func (h *htmlTemplates) handles(tp EventType) bool {
	_, ok := h.builtin[tp]

	return ok
}

// render renders the template file of the event. If the file is missing or
// wrong, it renders the built-in template, so that the email still goes out.
func (h *htmlTemplates) render(event Event) (string, error) {
	view := newEmailView(event, h.location)

	if path, ok := h.files[event.Type]; ok {
		body, err := renderFile(path, view)
		if err == nil {
			return body, nil
		}

		logger.Error("Plugin: FailToBan: failed to use the email template file, the built-in template is used",
			logger.WithPath(path), logger.WithErr(err.Error()))
	}

	return renderHTML(h.builtin[event.Type], view)
}

func renderFile(path string, view emailView) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read the template: %w", err)
	}

	if strings.TrimSpace(string(content)) == "" {
		return "", fmt.Errorf("the template %q is empty", path)
	}

	return renderHTML(string(content), view)
}

// renderHTML uses html/template, because the client chooses the host and the
// path of its requests: they must not add HTML to the email.
func renderHTML(content string, view emailView) (string, error) {
	tmpl, err := template.New("email").Parse(content)
	if err != nil {
		return "", fmt.Errorf("failed to parse the template: %w", err)
	}

	var buf bytes.Buffer

	err = tmpl.Execute(&buf, view)
	if err != nil {
		return "", fmt.Errorf("failed to execute the template: %w", err)
	}

	return buf.String(), nil
}

func quotedPrintable(body string) (string, error) {
	var buf bytes.Buffer

	w := quotedprintable.NewWriter(&buf)

	_, err := w.Write([]byte(body))
	if err != nil {
		return "", fmt.Errorf("failed to write quoted-printable: %w", err)
	}

	err = w.Close()
	if err != nil {
		return "", fmt.Errorf("failed to close quoted-printable: %w", err)
	}

	return buf.String(), nil
}

func newEmailView(event Event, location *time.Location) emailView {
	at := event.Timestamp.In(location)

	view := emailView{
		Type:         string(event.Type),
		IP:           event.IP,
		Message:      event.Message,
		Timestamp:    at,
		Duration:     event.Duration,
		Date:         at.Format(dateFormat),
		DurationText: durationText(event.Duration),
		Until:        at.Add(event.Duration).Format(dateFormat),
		Pattern:      patternUnknown,
	}

	d := event.Details
	if d == nil {
		return view
	}

	view.Attempts = len(d.Counted) + d.CountedOmitted
	view.HasDetails = len(d.Counted) > 0
	view.PluginCount = d.Count
	view.CountDiffers = view.HasDetails && view.Attempts != d.Count
	view.MaxRetry = d.MaxRetry
	view.FindtimeText = durationText(d.Findtime)
	view.Websites = websites(d.Counted)
	view.Requests = requestViews(d.Counted, location)
	view.OmittedRequests = d.CountedOmitted
	view.OtherRequests = requestViews(d.Others, location)
	view.OmittedOthers = d.OthersOmitted
	view.KnownPaths = countKnownPaths(d.Counted, d.Others)
	view.Pattern = findPattern(d.Counted, view.KnownPaths)

	if view.HasDetails {
		first, last := d.Counted[0].Time, d.Counted[0].Time

		for _, r := range d.Counted {
			if r.Time.Before(first) {
				first = r.Time
			}

			if r.Time.After(last) {
				last = r.Time
			}
		}

		view.First = first.In(location).Format(dateFormat)
		view.Last = last.In(location).Format(dateFormat)
		view.SpanText = durationText(last.Sub(first))
	}

	return view
}

func websites(requests []Request) []websiteView {
	var out []websiteView

	index := make(map[string]int)

	for _, r := range requests {
		i, found := index[r.Host]
		if !found {
			i = len(out)
			index[r.Host] = i

			out = append(out, websiteView{Name: r.Host})
		}

		out[i].Count++
	}

	return out
}

func requestViews(requests []Request, location *time.Location) []requestView {
	out := make([]requestView, 0, len(requests))

	for _, r := range requests {
		at := r.Time.In(location)
		out = append(out, requestView{
			Date:     at.Format(dateFormat),
			Time:     at.Format("15:04:05"),
			Website:  r.Host,
			Method:   r.Method,
			Endpoint: r.Path,
			Status:   r.Status,
		})
	}

	return out
}

// knownPaths are parts of paths that scanners ask for, and that a visitor of a
// website does not.
var knownPaths = []string{
	"/.env", "/.git", "/.svn", "/.aws", "/.ssh", "/.vite/", "/.vscode", "/.htpasswd", "/.ds_store",
	"phpinfo", "/info.php", "/composer.json", "/keycloak.json", "/swagger.json", "/wp-login.php",
	"/wp-config", "/xmlrpc.php", "/phpmyadmin", "/id_rsa", "/actuator", "/server-status",
	"/vendor/phpunit", "/cgi-bin/",
}

// knownSuffixes are the ends of backup files that a server must not share.
var knownSuffixes = []string{".bak", ".old", ".sql", ".swp", ".pem"}

func countKnownPaths(lists ...[]Request) int {
	count := 0

	for _, list := range lists {
		for _, r := range list {
			if isKnownPath(strings.ToLower(r.Path)) {
				count++
			}
		}
	}

	return count
}

func isKnownPath(path string) bool {
	for _, part := range knownPaths {
		if strings.Contains(path, part) {
			return true
		}
	}

	for _, suffix := range knownSuffixes {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}

	return false
}

// findPattern says what the requests look like. It only follows fixed rules:
// a known scanner path is a scan, and the same endpoint again and again is a
// login that fails.
func findPattern(counted []Request, known int) string {
	if known > 0 {
		return patternScan
	}

	if len(counted) < 2 {
		return patternUnknown
	}

	for _, r := range counted {
		if r.Host != counted[0].Host || r.Path != counted[0].Path {
			return patternUnknown
		}
	}

	return patternLogin
}

// durationText returns a duration in words, for example "1 hour and 30 minutes".
func durationText(d time.Duration) string {
	if d < time.Second {
		return "less than 1 second"
	}

	seconds := int64(d / time.Second)

	var parts []string

	parts = appendUnit(parts, seconds/86400, "day", "days")
	parts = appendUnit(parts, seconds%86400/3600, "hour", "hours")
	parts = appendUnit(parts, seconds%3600/60, "minute", "minutes")
	parts = appendUnit(parts, seconds%60, "second", "seconds")

	if len(parts) == 1 {
		return parts[0]
	}

	return strings.Join(parts[:len(parts)-1], ", ") + " and " + parts[len(parts)-1]
}

func appendUnit(parts []string, n int64, one, many string) []string {
	if n == 0 {
		return parts
	}

	if n == 1 {
		return append(parts, "1 "+one)
	}

	return append(parts, strconv.FormatInt(n, 10)+" "+many)
}
