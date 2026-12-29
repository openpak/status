# Changelog — status

Generated from git history on 2026-09-15. `git log` stays the source
of truth; this file is the readable summary.

## Unreleased

- Core: split logs pipeline monitoring into primary (`https://openpak.org/healthz/logs`) and secondary (`https://openpak.org/healthz/logs-statusbox`) checks (`openpak/prds#802`).
- Switch vendor: monitor `Gang Beasts Costume DB`, `Super Animal Royale`, `PlayFab (Super Animal Royale)`, `Northgard (Shiro Games)`, and `Brawlhalla`, and register `brawlhalla`, `gang-beasts`, `super-animal-royale`, and `rivals-of-aether` in `gen-gatus`.
- Companion sites & Switch vendor: monitor `OpenDoom` (`https://doom.openpak.org/healthz`) and `OpenDoom (DOOM + DOOM II Mods)` (`https://ugcmods.bethesda.net/ugcmods/v2/content`) (`openpak/prds#659`).
- Switch vendor: monitor `PlayFab (DOOM + DOOM II)` (`https://a0c71.playfabapi.com/`) (`openpak/prds#656`).
- Switch NEX & Switch vendor: monitor `switch-minecraft-legends` (`23251/tcp`) and `PlayFab (Minecraft Legends)` (`https://1401d.playfabapi.com/`) (`openpak/prds#648`).
- Switch vendor: monitor Minecraft Bedrock Discovery (`https://client.discovery.minecraft-services.net/api/v1.0/discovery/MinecraftPE/builds/1.26.71`) and register `minecraft-bedrock` in `gen-gatus` (`openpak/prds#625`).

## v0.8.10

- Companion sites: monitor OpenCrossing (`https://crossing.openpak.org/healthz`) and add its statuspage blurb (`openpak/prds#589`).

## v0.8.9

- Companion sites: monitor OpenSmash (`https://smash.openpak.org/healthz`) and add its statuspage blurb (`openpak/prds#569`).

## v0.8.8

- Monitor the current OpenPak Community app backend and validate its health response. Retire the Fluxer discovery probe.

## v0.8.3

- `statuspage`: optional live-updating Discord status dashboard via `DISCORD_WEBHOOK_URL` (single embed edited in place on changes and heartbeat, state file persistence, 404/429 recovery, secret redaction).
- `statuspage`: populate `v.Sub` on partial outages by collecting `v.Issues` before formatting the summary line.

## v0.8.1

