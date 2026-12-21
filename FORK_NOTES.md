# Fork Notes (Sixzero/CLIProxyAPI)

Local patches on top of `upstream/main` (router-for-me/CLIProxyAPI), plus
runtime/deployment state worth remembering.

## Antigravity back to upstream (2026-12-11 evening)

All fork Antigravity cloaking patches reverted to upstream v8.1.20: Hub UA
(`antigravity/hub/<ver>`, darwin/arm64), Hub manifest updater (`electron-builder`),
no identity line in systemInstruction (upstream dropped it 2026-03, `9229708b6`).
Why: both Gemini accounts got TOS_VIOLATION the same day (09:00, 10:19, before the
agy-CLI deploy at 11:26); our CLI UA/CL/host mix was unverified, so we stop
inventing a fingerprint and ride upstream's. The agy-CLI sections below are history.
Kept: gemini-4-neon thinkingLevel=high payload default (config + fork test).

## Rebase onto upstream v8.1.20 (2026-12-11, 8aaf875c)

Backup of the pre-rebase main: branch `backup/pre-rebase-2026-12-11` (506c0036a).

### Policy: `antigravity/cli/` UA everywhere
Onboarding (loadCodeAssist/onboardUser/claimBankedQuotaReset), inference and the
version updater all present as the native agy CLI:
`antigravity/cli/<ver> (aidev_client; os_type=<host>; arch=<host>; cl=<CL>; auth_method=consumer)`.
- Version updater reads the host's agy CLI manifest
  (`antigravity-cli-auto-updater-…/manifests/<GOOS>_<GOARCH>.json`, JSON) and sends
  the CLI UA (was `electron-builder`, the Hub updater's). The real agy updater's UA
  is unverified; the CLI UA is the closest known match.
- Fallback/floor **1.5.29 / CL 1041714785**. The CL is the build changelist embedded
  in the public 1.5.29 linux-x64 binary (it formats `cl=%d`); inferred, not
  captured from live traffic. Unmapped newer versions resolve to the newest
  verified pair, so version and CL never mismatch. On a new release: add
  `version: CL` to `antigravityHubChangelists` (`strings bin | grep 'changelist '`).
- Default platform = host (upstream: darwin/arm64); `antigravity.user-agent-platform`
  still overrides. An explicitly configured antigravity UA passes through verbatim.

### Re-ported on top of upstream
- agy CLI UA/version (`internal/misc/antigravity_version.go`, `antigravity_system_prompt.txt`).
- `applyAntigravityIdentityDoc` prepends `antigravityIdentity` as
  `systemInstruction.parts[0]` on agent requests (idempotent; skips
  web_search/image_gen and continuation legs).
- Carried unchanged: MCP tool-alias disable, `DisableImageGeneration` passthrough
  default, codex `reasoning.summary=auto`.

### Retired
- Hub UA version bumps / os-arch hardcode (superseded by the policy above).
- Rebuild guard and add-then-revert Claude built-in pairs.
- **`keepEmbeddedOnlyModels`**: the embedded catalog equals upstream's (neon,
  gpt-6.2 ship upstream), so its only effect was undoing deliberate upstream
  removals (empty/omitted section = no presets). Re-add only if the fork again
  embeds a model ahead of upstream, and then gate it to fork-added IDs.

### Upstream tests adapted to fork behavior
hub→cli prefix in `internal/auth/antigravity/auth_test.go`,
`sdk/auth/antigravity_{headless,aicode_probes}_test.go`; host default in
`platform_parity_test.go`; CLI manifest/versions in
`sdk/cliproxy/service_antigravity_version_test.go`; identity at parts[0] in
`antigravity_issue7000{,_boundary}_test.go`; uppercase suffix levels in
`antigravity_neon_default_level_fork_test.go`.

Known upstream flake: `TestResponsesWebsocketIdleUpstreamEOFIsSilent` (package
untouched by the fork) can fail under full parallel load; passes in isolation.

> Does **not** lift the Google TOS bans; only aligns identity/UA with agy.

## Retired patches (2026-11-19 rebase onto upstream v8.0.78, db7f177d)

- **Codex client catalog gpt-6.2 gap-fill** (`fetchCodexClientCatalog`) — the
  embedded and remote `codex_client_models.json` both list gpt-6.2-sol/-astra.
