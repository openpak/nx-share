# Changelog

## v0.1.6 — 2026-12-19

- Forward capability-scoped `GET /_openpak/s3/dl/<64 lowercase hex digits>` requests to `NX_SPLATOON3_URL` for Splatoon 3 UGC attachment downloads (plaza drawings, locker photos, and battle replays), stripping inbound credentials, refusing redirects and query strings, and capping responses at 256 KiB.

## v0.1.3 — 2026-12-14

- Handle termination during service restarts. Allow active requests up to six seconds to finish. Long-lived connections can close at the deadline.

## v0.1.2 — 2026-11-04

- maintenance

## 0.1.1

- Page: a 30-second timeout when the console never hands over its NSA id token, X keeps the
  browser's own close, spacing above the Post button; favicon requests are a quiet 404.

## 0.1.0

- The share applet's post page on `web-<env>.share.srv.nintendo.net`: Album -> Post sends one
  screenshot to OpenVerse as the console's user, with the game's name, a message and a spoiler
  flag. Videos are declined on the page.