- Drift check: a quadlet pinned to a version tag or digest (no `# pinned:` reason) is flagged immediately, not only once behind (prds#174).

## v0.8.0

- Core: "Minecraft service" check (openpak.org/healthz/minecraft, common/minecraft, card #162).

## v0.7.9

- Core: "Terraria service" check (openpak.org/healthz/terraria, common/terraria, card #157).

## v0.7.7

- Wii U/3DS "eShop": a real ECS `GetAccountStatus` (200, `ErrorCode` 0, the request's own region echoed) instead of a junk body that expected nn-soap's HTML 500 (card #127). nn-soap v0.2.2 answers non-SOAP probes with 400, which the old check would have flagged.

## v0.7.6

- "Wii/DS game-port front": the greeting pattern has no backslashes (Gatus read them as escapes and never matched).

## v0.7.5

- Wii/DS: "Wii/DS game-port front" check expects the GPCM greeting through wfc-front (prds#149).

## v0.7.4

- Core: "Plain-HTTP front (port 80)" check sends the Wii's duplicate-Host NAS login over raw TCP and expects a 200 (http-hostfix, prds#144). Page blurbs for it and for "Wii/DS linking".

## v0.7.3

- Wii/DS: new "Wii/DS linking" check (wfc-api pairing counters through wfc-nas, prds#139 link-first).

## v0.7.2

- `dedup-check` (openpak/prds#131 phase 10b): the Mii comparison now compares bytes, not presence. nn-friends `wiiu.mii` is checked by md5 of the cached Ver3 against md5 of the core's Ver3, and the registration placeholder ("Default") counts as "no Mii". Evidence for the 8 flagged rows: all 8 cached bytes equal the placeholder nn-account serves for an account with no core Mii (the nn-friends refresh is correct, it caches what nn-account serves); the one real cached Mii matched the core's md5. A cached real Mii the core lacks is still `mii(core empty)`, a mismatch still `mii`.
- nn_account: `pnids` holds no Mii after nn-account v0.19.0 (column dropped); the check still flags a leftover column that holds a non-placeholder Mii. New store `nn_account.pending_miis` (the upload queue for a core outage): a row older than one hour is diverging (`stuck>1h`), younger rows are a transient.
- miiverse: the official Pakka account (pid 2000000000, no web_identities row by design, docs/official-account.md in nn-juxtaposition) is recognised by that exact pid and reported as `service-skipped`, not as an orphan.

## v0.7.1

- `dedup-check` (openpak/prds#131 phase 10b): three comparisons that were provably wrong are corrected, nothing loosened. (1) rewards `play_cursor` is compared with the core's GetPlayHistory figure (wall-clock span of every session plus the running one), which is what rewards reads; `online_seconds` is a narrower figure rewards never uses. Evidence: on all 215 cursors `total_seconds` equals the span sum and `counted_seconds` never exceeds it, while 18 exceeded `online_seconds`. Both `total_seconds` and `counted_seconds` must stay at or below the core figure. (2) xbox users with status `unlinked`/`deleted` are retired identities (alias freed, resolver denies them), not caches: skipped and counted as `retired-skipped`; an alias still attached to a retired xuid counts as diverging. (3) nx-baas: an unlinked BAAS user written within 7 days (the window nx-baas's own orphan cleanup keeps) is `grace`, not an orphan; older ones are orphans again.

## v0.7.0

- `dedup-check/`: `openpak-dedup-check` and its daily timer (07:45 UTC) compare the account core with every cache by md5 and report counts; fails (Pakka alert) on divergence, a rising orphan count or a new identity column (openpak/prds#131 phase 10). The CI twin is `scripts/dedup-lint.py` in openpak/.github.

## v0.6.2

- Core check `Shop catalog` (`/healthz/shop-core`, openpak/prds#124).

## v0.6.4

- Core check `Game matchmaking` (`/healthz/matchmaking`) for the new matchmaking core.

## v0.6.3

- Drift allowlist: the archived `wfc-content` package and the hardware-blocked `ps4-telemetry` and `ps5-*` packages, each with its reason.

## v0.6.1

- Switch vendor checks for Hello Kitty Island Adventure (minsc.sunblink.io) and Plants vs. Zombies (accounts.ea.com, plus the generated 42230/tcp probe); both names added to the status box's host overrides.

## v0.6.0

- `deploy-drift/`: daily deploy-drift check for both boxes (units behind their newest release, org image packages with no unit, `# pinned:` comments honoured, reason the auto-update path missed each unit), report in `~/openpak/deploy/drift-report.txt`, failure alert through `openpak-unit-failed@`.

## v0.5.0

- Family headings are the companies: Nintendo, Sony, Microsoft, then OpenPak over Shared services and Websites (`shared/networks.json`); the gap-only group is gone.

## v0.4.1

- A clearer gap before Shared services.

## v0.4.0

- Networks are ordered by family, then generation, oldest first: Nintendo (Wii / DS, Wii U / 3DS, Switch), PlayStation (PS3, PSP, PS Vita, PS4, PS5), Xbox (Original Xbox, Xbox 360, Xbox One), then Shared services and Websites, with small family headings. The order is `shared/networks.json`, which openpak.org/status and its network map copy, so all three agree. PSP, PS Vita and Xbox One have a place but appear once they have checks.

## v0.3.1

- Category titles use the UI font like every other title on the page.

## v0.3.0

- Same type as openpak.org: the M PLUS Rounded UI face is self-hosted (`/fonts/`, embedded) and the page uses the site's type scale, with a "Service status" heading and lede like the site's pages.
- The problem sentence groups by network ("Switch: eShop and Arms; Wii U / 3DS: eShop"); `/api/status` also carries `Issues` (network, name, whether it is a game server) so openpak.org can group them and use the catalogue's game names.
- One status design. The page is a drill-down: a row per console network (Switch, Wii U / 3DS, Wii / DS, Xbox 360, Original Xbox, PlayStation 3, PlayStation 4), then Shared services and Websites. Opening a network shows its categories (Services, Game servers, Third-party game servers, ...), and opening a category shows the individual checks with status, an uptime strip with a hover tooltip, uptime percentage, latency and last check. Every level shows the worst state beneath it (Operational, Partly down, Down), and a failing path opens by itself while everything else stays collapsed. Search opens the matching path; `#switch/game-servers` deep links open theirs. Real `<details>` controls: keyboard operable and working without scripting.
- `/api/status` now answers with `Networks` (rolled up, with categories and rows), `Problems` ("Switch: eShop") and `Down`; the old `Groups` field stays for the network map. openpak.org/status reads the roll-ups.
- `shared/`: the badge, banner, card and uptime-strip styles and the icon sprite, used by this page and copied byte for byte into the website (`scripts/sync-status-shared.sh` there; its tests fail on drift). Status colour is always paired with an icon and a word.

## v0.2.0

- The page and `/api/status` show every check, in thirteen groups: On the web, Companion sites, Core services, On a Switch, Switch games (NEX), Switch games (NPLN), Switch games with their own servers, On a Wii U or 3DS, On a Wii or DS, Xbox 360, PS3, PS4, original Xbox. The generated game-session-port checks are listed too (friendly names, one line each, folded unless one is down) and count in the headline; each group says "N of M working". `/api/status` carries them as `Ports`.
- 248 checks, up from 168. New: the public site's pages and APIs (sign-in, registration, titles, downloads, help, app API, network profile, redirect ceiling, CA, companion data, news feed, regions, logs viewer gate); companion sites (OpenVerse, Lite, Open Kart, SplatNet, Mario Maker, Rewards, docs); core services (registry, rewards, parental, voice, mods, Pokemon HOME / Global Link / legality, Pakka, logs pipeline, console DNS by a DNS query for an OpenPak name, the four NAT check ports, TURN); Switch (eShop, game downloads, penne, parental, BCAT, album sharing) and vendor backends (Epic, Innersloth, Among Us, Klei, Team17, Demonware, Battle.net, Stumble Guys, Fall Guys, Photon, Minecraft Dungeons, PlayFab, Unrailed); Wii U/3DS (account incl. the IP-literal port 4443, NASC, connection test, OpenVerse, SpotPass, shop, Splatfest); Wii/DS (DS and Wii login, DLS, game stats, Sake, race); Xbox 360 (connectivity test, service status, dashboard home, Live configuration, token service, profile).
- The account, saves, chat, leaderboards, achievements, title storage and database checks moved from Public to Core services.
- `gen-gatus` skips `np-matching2-recorder` (capture-only, started by hand).
- The container maps the extra third-party names to the origin (`PodmanArgs`).

## v0.1.24

- Console group: Unity sign-in and Unity lobby checks for Gang Beasts (ugs); the prober maps the two Unity names to the origin.

## v0.1.23

- Public group: Database connections check (`/healthz/db-connections`, website v0.86.3): 503 once Postgres holds 240 client connections, 80% of `max_connections=300`.

## v0.1.22

- Public group: the Accounts check reads `https://api.openpak.org/healthz/core`; `account.openpak.org` is now the Wii U/3DS console sign-in host, not the core.

## v0.1.21

- Public group: Game title storage check (`/healthz/title-storage`, the neutral title storage core behind every console's per-game player data).

## v0.1.20

- PS3 group: Trophies check (trophy discovery through np-account and np-trophy).

## v0.1.19

- Public group: Game achievements check (`/healthz/achievements`, the neutral achievements core behind PS3 trophies and later every console's achievements).

## v0.1.18

- Public group: Game leaderboards check (`/healthz/leaderboards`, the neutral leaderboards core behind every console's score server).

## v0.1.17

- Original Xbox group: Online storage, Player feedback and Auto-update referral checks (xb-stfd, xb-fbserver, xb-autoupd)

## v0.1.15

- PS3 group: online save storage (np-ubs)

## v0.1.14

- Original Xbox group: Signing keys, System messages and Messages checks (xb-xsig, xb-msgserver, xb-xmessaging)

## v0.1.13

- PS4 group with a system update checks probe (ps4-update's "nothing newer" list via dus01.ps4.update.playstation.net).

## v0.1.12

- Rankings API check matches the `games` key.

## v0.1.11

- Checks for the rankings hub (`/rankings`) and the public rankings API (`/api/v1/rankings`).

## v0.1.10

- Xbox 360 check "Online dashboard modules" (x360-som manifest).

## v0.1.9

- PS3 game update checks and message attachments: page blurbs and the status container's host entries
  (the checks themselves landed in v0.1.8)

## v0.1.8

- PS3 group: game update checks (np-update) and message attachments (np-uploader)

- Xbox 360 group: Messages check (Live service 18)

## v0.1.7

- Gateway check renamed so the page shows it

## v0.1.6

- Original Xbox group: gateway, discovery DNS, accounts, terms, friends and voice checks; generated xb-auth moved into it

## v0.1.5

- Xbox 360 group: Console DNS check (x360-dns)

## v0.1.4

- PS3 group: sign-in, profiles, friends and presence checks

## v0.1.3

- Xbox 360 group: accounts, presence and friends, profile text check, country information, certificate
  validation, revocation list and profile settings, one check per Live service

## v0.1.2

- PS3 group: leaderboards, Title User Storage and XMB feed checks

## v0.1.1

- Xbox 360 group: matchmaking, leaderboards and ranked-match arbitration checks

## Unreleased

- Go 1.26, the house version [71d1b3f]
- gatus: watch the Stardew and Wonder session ports on the origin IP [38c257f]
- housekeeping: daily org-wide cleanup keeping the newest 4 artifact runs and image versions
  [288a9c1]; artifacts older than 3 days deleted, and the job can check out this repo
  [a626ede]
- ci: housekeeping on self-hosted runners; build scratch in the workspace, not `/tmp`


## v0.1.0 — 2026-09-09

- Show the region nodes [9bd4363]
- Watch the default profile picture from off-box [5ad7a60]
- statuspage: the branded renderer, its unit, and a README that matches the box [ff3a1ae]
- Status page for the network, on a machine that is not the network [31f90ab]