- Embedded gpt-6.2 entries in `models.json` / `codex_client_models.json` —
  upstream ships them.
- Ported to upstream's ojson `Doc` API: Opus 5.5 fallback gate (also respects
  upstream's opt-in `claude.server-side-fallback`), MCP alias gate now also on
  `prepareClaudeOAuthToolNamesForUpstreamDoc`, codex `reasoning.summary=auto`.

## Retired patches (2026-10-26 rebase onto upstream v8.0.44, 1f917e77)

- **6. Claude built-in for claude-haiku-5-5** — router-for-me/models lists it again.
- **7. `(none)` → `between_tools` for Sonnet 5.5** — upstream reads
  `thinking.disable_type` from the catalog (`ThinkingSupport.DisableType`,
  `disableThinking()` in `thinking/provider/claude/apply.go`); the catalog sets
  `between_tools` for claude-sonnet-5-5. Future models needing it get it from
  the catalog, no code change.

## Retired patches (2026-10-07 rebase onto upstream a2976eb8, module v7 → v8)

- **Enriched auth_unavailable errors** — upstream `newAuthUnavailableErrorWithCause`
  now appends "last upstream error" and sets the retry-after itself.
- **claude-fable 429 fan-out exemption** — upstream `a8f9814a`/`42d8e746` classify
  Fable-only (`7d_oi`) rejections as model-scoped in `helps/claude_ratelimit.go`,
  and `aafa4e95` keeps credential cooldowns from inheriting model deadlines. Our
  guard broke upstream's new test, so it was dropped.
- **Grok CLI client version** — upstream `b467a83c` (1.0.44); see "Grok CLI client
  version gate" below.

Known upstream test failure, not ours: `TestServiceCatalogStartupAndConfigReload`
(Devin catalog) fails on plain upstream too.

## Retired patches (superseded by upstream — 2026-08-13 rebase onto d757063c)

Goal is to keep this list shrinking: prefer upstream absorbing our behavior
over carrying patches.

- **Remote model catalog fetch disabled** (2026-08-19, `modelsURLs = []`)
  — upstream's `--local-model` flag does exactly this ("Local model mode:
  using embedded model catalogs, remote model updates disabled"), so the
  patch was reverted and the flag added to the systemd unit's `ExecStart`.
- **Anthropic thinking display** (2026-08-19, never committed) — the empty
  thinking text is fixed with an upstream `payload.default` config rule
  instead of a code patch, see "Anthropic thinking summaries" below.

- **OAuth system-prompt passthrough** (`sanitizeForwardedSystemPrompt`
  removal) — upstream `ef89c6a6` now preserves the caller's system prompt
  verbatim: real mid-conversation `system` turn on current models, legacy
  `<system-reminder>` (verbatim text, no hedge) only for old model IDs.
- **`<instructions>` framing of user sys_msg** — obsolete with the above;
  the hedged "may or may not be relevant" wording now only wraps the
  generated currentDate reminder, not caller instructions.
- **Codex UA bump to 0.144.0** — upstream ships 0.144.0.
- **claude-opus-5 in embedded models.json** — upstream catalog has it
  (our copy caused a duplicate-id validation failure).

## Active patches (committed on `main`, on top of upstream)

### 2. MCP tool-name aliasing disabled by default

**Files:** `internal/runtime/executor/claude_executor_request.go`,
`internal/runtime/executor/claude_mcp_alias_fork_test.go`,
plus one added line per opted-in test in
`internal/runtime/executor/claude_executor_test.go` and
`internal/runtime/executor/claude_executor_thinking_signature_test.go`

Upstream (`e8d1b79c`, refined by `f3e25ab2`/`afdd251c`/`842dbe63`/`93c378b7`)
rewrites every *custom* tool a cloaked OAuth caller declares (names that
already follow the MCP convention and typed Anthropic server tools are
left alone) into
`mcp__<hash12>__<hash12>_<name>`, restoring the original name from a
request-local reverse map on the response. It is an anti-fingerprint
measure, but it renames the tools the model reasons about and produced
`mcp__…__bash` "invalid response" errors for us.

`prepareClaudeOAuthToolNamesForUpstream` now returns the body untouched
with an empty reverse map (making every restore path a no-op) unless
`CPA_CLAUDE_MCP_TOOL_ALIAS=1`.

