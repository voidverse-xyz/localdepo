# LocalDepo V3

A self-hosted service dashboard for phones and desktops. Vue and TypeScript
keep the forms, grid and server responses typed. CSS Grid and native controls
handle layout, focus and touch input. The Go server embeds the compiled UI,
serves uploads, and handles access, LAN discovery and atomic JSON writes.
One non-root container runs the app. No external database or CDN is required.

## Start on Linux

From the repository root, with Docker and Docker Compose installed:

```sh
cd v3
cp .env.example .env
# Edit .env to choose your access settings before starting.
docker compose up -d --build
```

Open `http://<server-address>:3003`. V3 uses the Compose project `localdepo-v3`
and a separate named volume by default. To stop it and retain data, run
`docker compose stop` from this directory.

**An unset or empty `ADMIN_PASSWORD` lets anyone who can reach LocalDepo
edit the dashboard, upload images and start discovery.** To require login,
choose a unique `ADMIN_PASSWORD` and a random `SESSION_SECRET` of at least
32 bytes. Generate the secret with `openssl rand -hex 32`. A whitespace-only
or `changeme` password, or a missing, short or example secret with a password,
blocks editing. Viewing and reading uploaded images are public to users who
can reach the app. Use a trusted LAN or an authenticated HTTPS reverse proxy.
Set `COOKIE_SECURE=true` behind HTTPS. Recreate the container after editing
the environment with `docker compose up -d`.

Compose uses Linux host networking. `PORT` defaults to 3003 and `BIND_ADDR`
defaults to all interfaces. Set `SCAN_CIDR` to a local IPv4 subnet if automatic
selection picks the wrong interface. Discovery checks up to 1,024 addresses
for Jellyfin, Plex, Sonarr, Radarr, Prowlarr and qBittorrent. Scans end after
40 seconds and report partial results if capped.

## Use the dashboard

- Hover over, click or tap the small tab midway down the left edge. With a
  keyboard, press **Tab** then **Enter** to open the controls. Press **Escape**
  or tap outside to close them.
- **Grid view** shows just the pinned services. **List view** includes all
  visible services. Choose **Search services** or press **/** to search by
  name or address, including unpinned services.
- **Edit dashboard** opens the editor. Add links manually or use **Scan
  network**. Use the pin button to add or remove tiles. New manual services
  start pinned. Choose **Grid view** or **List view** here to save the default.
- In the editor, select a tile or list entry to edit its details. Choose **Done**
  to return to the dashboard and open services. Use the arrows to reorder by
  touch or keyboard, or drag the dotted grip on desktop to move or swap tiles.
- For a quick resize in **Edit dashboard**, drag a tile’s bottom-right corner
  and release to save. Press **Escape** to cancel a drag.
- Choose **Arrange tiles** from the left-edge menu or the editor to work on
  the full grid. Selecting a tile’s corner opens the same page with that tile
  selected. Drag any tile to move it, or drag its corner to resize. Nearby
  tiles move down to make room. Phones follow the grid’s reading order.
- The 40-column editor divides each original cell into four steps across
  and four down. Existing tiles keep their proportions. The width, height,
  column and row controls each move one fine step per click. On a focused
  tile, arrow keys move it and **Shift + arrow keys** resize it. **Undo** and
  **Redo** work across tiles. **Save** applies the whole draft at once.
  **Cancel** returns without saving. If another device changed the dashboard,
  reload the latest layout before saving again.
- **Customize** opens the theme, background, image, overlay and motion settings
  with a live preview. **Save** applies your changes and returns to the page
  you came from. **Cancel** discards the preview. Icons and backgrounds support
  PNG, JPEG, WebP, GIF and AVIF up to 8 MiB.
- Under **Customize → Motion & overlay**, choose **Stars** for forward flight,
  **Snow** for drifting flakes or **Rain** for showers. Adjust the star trails
  and nebula brightness, or change the wind for rain and snow. Density and
  speed apply to every effect. **Show effect** toggles motion. Reduced-motion
  preferences and zero speed give a still background.
- **Sign out** clears a protected session.

## Upgrade alongside 0.1.1

1. Take a consistent backup of the old `/data` volume. Copy `config.json` and
   the entire `uploads/` directory together into a new directory. Keep the
   original volume for rollback.
2. Set `LOCALDEPO_DATA` in V3's `.env` to the absolute path of the **copy**.
   Give container UID/GID 1001 read and write access to that copy, accounting
   for any rootless ID mapping. Use one application per writable directory.
3. Carry over the old authentication variables to retain protected access and
   valid signed sessions. Confirm the port is free, then start V3 as above.
4. Verify the service links, grid, appearance and uploaded images. Run
   `docker compose restart app` and check them again. Keep the old instance
   available until you are ready to switch. Subsequent changes to the copies
   are independent.

V3 reads the 0.1.1 version 1 storage format. It keeps the original ten-column
units on disk and saves fine adjustments as quarter units. Use your original
backup for older releases that require whole numbers. For overlapping legacy tiles, V3 shows a flowing grid so every service
is reachable. The web API is specific to V3.

## Tests

The production build runs the UI unit tests, TypeScript checks, Go vet and Go
tests. Run the full suite from this directory with Python 3 and Docker:

```sh
docker compose build
docker pull voidversexyz/localdepo:0.1.1
python3 test/integration.py --legacy voidversexyz/localdepo:0.1.1 --browser
```

This uses disposable data and a local discovery fixture. It seeds a real 0.1.1
instance, copies its data, verifies the upgrade and restart, and exercises the
production image with Firefox, Chromium and mobile WebKit in Playwright.
Omit `--browser` to run just the API and upgrade checks. For focused tests, run
`go test ./...` in `server/` with Go 1.26, or `npm ci` and `npm test` in `ui/`
with Node.js 24 on a local filesystem.
