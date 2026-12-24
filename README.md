# City Pop Go 🎶

Discord music bot written in Go, based on the feature set of [DiscordBot](https://github.com/RyotaMarco/DiscordBot).

## Requirements
- Go 1.24+
- FFmpeg and yt-dlp on PATH
- Discord application bot token, with **bot** and **applications.commands** scopes
- Bot voice permissions: Connect and Speak

## Setup
1. Copy `.env.example` to `.env`.
2. Set `DISCORD_TOKEN`; optionally set `DISCORD_GUILD_ID` to your test server for immediate slash-command registration.
3. Install FFmpeg and yt-dlp (`python -m pip install -U yt-dlp`).
4. Run `go mod tidy` and `go run ./cmd/bot`.

## Commands
`/play query:` YouTube URL, playlist URL or text search (up to 25 playlist entries)
`/queue`, `/now`, `/skip`, `/pause`, `/resume`, `/stop`, `/shuffle`, `/clear`, `/remove position:`.

## Notes
The YouTube extraction process is best-effort and can fail due to site changes, restrictions or rate limiting. Keep yt-dlp updated. This branch is a development implementation and still requires a successful build and Discord voice integration test before being considered production-ready. Do not commit your Discord token. Only stream content you are authorized to use.