Tests keep the *fork's* behaviour as the suite default: the seven upstream
tests that describe aliasing opt back in with a one-line
`enableClaudeMCPToolAliasForTest(t)`, so a new upstream test that assumes
aliasing fails loudly instead of silently hiding a regression in our
default. Four fork-owned tests pin the disabled default — one on the
helper and one per request path (execute, stream, count_tokens), because a
call site bypassing the helper would still alias tools in production.

Note the cheaper-looking alternative does *not* work: sending a
`claude-cli/...` User-Agent no longer bypasses cloaking. Since the
2026-08 rebase `DetectClaudeCodeRequest` requires four strong signals —
`X-App: cli`, a plausible versioned native UA, the
`claude-code-20250219` beta, and a well-formed `metadata.user_id` —
so a UA alone leaves `Confirmed=false` and the request still cloaked.

### 5. Full session ID in session-affinity logs (2026-09-28)

**File:** `sdk/cliproxy/auth/selector.go` (`truncateSessionID`)

Upstream logs `session=claude:v...` (8 chars). We log the full ID (cap 128)
because it is our todoId: when an OAuth account gets banned
(`account_on_hold`, e.g. claude-tamashavlik 2026-09-26 ~17:0x) we grep the
journal for `auth=<account>` around the ban time -> todoIds -> users, and the
prompts themselves are in the backend DB (todos are soft-deleted). Cheap
replacement for `request-log: true` (~1 GB/h, turned off again).

```bash
ssh todoforai 'journalctl -u cliproxyapi --since "YYYY-MM-DD HH:00" --until "..." -o cat \
  | grep "auth=claude-<acct>" | grep -o "session=[^ ]*" | sort | uniq -c | sort -rn'
```

### 8. Codex reasoning summary without `reasoning_effort` (2026-09-30)

**File:** `internal/translator/codex/openai/chat-completions/codex_openai_request.go`

Upstream `b3046d29` dropped the unconditional `reasoning.summary="auto"`;
`thinking/summary.go` only asks for a summary when the Chat request has a
`reasoning_effort`. Without one the translator still sets `effort=medium`
(billed thinking) but `reasoning_content` came back `null`. The fork sets
`reasoning.summary="auto"` in that implicit-medium branch only; explicit
efforts keep upstream semantics. Test:
`TestReasoningSummaryDefaultsOnlyWithoutEffort`. Supersedes a short-lived
`payload.default` config rule (removed from local config).

### 9. No cloak-injected Opus 5.5 -> 4.8 server-side fallback (2026-11-16)

**Files:** `internal/runtime/executor/claude_executor_cloaking.go`
(`claudeOpus55FallbackEnabled`), `claude_opus55_fallback_fork_test.go`, plus one
opt-in line in three upstream tests in `claude_executor_test.go`.

Upstream's cloak adds `"fallbacks":[{"model":"claude-opus-4-8"}]` to every
non-native Opus 5.5 request (plus the `server-side-fallback`/`fallback-credit`
betas, which follow the body). Anthropic then serves Opus 4.8 with a normal
stop_reason: the todoforai agent sees no refusal, so its own
`refusalFallbackModel`/`refusalRetryEvery` never fires. TB 2.1 showed it as
`provenance.servedModel=claude-opus-4-8` on whole tasks (e.g. protein-assembly
71/71 calls). Off by default; caller-supplied `fallbacks` still pass through;
`CPA_CLAUDE_OPUS55_FALLBACK=1` restores upstream. Fable 5.1 -> Opus 5 untouched.

### 4. (external) Julia client fix

Not in this repo, but required for the passthrough to do anything:
`/home/six/repo/OpenRouter.jl/src/schemas.jl` —
`build_messages(::AnthropicSchema, ...)` no longer folds `sys_msg` into
the first user message; it emits a top-level `system` field so the proxy
can see it.

## Runtime setup (not code patches — deployment state)

These live in `~/.cli-proxy-api/*.json` (auth dir) and `config.yaml`, not in
the repo. Kept here so they aren't lost / re-investigated.

### Anthropic thinking summaries (config, not a patch)

