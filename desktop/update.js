// Help > Check for Updates: find the latest release on GitHub, pick the
// installer for this computer and download it. No Electron here (fetch is
// passed in) so it can be tested with `node --test`.
const crypto = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');

const REPO = 'lee5i3/debt-reducer';
// The release marked Latest; drafts and pre-releases never show up here.
const LATEST_URL = `https://api.github.com/repos/${REPO}/releases/latest`;
const RELEASES_PAGE = `https://github.com/${REPO}/releases/latest`;

// parseVersion reads "1.2.3" (or "v1.2.3", "1.2.3-dev") as [1, 2, 3], or
// null. Only the numbers count: a build like 0.1.0-3-gabc1234 (made from
// commits after the v0.1.0 tag) is treated as 0.1.0.
function parseVersion(v) {
  const m = /^v?(\d+)\.(\d+)\.(\d+)/.exec(String(v || '').trim());
  return m ? m.slice(1, 4).map(Number) : null;
}

// isNewer reports whether version latest is newer than current.
function isNewer(latest, current) {
  const a = parseVersion(latest);
  const b = parseVersion(current);
  if (!a) return false;
  if (!b) return true;
  for (let i = 0; i < 3; i++) {
    if (a[i] !== b[i]) return a[i] > b[i];
  }
  return false;
}

// installerAsset picks the release file this computer installs from, or
// null when there's none (Linux: the AppImage is replaced by hand).
//   Windows: Debt-Reducer-Setup-<version>-<arch>.exe (x64 also runs on arm64)
//   macOS:   Debt-Reducer-<version>-<arch>.dmg (x64 also runs on Apple Silicon)
function installerAsset(release, platform, arch) {
  const assets = release.assets || [];
  const find = (test) => assets.find((a) => test(a.name));
  const archs = arch === 'x64' ? ['x64'] : [arch, 'x64'];
  for (const a of archs) {
    const hit = platform === 'win32'
      ? find((n) => n.startsWith('Debt-Reducer-Setup-') && n.endsWith(`-${a}.exe`))
      : platform === 'darwin'
        ? find((n) => n.endsWith(`-${a}.dmg`))
        : null;
    if (hit) return hit;
  }
  return null;
}

// latestRelease returns { version, url, assets } for the Latest release, or
// null if there are no releases yet.
async function latestRelease(fetchFn) {
  const res = await fetchFn(LATEST_URL, {
    headers: { Accept: 'application/vnd.github+json', 'X-GitHub-Api-Version': '2022-11-28' },
  });
  if (res.status === 404) return null;
  if (!res.ok) throw new Error(`GitHub answered ${res.status}`);
  const r = await res.json();
  return {
    version: String(r.tag_name || '').replace(/^v/, ''),
    url: safeReleaseURL(r.html_url),
    assets: Array.isArray(r.assets) ? r.assets : [],
  };
}

// Only links to this repository's releases are opened in the browser.
function safeReleaseURL(u) {
  return typeof u === 'string' && u.startsWith(`https://github.com/${REPO}/releases/`) ? u : RELEASES_PAGE;
}

// The installer must come from this repository's release downloads.
function checkDownloadURL(u) {
  const url = new URL(u);
  if (url.protocol !== 'https:' || url.hostname !== 'github.com' || !url.pathname.startsWith(`/${REPO}/releases/download/`)) {
    throw new Error(`unexpected download address ${u}`);
  }
}

// download saves an asset into dir, reporting progress (0..1) as it goes,
// and checks its size and SHA-256 (GitHub lists it as "sha256:<hex>") before
// returning the file's path. A half-finished file never keeps the real name.
async function download(fetchFn, asset, dir, onProgress = () => {}) {
  checkDownloadURL(asset.browser_download_url);
  // A plain file name only: nothing that could point outside dir.
  const name = String(asset.name || '');
  if (!/^[\w-][\w.-]*$/.test(name)) throw new Error(`unexpected file name ${asset.name}`);

  fs.mkdirSync(dir, { recursive: true });
  const file = path.join(dir, name);
  const part = file + '.part';
  const res = await fetchFn(asset.browser_download_url);
  if (!res.ok || !res.body) throw new Error(`download failed (${res.status})`);

  const total = asset.size || Number(res.headers.get('content-length')) || 0;
  const hash = crypto.createHash('sha256');
  const fd = fs.openSync(part, 'w');
  let got = 0;
  try {
    const reader = res.body.getReader();
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      fs.writeSync(fd, value);
      hash.update(value);
      got += value.length;
      if (total) onProgress(Math.min(got / total, 1));
    }
  } catch (err) {
    fs.closeSync(fd);
    fs.rmSync(part, { force: true });
    throw err;
  }
  fs.closeSync(fd);

  const fail = (why) => {
    fs.rmSync(part, { force: true });
    throw new Error(why);
  };
  if (asset.size && got !== asset.size) fail(`download was incomplete (${got} of ${asset.size} bytes)`);
  const want = /^sha256:([0-9a-f]{64})$/i.exec(asset.digest || '');
  if (want && hash.digest('hex') !== want[1].toLowerCase()) fail('download is damaged (checksum mismatch)');

  fs.rmSync(file, { force: true });
  fs.renameSync(part, file);
  return file;
}

// startupCheckOn reads Settings > Updates from config.json: on unless it was
// turned off.
function startupCheckOn(config) {
  return !config || config.checkUpdates !== false;
}

module.exports = {
  REPO, LATEST_URL, RELEASES_PAGE,
  parseVersion, isNewer, installerAsset, latestRelease, download, startupCheckOn,
};
