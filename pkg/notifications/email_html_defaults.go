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
  .DurationText     duration of the ban, for example "1 uur"
  .Until            time when the ban ends
  .Message          original message of the plugin
  .HasDetails       true if requests were recorded
  .Attempts         number of recorded requests that counted
  .PluginCount      counter of the plugin
  .CountDiffers     true if those two differ
  .MaxRetry         configured maximum
  .FindtimeText     configured time window, for example "10 minuten"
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
<html lang="nl">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>IP-adres geblokkeerd</title>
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
<div style="font-size:24px;font-weight:bold;line-height:1.3;">{{.IP}} is geblokkeerd</div>
<div style="font-size:14px;">{{.Date}}, voor {{.DurationText}}</div>
</td>
</tr>

<!-- Summary -->
<tr>
<td class="box" style="padding:24px 24px 8px 24px;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="font-size:14px;">
<tr>
<td class="label" width="150" valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Blokkade loopt tot</td>
<td valign="top" style="padding:6px 0;font-weight:bold;">{{.Until}}</td>
</tr>
{{- if .HasDetails}}
<tr>
<td valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Reden</td>
<td valign="top" style="padding:6px 0;">Het maximum van {{.MaxRetry}} geweigerde requests binnen {{.FindtimeText}} is bereikt.</td>
</tr>
<tr>
<td valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Pogingen</td>
<td valign="top" style="padding:6px 0;">{{.Attempts}}
{{- if .CountDiffers}} vastgelegd. De teller van de plugin stond op {{.PluginCount}}, omdat na een eerdere blokkade het eerste bezoek al meetelt.{{end}}</td>
</tr>
<tr>
<td valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Periode</td>
<td valign="top" style="padding:6px 0;">{{.First}} tot {{.Last}} ({{.SpanText}})</td>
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
<td valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Reden</td>
<td valign="top" style="padding:6px 0;">{{.Message}}</td>
</tr>
<tr>
<td valign="top" style="padding:6px 12px 6px 0;color:#52606d;">Requests</td>
<td valign="top" style="padding:6px 0;">Van deze blokkade zijn geen losse requests vastgelegd.</td>
</tr>
{{- end}}
</table>
</td>
</tr>

{{- if .HasDetails}}

<!-- Requests that counted -->
<tr>
<td class="box" style="padding:16px 24px 8px 24px;">
<div style="font-size:17px;font-weight:bold;">Aanleiding van de blokkade</div>
<div style="color:#52606d;padding-bottom:8px;">Deze requests telden mee.{{if .OmittedRequests}} {{.OmittedRequests}} oudere staan hier niet bij.{{end}}</div>
<table width="100%" cellpadding="0" cellspacing="0" style="border-collapse:collapse;font-size:13px;">
<tr style="background-color:#eef1f5;">
<th align="left" style="padding:8px;">Tijd</th>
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
<div style="font-size:17px;font-weight:bold;">Ook opgevraagd</div>
<div style="color:#52606d;padding-bottom:8px;">Deze requests mislukten ook, maar telden niet mee voor de blokkade.{{if .OmittedOthers}} {{.OmittedOthers}} oudere staan hier niet bij.{{end}}</div>
<table width="100%" cellpadding="0" cellspacing="0" style="border-collapse:collapse;font-size:13px;">
<tr style="background-color:#eef1f5;">
<th align="left" style="padding:8px;">Tijd</th>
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
<div style="font-size:17px;font-weight:bold;padding-bottom:4px;">Conclusie</div>
{{- if eq .Pattern "scan"}}
<div>Dit lijkt op een geautomatiseerde scan. {{if eq .KnownPaths 1}}1 request was{{else}}{{.KnownPaths}} requests waren{{end}} gericht op configuratie-, beheer- of back-upbestanden waar scanners vaak naar zoeken. Dit betekent niet dat er gegevens zijn buitgemaakt.</div>
{{- else if eq .Pattern "login"}}
<div>Steeds hetzelfde endpoint werd geweigerd. Dat past bij herhaald mislukt aanmelden, door een aanvaller of door een gebruiker of app met een verkeerd wachtwoord.</div>
{{- else}}
<div>Er is geen herkenbaar patroon gevonden. Het kan een aanvaller zijn, maar ook een app of browser met een verlopen sessie. Bekijk de endpoints hierboven.</div>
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
<html lang="nl">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Blokkade afgelopen</title>
</head>
<body style="margin:0;padding:0;background-color:#eef1f5;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="background-color:#eef1f5;">
<tr>
<td align="center" style="padding:24px 8px;">
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" style="max-width:680px;background-color:#ffffff;border:1px solid #d8dee6;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:1.5;color:#1f2933;">
<tr>
<td style="padding:24px;background-color:#1f6f43;color:#ffffff;">
<div style="font-size:14px;">Traefik Fail2Ban</div>
<div style="font-size:24px;font-weight:bold;line-height:1.3;">{{.IP}} is niet meer geblokkeerd</div>
<div style="font-size:14px;">{{.Date}}</div>
</td>
</tr>
<tr>
<td style="padding:24px;">De blokkade is afgelopen. Dit IP-adres heeft weer toegang tot je websites. Bij nieuwe geweigerde requests begint de telling opnieuw.</td>
</tr>
</table>
</td>
</tr>
</table>
</body>
</html>
`