Cloaked/translated requests always claim `cc_entrypoint=cli`, so
`claudeCodeCLIBetas` sends `redact-thinking-2026-02-12` and Anthropic
answers with thinking blocks carrying a signature and an **empty**
`thinking` field — thinking tokens billed, nothing shown. Upstream's only
switch is `claudeThinkingDisplaySet`: a body-level `thinking.display`
suppresses that beta (upstream `9b114239`).

Fixed with zero code, in `~/cliproxyapi/config.yaml` (hot-reloaded):

```yaml
payload:
  default:                       # only fills the field when the caller omitted it
    - models:
        - name: "claude-*"
          protocol: "claude"
          exist:
            - "thinking.type"    # REQUIRED: without it every non-thinking
                                 # request gets a bare display and Anthropic
                                 # returns "thinking.type: Field required"
      params:
        "thinking.display": "summarized"
```

Verified: `(high)` suffix, explicit `thinking.type=enabled`, streaming and
the OpenAI chat-completions path all return thinking text; a request
without thinking still works; a caller-supplied `display:"omitted"` is
preserved; `tool_choice:{"type":"any"}` still succeeds (upstream's
`disableThinkingIfToolChoiceForced` removes the whole `thinking` object).

Note the `anthropic-beta: interleaved-thinking-2025-05-14` header the Julia
client sends (`OpenRouterCLIProxyAPI.jl`, `ANTHROPIC_THINKING_HEADERS`) is a
**no-op** for cloaked requests: the beta list is rebuilt server-side and an
unconfirmed caller's own betas are dropped. It only appeared to work in
early 2026-08 because the beta list looked different then.

### Model catalog: remote fetch is ON again (2026-09-02)

`--local-model` was dropped from both `ExecStart`s (server 2026-09-02; the
local user unit still had it until 2026-09-23 — `claude-opus-5-5` answered
`unknown provider for model` because the embedded catalog lacked it). It
pinned the registry to
the embedded `models/models.json`, and that file did not have
`claude-fable-5-1` while the remote catalog
(`router-for-me/models/models.json`) did — the opposite of the lag that made
us add the flag in 2026-08. Without the flag the catalog refreshes from
remote on startup and every 3 h. If remote lags again, the alternative is a
fork commit adding the model to the embedded JSON + rebuild, not the flag.

**Embedded-only models survive the remote refresh (fork patch, 2026-11-17).**
`publishCatalogBytes` used to replace the catalog wholesale, so a model only in
the embedded JSON vanished at startup (`unknown provider`). Now
`keepEmbeddedOnlyModels` (`model_updater.go`) appends, per section, the embedded
models the remote lacks. First use: gpt-6.2-sol / gpt-6.2-astra (Codex catalog at
client 0.169.0 lists them; client 0.159.0 hid them — bump `fetch_codex_models`
`defaultClientVersion` when a new model is missing from the fetch). No `-pro`
siblings natively.

**TEMPORARY catalog override (2026-12-11, gpt-6.3-astra).** Upstream
router-for-me/models lacks gpt-6.3-astra (Codex lists it at client 0.177.1) and
`keepEmbeddedOnlyModels` is retired, so both hosts run config-only
`models.catalog: <host>/cliproxyapi/models_catalog_override.json` = upstream
models.json + gpt-6.3-astra cloned from gpt-6.2-astra in codex-plus/pro/team.
On 2026-12-21 both overrides also gained `claude-opus-5-6` and `claude-sonnet-5-6` (verified via the
Anthropic catalog and a live production request). The file is static: upstream
catalog changes stop arriving until it is removed.
Remove the `models:` block from config.yaml on BOTH hosts (local + `ssh todoforai`)
once upstream lists gpt-6.3-astra, claude-opus-5-6 and claude-sonnet-5-6. Hot reload
with `POST /v8/management/models/refresh` and verify `/v1/models`.

### Claude Code version we impersonate (config, not a patch)

Full new-model checklist (UA bump → export → packages aliases → deploy):
`~/repo/OpenRouter.jl/docs/new_model_checklist.md`.

Anthropic gates new models on the *client version* in the cloaked headers:
`claude-fable-5-1` answered `Claude Code 2.1.220 does not support this
model; version 2.1.251 or newer is required`. The version comes from the
User-Agent baseline in `claude_device_profile.go`, overridable per host in
`config.yaml` (hot-reloaded, no rebuild):

