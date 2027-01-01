package notifications

// The built-in HTML templates are copies of the files in the templates folder.
// Yaegi has no go:embed. TestBuiltinTemplatesMatchFiles checks the copies.

// DefaultHTMLBanTemplate is the HTML email of a ban.
const DefaultHTMLBanTemplate = `{{- /*
  EMAIL FOR A BAN

  You can edit this file freely. The next email uses the new version at once,
  Traefik does not need a restart. If the file has an error, the plugin uses a
  built-in version and writes the error to the Traefik log.

  Everything between double braces is filled in. Available fields:

  .IP               the banned IP address
  .Date             time of the ban
  .DurationText     duration of the ban, for example "1 hour"
  .Until            time when the ban ends
  .Message          original message of the plugin
  .HasDetails       true if requests were recorded
  .Attempts         number of recorded requests that counted
  .PluginCount      counter of the plugin
  .CountDiffers     true if those two differ
  .MaxRetry         configured maximum
  .FindtimeText     configured time window, for example "10 minutes"
  .First .Last      time of the first and the last attempt
  .SpanText         time between those two
  .Websites         list with .Name and .Count for each website
  .Requests         requests that counted
  .OtherRequests    failed requests that did not count
                    both lists: .Date .Time .Website .Method .Endpoint .Status
  .OmittedRequests  number of older requests that are not in .Requests
  .OmittedOthers    number of older requests that are not in .OtherRequests
  .Pattern          "scan", "login" or "unknown"
  .KnownPaths       number of requests for known scanner targets
*/ -}}
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>IP address banned</title>
<style>
/* On a phone, the endpoint goes below the website. */
@media (max-width: 520px) {
  .box { padding-left: 16px !important; padding-right: 16px !important; }
  .label { width: 90px !important; }
  .website { display: block !important; border-bottom: 0 !important; padding-bottom: 0 !important; }
  .endpoint { display: block !important; padding-top: 2px !important; }
}
</style>
</head>
<body style="margin:0;padding:0;background-color:#eef1f5;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background-color:#eef1f5;">
<tr>
<td align="center" style="padding:24px 8px;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:680px;background-color:#ffffff;border:1px solid #d8dee6;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:1.5;color:#1f2933;">

<!-- Header -->
<tr>
<td class="box" style="padding:24px;background-color:#a61b1b;color:#ffffff;">
<div style="font-size:14px;">Traefik Fail2Ban</div>
<div style="font-size:24px;font-weight:bold;line-height:1.3;">{{.IP}} is banned</div>
<div style="font-size:14px;">{{.Date}}, for {{.DurationText}}</div>
</td>
</tr>

<!-- Summary -->
<tr>
<td class="box" style="padding:24px 24px 8px 24px;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="font-size:14px;">
<tr>
<td class="label" width="150" valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Ban ends</td>
<td valign="top" style="padding:6px 0;font-weight:bold;">{{.Until}}</td>
</tr>
{{- if .HasDetails}}
<tr>
<td valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Reason</td>
<td valign="top" style="padding:6px 0;">The limit of {{.MaxRetry}} refused requests in {{.FindtimeText}} was reached.</td>
</tr>
<tr>
<td valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Attempts</td>
<td valign="top" style="padding:6px 0;">{{.Attempts}}
{{- if .CountDiffers}} recorded. The counter of the plugin was at {{.PluginCount}}, because the first visit after an earlier ban also counts.{{end}}</td>
</tr>
<tr>
<td valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Period</td>
<td valign="top" style="padding:6px 0;">{{.First}} to {{.Last}} ({{.SpanText}})</td>
</tr>
<tr>
<td valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Websites</td>
<td valign="top" style="padding:6px 0;">
{{- range .Websites}}
<div style="word-break:break-all;">{{.Name}} ({{.Count}}x)</div>
{{- end}}
</td>
</tr>
{{- else}}
<tr>
<td valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Reason</td>
<td valign="top" style="padding:6px 0;">{{.Message}}</td>
</tr>
<tr>
<td valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Requests</td>
<td valign="top" style="padding:6px 0;">No separate requests were recorded for this ban.</td>
</tr>
{{- end}}
</table>
</td>
</tr>

{{- if .HasDetails}}

<!-- Requests that counted -->
<tr>
<td class="box" style="padding:16px 24px 8px 24px;">
<div style="font-size:17px;font-weight:bold;">Cause of the ban</div>
<div style="color:#52606d;padding-bottom:8px;">These requests counted.{{if .OmittedRequests}} {{.OmittedRequests}} older ones are not in this list.{{end}}</div>
<table width="100%" cellpadding="0" cellspacing="0" style="border-collapse:collapse;font-size:13px;">
<tr style="background-color:#eef1f5;">
<th align="left" style="padding:8px;">Time</th>
<th class="website" align="left" style="padding:8px;">Website</th>
<th class="endpoint" align="left" style="padding:8px;">Endpoint</th>
<th align="right" style="padding:8px;">HTTP</th>
</tr>
{{- range .Requests}}
<tr>
<td valign="top" style="padding:8px;border-bottom:1px solid #d8dee6;white-space:nowrap;">{{.Time}}</td>
<td class="website" valign="top" style="padding:8px;border-bottom:1px solid #d8dee6;word-break:break-word;">{{.Website}}</td>
<td class="endpoint" valign="top" style="padding:8px;border-bottom:1px solid #d8dee6;word-break:break-all;font-family:Consolas,Menlo,monospace;">{{.Method}} {{.Endpoint}}</td>
<td valign="top" align="right" style="padding:8px;border-bottom:1px solid #d8dee6;font-weight:bold;color:#a61b1b;">{{.Status}}</td>
</tr>
{{- end}}
</table>
</td>
</tr>
{{- end}}

{{- if .OtherRequests}}

<!-- Requests that did not count -->
<tr>
<td class="box" style="padding:16px 24px 8px 24px;">
<div style="font-size:17px;font-weight:bold;">Also requested</div>
<div style="color:#52606d;padding-bottom:8px;">These requests also failed, but did not count toward the ban.{{if .OmittedOthers}} {{.OmittedOthers}} older ones are not in this list.{{end}}</div>
<table width="100%" cellpadding="0" cellspacing="0" style="border-collapse:collapse;font-size:13px;">
<tr style="background-color:#eef1f5;">
<th align="left" style="padding:8px;">Time</th>
<th class="website" align="left" style="padding:8px;">Website</th>
<th class="endpoint" align="left" style="padding:8px;">Endpoint</th>
<th align="right" style="padding:8px;">HTTP</th>
</tr>
{{- range .OtherRequests}}
<tr>
<td valign="top" style="padding:8px;border-bottom:1px solid #d8dee6;white-space:nowrap;">{{.Time}}</td>
<td class="website" valign="top" style="padding:8px;border-bottom:1px solid #d8dee6;word-break:break-word;">{{.Website}}</td>
<td class="endpoint" valign="top" style="padding:8px;border-bottom:1px solid #d8dee6;word-break:break-all;font-family:Consolas,Menlo,monospace;">{{.Method}} {{.Endpoint}}</td>
<td valign="top" align="right" style="padding:8px;border-bottom:1px solid #d8dee6;">{{.Status}}</td>
</tr>
{{- end}}
</table>
</td>
</tr>
{{- end}}

{{- if .HasDetails}}

<!-- Conclusion -->
<tr>
<td class="box" style="padding:16px 24px 24px 24px;">
<div style="font-size:17px;font-weight:bold;padding-bottom:4px;">Conclusion</div>
{{- if eq .Pattern "scan"}}
<div>This looks like an automated scan. {{if eq .KnownPaths 1}}1 request was{{else}}{{.KnownPaths}} requests were{{end}} for configuration, admin or backup files that scanners often look for. This does not mean that any data was taken.</div>
{{- else if eq .Pattern "login"}}
<div>The same endpoint was refused each time. That fits repeated failed logins, by an attacker or by a user or app with a wrong password.</div>
{{- else}}
<div>No known pattern was found. It can be an attacker, but also an app or browser with an expired session. Check the endpoints above.</div>
{{- end}}
</td>
</tr>
{{- end}}

</table>
</td>
</tr>
</table>
</body>
</html>
`

// DefaultHTMLUnbanTemplate is the HTML email of the end of a ban.
const DefaultHTMLUnbanTemplate = `{{- /*
  EMAIL FOR THE END OF A BAN

  You can edit this file freely, just like ban.html.

  Available fields:
  .IP       the IP address
  .Date     time when the ban ended
  .Message  original message of the plugin
*/ -}}
<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Ban ended</title>
</head>
<body style="margin:0;padding:0;background-color:#eef1f5;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background-color:#eef1f5;">
<tr>
<td align="center" style="padding:24px 8px;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:680px;background-color:#ffffff;border:1px solid #d8dee6;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:1.5;color:#1f2933;">
<tr>
<td style="padding:24px;background-color:#1f6f43;color:#ffffff;">
<div style="font-size:14px;">Traefik Fail2Ban</div>
<div style="font-size:24px;font-weight:bold;line-height:1.3;">{{.IP}} is no longer banned</div>
<div style="font-size:14px;">{{.Date}}</div>
</td>
</tr>
<tr>
<td style="padding:24px;">The ban has ended. This IP address can use your websites again. New refused requests are counted from the start.</td>
</tr>
</table>
</td>
</tr>
</table>
</body>
</html>
`
