package fail2ban

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tomMoulard/fail2ban/pkg/ipchecking"
	"github.com/tomMoulard/fail2ban/pkg/rules"
	utime "github.com/tomMoulard/fail2ban/pkg/utils/time"
)

const testIP = "192.0.2.10"

func testRules() rules.RulesTransformed {
	return rules.RulesTransformed{Bantime: time.Hour, Findtime: 10 * time.Minute, MaxRetry: 5}
}

func testRequest(path string, status int) Request {
	return NewRequest(utime.Now(), "Mail.Example.com", "GET", path, status)
}

func TestReport_sharedJail(t *testing.T) {
	t.Parallel()

	jail := NewJail()
	a := NewWithJail(testRules(), nil, jail)
	b := NewWithJail(testRules(), nil, jail)

	var bans []Ban

	a.SetBanReporter(func(ban Ban) { bans = append(bans, ban) })
	b.SetBanReporter(func(ban Ban) { bans = append(bans, ban) })

	a.NoteUncounted(testIP, testRequest("/404", 404))

	for i := range 4 {
		f := a
		if i%2 == 1 {
			f = b
		}

		require.True(t, f.ShouldAllowRequest(testIP, testRequest(fmt.Sprintf("/%d", i), 403)))
	}

	require.False(t, b.ShouldAllowRequest(testIP, testRequest("/4", 401)))

	// The requests of an IP in jail do not reach the report.
	require.False(t, a.ShouldAllowRequest(testIP, testRequest("/late", 403)))
	a.NoteUncounted(testIP, testRequest("/late", 404))

	require.Len(t, bans, 1)
	assert.Equal(t, 5, bans[0].Count)
	require.Len(t, bans[0].Counted, 5)

	for i, r := range bans[0].Counted {
		assert.Equal(t, fmt.Sprintf("/%d", i), r.Path)
		assert.Equal(t, "mail.example.com", r.Host)
	}

	require.Len(t, bans[0].Others, 1)
	assert.Equal(t, "/404", bans[0].Others[0].Path)
	assert.Empty(t, jail.histories)
}

func TestReport_afterFindtime(t *testing.T) {
	t.Parallel()

	f := New(testRules(), nil)

	var got Ban

	f.SetBanReporter(func(ban Ban) { got = ban })
	f.ShouldAllowRequest(testIP, testRequest("/old", 403))

	old := testRequest("/old404", 404)
	old.Time = old.Time.Add(-11 * time.Minute)
	f.NoteUncounted(testIP, old)

	ip := f.IPs[testIP]
	ip.Viewed = ip.Viewed.Add(-11 * time.Minute)
	f.IPs[testIP] = ip

	for range 5 {
		f.ShouldAllowRequest(testIP, testRequest("/new", 403))
	}

	require.Len(t, got.Counted, 5)
	assert.Equal(t, "/new", got.Counted[0].Path)
	assert.Empty(t, got.Others)
}

func TestReport_afterExpiredBan(t *testing.T) {
	t.Parallel()

	f := New(testRules(), nil)

	var got Ban

	f.SetBanReporter(func(ban Ban) { got = ban })
	f.ShouldAllowRequest(testIP, testRequest("/before", 403))

	// Another tool put the IP in jail, and that ban is over.
	f.Apply(testIP, utime.Now().Add(-2*time.Hour))
	require.True(t, f.IsNotBanned(testIP))

	for range 4 {
		f.ShouldAllowRequest(testIP, testRequest("/after", 403))
	}

	assert.Equal(t, 5, got.Count)
	require.Len(t, got.Counted, 4)
	assert.Equal(t, "/after", got.Counted[0].Path)
}

func TestHistory_allowList(t *testing.T) {
	t.Parallel()

	allow, err := ipchecking.ParseNetIPs([]string{testIP})
	require.NoError(t, err)

	f := New(testRules(), allow)
	f.SetBanReporter(func(Ban) { t.Error("an allowed IP must not be banned") })

	for range 100 {
		require.True(t, f.ShouldAllowRequest(testIP, testRequest("/", 403)))
		f.NoteUncounted(testIP, testRequest("/", 404))
	}

	assert.Empty(t, f.histories)
	assert.Empty(t, f.IPs)
}

func TestHistory_limits(t *testing.T) {
	t.Parallel()

	r := testRules()
	r.MaxRetry = 60
	f := New(r, nil)

	var got Ban

	f.SetBanReporter(func(ban Ban) { got = ban })

	for range 30 {
		f.NoteUncounted(testIP, testRequest("/", 404))
	}

	for range 60 {
		f.ShouldAllowRequest(testIP, testRequest("/", 403))
	}

	assert.Len(t, got.Counted, maxCounted)
	assert.Equal(t, 10, got.CountedOmitted)
	assert.Len(t, got.Others, maxOthers)
	assert.Equal(t, 10, got.OthersOmitted)

	for i := range maxHistories + 50 {
		f.NoteUncounted(fmt.Sprintf("2001:db8::%x", i), testRequest("/", 404))
	}

	assert.Equal(t, maxHistories, len(f.histories))

	for _, h := range f.histories {
		h.expires = utime.Now().Add(-time.Second)
	}

	f.sweptAt = time.Time{}
	f.NoteUncounted("192.0.2.99", testRequest("/", 404))
	assert.Equal(t, 1, len(f.histories))
}

func TestNewRequest_cleans(t *testing.T) {
	t.Parallel()

	r := NewRequest(utime.Now(), "A.nl", "GET", "/a\r\nBcc: x\u202e"+strings.Repeat("b", 500), 403)
	assert.Equal(t, "a.nl", r.Host)
	assert.True(t, strings.HasPrefix(r.Path, "/a??Bcc: x?b"))
	assert.Len(t, r.Path, maxPathLength+3)
}