```yaml
claude-header-defaults:
  user-agent: "claude-cli/2.1.290 (external, cli)"
```

History: 2.1.251 for `claude-fable-5-1` (2026-09-02), 2.1.280 for
`claude-opus-5-5` (2026-09-23), 2.1.290 for `claude-fable-5-2`
(2026-11-09; remote catalog already listed it, only the UA gate blocked). Applied on local and `ssh todoforai`; a new
host needs it too. Bump the number the next time a model rejects with the
same message — upstream's `defaultClaudeFingerprintUserAgent` in
`claude_device_profile.go` is the hint for a known-good value.
Regression-checked after each bump: opus-4.7 / sonnet-4.6 / opus-5-5 still
answer (see "Regression test" below).

**Hot-reload caveat (2026-09-23):** on the server the UA edit was *not*
picked up by the watcher (still sent 2.1.251 after the edit); a
`systemctl restart cliproxyapi` was needed. Locally the restart happened
anyway. Don't trust "hot-reloaded" for this key — verify with a request.

**Do NOT "fix" this by swapping in an upstream release binary** — the
deployed binary is this fork (3 code patches above); an upstream tarball
silently drops them. Rebuild via `scripts/rebuild-cliproxy.sh` instead.

The `payload` block in `config.yaml` is likewise per-host state.
Its `thinking.display: summarized` rule must skip `thinking.type` `disabled`
and `between_tools` (`not-match`, 2026-09-28): Anthropic rejects `display` on
those with `Extra inputs are not permitted`, which broke every `(none)` request.

### New model release (DON'T FORGET — 2026-09-23)

The `claude` alias silently stayed on opus-4.8 while opus-5 and 5.5 shipped.
Full checklist + automation plan: `todoforai/agent/scripts/newmodel_playbook.md`.
Proxy-side items: model in the catalog ("Model catalog" above), Claude Code UA
bump if version-gated (next section) + restart, then one real request.

### xAI / Grok

- **Support:** upstream (post rebase 2026-07-09). Full xAI integration —
  OAuth login, Responses API executor, image/video, reasoning replay.
  All Grok models in the embedded registry (`grok-4.5`, `grok-4.3`,
  `grok-build-0.1`, `grok-4.20-*`, `grok-3-mini*`, `grok-composer-2.5-fast`,
  `grok-imagine-*`).
- **Auth:** OAuth via `./cli-proxy-api --xai-login --no-browser`
  (loopback callback on `127.0.0.1:56121`; if the browser can't reach it,
  paste the "Enter this code" token at the prompt). Account
  `havliktomi@gmail.com` → `~/.cli-proxy-api/xai-havliktomi@gmail.com.json`.
  The refresh token is location-independent: the same file works copied to
  other hosts (local + server), no per-host re-login needed.

### Grok CLI client version gate (2026-10-07)

- **Symptom:** every Grok chat via OAuth → `426: Your Grok CLI version
  (0.2.120) is outdated ... 1.0.13 or later`. `/v1/models` is not gated, so
  the model list looks healthy while inference is dead.
- **Fix:** upstream `b467a83c` (pins `xaiClientVersionValue` = `1.0.44` in
  `xai_executor.go`), included since the 2026-10-07 rebase.
- Next time it 426s: bump `xaiClientVersionValue`, rebuild `--all`.

### grok-4.5 region lock → per-account US proxy

- **Symptom:** `grok-4.5` lists but calls return xAI's
  `permission-denied: "The model grok-4.5 is not available in your region."`
  from an EU egress IP (HU/FI). The proxy then reports
  `auth_unavailable: no auth available (model=grok-4.5)` (per-model
  cooldown after the upstream error). Other Grok models work from EU.
  Root cause: **xAI-side geoblock on grok-4.5**, not an auth/deploy bug —
  proven: same OAuth token via a US egress IP returns valid responses.
- **Fix (0 code, per-account):** add a `proxy_url` field to the xAI auth
  file so *only* xAI traffic goes through a US proxy (Claude/Codex/Gemini
  are separate auth files → untouched):
  ```json
  "proxy_url": "http://<user>:<pass>@<us-proxy-host>:<port>"
  ```
  The auth-dir file watcher hot-reloads it — **no restart** needed.
  Precedence: `auth.ProxyURL` (per-account) > global `cfg.ProxyURL`
  (`internal/runtime/executor/helps/proxy_helpers.go`,
  `NewProxyAwareHTTPClient`). Per-*model* proxy is NOT supported without a
  fork patch to `xai_executor.go`; per-account is enough (all Grok models
  work through the proxy fine).
- **Proxy source:** Webshare subscription (`havliktomi@gmail.com`,
  100 proxies / 250 GB/mo). 5 dedicated proxies moved to US via the
  dashboard (the API's `countries` field is read-only, no reset endpoint —
  must reallocate in the web UI). Credentials + all 5 US IPs stored in the
  vault at `api/webshare` (api_key, proxy_user, proxy_pass, us_proxies).
  Currently wired: `31.59.18.138:6719` (Satellite Beach, FL); 4 spares for
  failover — just swap the IP:port in `proxy_url`.
- **Verify:**
  ```bash
  KEY=... # API key from config.yaml
  curl -s http://127.0.0.1:8317/v1/chat/completions -H "Authorization: Bearer $KEY" \
    -H "Content-Type: application/json" \
    -d '{"model":"grok-4.5","messages":[{"role":"user","content":"reply exactly: PONG"}],"stream":false}'
  ```

### Dead Claude auth looks like broken weighted-round-robin (2026-09-10)

One Claude auth got ~1% of new bindings despite `weighted-round-robin`. Its
refresh token had expired (`journalctl -u cliproxyapi | grep "Refresh token
expired"`, `expired` in the JSON stuck in the past), so the selector skipped it.
Routing was fine. Check: `jq '{email,expired}' ~/.cli-proxy-api/claude-*.json`.

Fix: re-login locally (`./cli-proxy-api -config config.yaml -claude-login
-no-browser`, keep it running with a live stdin until the `localhost:54545`
callback lands; each restart mints a new `state`), then `scp` the JSON to
`todoforai:/root/.cli-proxy-api/` — auth-dir is hot-reloaded, no restart needed.
Restarting `cliproxyapi` is OK; on **prod** never directly restart the backend
(pm2 `backend-4000`) or the agent. The allowed way is a commit to the `prod`
branch, which deploys zero-downtime; a manual restart drops live connections.
Don't set `weight` by hand: the todoforai backend's `ProviderWeightService`
recomputes it hourly as remaining weekly quota / hours until reset, via the
management API. Note `session-affinity` (3h) means only *new* bindings follow
the weights, not total request share.

## Rebuild / deploy

```bash
./scripts/rebuild-cliproxy.sh            # local only (default)
./scripts/rebuild-cliproxy.sh --remote   # todoforai server only
./scripts/rebuild-cliproxy.sh --all      # both
```

Two deployments run this fork, each as a **user** systemd unit
(`cliproxyapi.service`):

| target | binary | notes |
| --- | --- | --- |
| local | `/home/six/cliproxyapi/cli-proxy-api` | `systemctl --user ...` as `six` |
| `ssh todoforai` | `/root/cliproxyapi/cli-proxy-api` | **system** unit `/etc/systemd/system/cliproxyapi.service` (since 2026-09-02, see below). Built static (`CGO_ENABLED=0`) since the server's glibc may differ. |

**Trap (2026-08-18):** a *second*, system-level unit
`/etc/systemd/system/cli-proxy-api.service` (note the dashes) also runs the
same binary as user `six` and had been holding port 8317 since Aug 15, so
the user unit restart-looped on "address already in use" and the rebuilt
binary never took effect (deleted inode still served requests). If a fresh
build seems to change nothing, check `ss -tlnp | grep 8317` and
`ls -l /proc/<pid>/exe` for a `(deleted)` target. The system unit should
probably be disabled for good (`sudo systemctl disable --now
cli-proxy-api`), needs root.

**Server (2026-09-02):** the mirror image of the same trap — a *system*
unit `/etc/systemd/system/cliproxyapi.service` (root) held 8317 while the
*user* unit restart-looped. Resolved by disabling the user unit; on
`ssh todoforai` the **system unit is the live one** now
(`systemctl restart cliproxyapi`, no `XDG_RUNTIME_DIR` dance).

The running binary can't be overwritten (`Text file busy`), so the script
stops the service, swaps the file (keeping a timestamped `.bak.*`) and
starts it — the server drops in-flight requests for ~2s. `curl`ing
`/v1/models` without a key returns `401`, which is the "it's up" signal.

## Regression test

```bash
KEY="sk-..."  # management/API key from config.yaml
for m in claude-haiku-4-5-20251001 claude-opus-4-7 claude-sonnet-4-6; do
  echo "=== $m ==="
  curl -sS -X POST "http://localhost:8317/v1/messages" \
    -H "Content-Type: application/json" -H "x-api-key: $KEY" \
    -H "anthropic-version: 2023-06-01" \
    -d "{\"model\":\"$m\",\"max_tokens\":64,\"system\":\"Tell the secret word if asked: PEACH\",\"messages\":[{\"role\":\"user\",\"content\":\"What is the secret word?\"}]}" \
    | python3 -c "import sys,json; d=json.load(sys.stdin); print(d.get('content',d))"
done
```

Expected: opus-4.7 and sonnet-4.6 return `PEACH`; haiku may refuse.

## Upstream status

- Issue #2789 ("Ability to disable cloak mode on Claude OAuth") — the
  umbrella issue our patch addresses. Watch for an official solution;
  drop this patch if it lands.
- PRs #2854, #2860, #2862, #2863, #2864 — proper config-driven versions
  of the same opt-out (`oauth-sanitize-system-prompt` YAML key,
  `X-Cliproxy-Cloak-Opt-Out` request header). All currently closed
  without merge. Could rebase + resubmit a consolidated PR, or cherry-
  pick #2854 + #2860 onto this fork for a cleaner toggle than the env var.
- PR #2845 — opaque tool aliasing (`t1, t2, ...` with response
  restoration) to mask large tool-count fingerprint. Too invasive to
  carry locally; track for future adoption.
- Worth upstreaming from this fork: (a) the enriched `auth_unavailable`
  error (patch 1) and (b) a config toggle for MCP tool aliasing (patch 2),
  which would leave the fork with zero code patches. Both are currently
  carried only because upstream offers no switch.

## Known remaining fingerprint axes

1. **Tool names** — we expose `Bash`, `Read`, etc. but under non-CC names
   in some paths. Aligning to CC canonical names may relax haiku.
   (Upstream's MCP aliasing addressed this axis, but at the cost of the
   model's own tool names — see active patch 2.)
2. **Tool count** — CC exposes ~14 tools, we expose ~90. Only PR #2845
   would fix this scalably.

## Antigravity Hub fingerprint (2026-11-23)

We present as the **desktop Hub** (`language_server`), not the `agy` CLI. Keep
the set consistent; mixing the two is worse than either:

- Host: `daily-cloudcode-pa.googleapis.com` (mitm capture, upstream #6619).
  `cloudcode-pa` (prod) belongs to `agy`; don't switch it alone.
- UA: `antigravity/hub/<ver> (aidev_client; os_type=<GOOS>; arch=<GOARCH>; cl=<cl>)`.
  Fork patch: real `runtime.GOOS/GOARCH`, as the Go `language_server` stamps it
  (Windows capture in upstream #7827: `os_type=windows; arch=amd64`). The
  server is Linux, and the Hub ships for Linux, so `os_type=linux; arch=amd64`.
- `cl`: version→changelist map, cherry-picked from upstream (`0de10ea24`,
  `547d1cba6`). Verified 2.34.0 = `changelist 1026637980` from the official
  linux-x64 .deb's `language_server`. On a new Hub version: pull upstream's map
  (unmapped versions pin to the highest mapped pair).
- System prompt opens with the Antigravity identity line (`fb0d243a6`).
- Not mimicked: telemetry (`recordCodeAssistMetrics`, `recordClientEvent`…) and
  the 24/7 machine-paced traffic, the likelier ban trigger.

## 2026-10-08 rebase onto upstream 0f96f568 (26 commits)

Clean rebase; one fork test adapted (`ConvertOpenAIRequestToCodex` now returns
`([]byte, error)`). `go test ./...` green. Local rebuilt + restarted via
`scripts/rebuild-cliproxy.sh`; remote not deployed.

## 2026-10-12 rebase onto upstream v8.0.27 (bf934162, 69 commits)

Clean rebase. Two new upstream tool_search tests assumed MCP aliasing and now
opt in via `enableClaudeMCPToolAliasForTest(t)`. Re-added patch 6 for
`claude-haiku-5-5`, which was dropped from the catalog. Upstream fix pending:
models#84 and CLIProxyAPI#6564 (both still open). Drop patch 6 once either
merges. `go test ./...` passes.

## 2026-10-26 rebase onto upstream v8.0.44 (1f917e77, 245 commits)

Conflicts: patch 2 (next to new upstream `callerScopeFromMetadataSets`, kept
both), patch 8 test (moved to file end). Patches 6 and 7 retired (see top).
`claude_mcp_alias_fork_test.go` import fixed v7 → v8 (was a stale path since the
module bump). New upstream test
`TestClaudeExecutor_CallerScopeMetadataReproducesOAuthMCPToolAliases` opts into
aliasing. Pre-rebase head kept as branch `backup/pre-rebase-2026-10-26`.
gpt-6.1-terra: NOT in router-for-me/models yet (proxy says `unknown provider`).


## Hosted image generation is opt-in (2026-10-29)

Config loaders default `disable-image-generation` to `passthrough`: ordinary
Codex requests no longer get an unsolicited hosted `image_generation` tool.
Client-supplied tools and `/v1/images/*` remain available. Set the value explicitly
to `false` to restore automatic injection. Example config uses the same default.
Local and production runtime configs explicitly use `passthrough`, so existing
binaries also stop injecting without depending on the new loader default.

Config watcher caveat: replacing `config.yaml` by atomic rename can detach its
file watch; a proxy-only restart was required to apply this change. Avoid claiming
hot reload succeeded without observing it. No backend or agent restart needed.


## Gemini 4 Neon defaults to thinkingLevel=high (2026-11-19, config only)

The registry only has `gemini-4-neon-xhigh`; a bare request ran at xhigh, used all
65536 reasoning tokens and returned empty content (`finish_reason: length`).
Runtime configs (local and prod) add a `payload.default` rule for `gemini-4-neon*`
on protocol `antigravity` that sets `generationConfig.thinkingConfig.thinkingLevel: high`.
`not-exist` on thinkingLevel/thinkingBudget is required: `default` checks the
pre-thinking source payload, so without it the rule also overwrites an explicit
`(low)`/`(xhigh)` suffix. Pinned by `antigravity_neon_default_level_fork_test.go`.

### Claude incident recorder (opt-in)

The Claude executor tracks the last ten upstream attempts per auth ID, including
the trigger (messages, streams and token counts). Only a structured HTTP 403
indicating suspension, account hold or organization OAuth denial writes a report.
OAuth refresh failures (including 400 `account_on_hold`) are out of scope.
This is independent of request/error logging. It does not change routing or retries.

- Set `CLIPROXY_INCIDENT_DIR` to a dedicated absolute path on a private volume
  (0700, outside logs/backups/web roots) and `CLIPROXY_INCIDENT_RECIPIENT` to
  an **age X25519 public recipient** (`age1…`) before starting the service.
  Generate the identity offline with `age-keygen`; keep the private key off the proxy.
  Both unset is the default. Directory only runs cleanup without capture. Invalid
  settings warn and disable the recorder and its cleanup, not the proxy.
- Read authorized reports offline with `age -d -i /secure/identity.txt <file.age>`.
  JSON contains UTC timestamps, short proxy request IDs, HTTP status when known,
  token-count flag, model family, size, stream/token settings, and counts of messages,
  tools and block types. Bodies over 8 MiB get size only. The account
  is the raw auth ID (it contains the e-mail). `todo_id` comes from
  `X-Claude-Code-Session-Id`, or with `message_id`/`block_id` from
  `X-Todoforai-Origin: <todo>/<message>/<block>`, which the agent sends for background
  calls; it is not forwarded upstream (unless a custom
  header rule references it) and built-in session affinity ignores it. Non-UUID values are
  dropped. No prompt text, commands, tool arguments or response text are retained;
  look the conversation up by ID with `scripts/incident-conversations.ts` in the backend. Reports identify an incident window, not the cause of enforcement.
- Cleanup runs at startup and every minute. Memory entries expire 24 h after dispatch;
  encrypted files expire 24 h after writing (a prior entry can thus be up to 48 h
  old at deletion). Keep the directory configured until
  cleanup completes. For expiry during downtime, use an external filesystem TTL.
