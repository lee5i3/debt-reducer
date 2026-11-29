const test = require('node:test');
const assert = require('node:assert/strict');
const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const update = require('./update');

function tmp(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'debt-reducer-update-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  return dir;
}

// response is a minimal fetch Response streaming body in two chunks.
function response(body, { status = 200, json } = {}) {
  const bytes = Buffer.from(body);
  const half = Math.floor(bytes.length / 2);
  return {
    status,
    ok: status >= 200 && status < 300,
    headers: new Map([['content-length', String(bytes.length)]]),
    json: async () => json,
    body: new ReadableStream({
      start(c) {
        c.enqueue(new Uint8Array(bytes.subarray(0, half)));
        c.enqueue(new Uint8Array(bytes.subarray(half)));
        c.close();
      },
    }),
  };
}

const dl = (name) => `https://github.com/${update.REPO}/releases/download/v0.2.0/${name}`;
const asset = (name, body, extra = {}) => ({
  name,
  size: Buffer.byteLength(body),
  digest: 'sha256:' + crypto.createHash('sha256').update(body).digest('hex'),
  browser_download_url: dl(name),
  ...extra,
});

test('isNewer compares the version numbers only', () => {
  assert.ok(update.isNewer('0.2.0', '0.1.0'));
  assert.ok(update.isNewer('v1.0.0', '0.9.9'));
  assert.ok(update.isNewer('0.10.0', '0.9.0'), 'numbers, not text');
  assert.ok(!update.isNewer('0.1.0', '0.1.0'));
  assert.ok(!update.isNewer('0.1.0', '0.2.0'));
  assert.ok(!update.isNewer('0.1.0', '0.1.0-3-gabc1234'), 'a build after the tag is not older than it');
  assert.ok(update.isNewer('0.1.0', 'dev'), 'an unknown current version can update');
  assert.ok(!update.isNewer('', '0.1.0'));
});

test('installerAsset picks the setup or dmg for this computer', () => {
  const release = { assets: [
    { name: 'Debt-Reducer-0.2.0-arm64.dmg' },
    { name: 'Debt-Reducer-0.2.0-x64.dmg' },
    { name: 'Debt-Reducer-0.2.0-x86_64.AppImage' },
    { name: 'Debt-Reducer-Setup-0.2.0-x64.exe' },
    { name: 'Debt-Reducer-Setup-0.2.0-x64.exe.blockmap' },
  ] };
  assert.equal(update.installerAsset(release, 'win32', 'x64').name, 'Debt-Reducer-Setup-0.2.0-x64.exe');
  assert.equal(update.installerAsset(release, 'win32', 'arm64').name, 'Debt-Reducer-Setup-0.2.0-x64.exe', 'x64 runs on Windows on Arm');
  assert.equal(update.installerAsset(release, 'darwin', 'arm64').name, 'Debt-Reducer-0.2.0-arm64.dmg');
  assert.equal(update.installerAsset(release, 'darwin', 'x64').name, 'Debt-Reducer-0.2.0-x64.dmg');
  assert.equal(update.installerAsset(release, 'linux', 'x64'), null);
  assert.equal(update.installerAsset({ assets: [] }, 'win32', 'x64'), null);
});

test('latestRelease reads the tag, page and files; no releases is null', async () => {
  let asked;
  const fetchFn = async (url) => {
    asked = url;
    return response('', { json: { tag_name: 'v0.2.0', html_url: `https://github.com/${update.REPO}/releases/tag/v0.2.0`, assets: [{ name: 'a' }] } });
  };
  const r = await update.latestRelease(fetchFn);
  assert.equal(asked, update.LATEST_URL);
  assert.deepEqual(r, { version: '0.2.0', url: `https://github.com/${update.REPO}/releases/tag/v0.2.0`, assets: [{ name: 'a' }] });

  const odd = await update.latestRelease(async () => response('', { json: { tag_name: 'v1.0.0', html_url: 'https://evil.example/x' } }));
  assert.equal(odd.url, update.RELEASES_PAGE, 'only this repository\'s pages are opened');

  assert.equal(await update.latestRelease(async () => response('', { status: 404 })), null);
  await assert.rejects(update.latestRelease(async () => response('', { status: 403 })), /403/);
});

test('download saves the file after checking its size and checksum', async (t) => {
  const dir = tmp(t);
  const body = 'installer bytes';
  const a = asset('Debt-Reducer-Setup-0.2.0-x64.exe', body);
  const seen = [];
  const file = await update.download(async () => response(body), a, dir, (p) => seen.push(p));
  assert.equal(file, path.join(dir, a.name));
  assert.equal(fs.readFileSync(file, 'utf8'), body);
  assert.equal(seen.at(-1), 1);
  assert.deepEqual(fs.readdirSync(dir), [a.name]);
});

test('download refuses a damaged, short or foreign file and leaves nothing behind', async (t) => {
  const dir = tmp(t);
  const a = asset('Debt-Reducer-Setup-0.2.0-x64.exe', 'the real bytes');

  await assert.rejects(update.download(async () => response('fake bytes!!!!'), a, dir), /checksum/);
  await assert.rejects(update.download(async () => response('short'), a, dir), /incomplete/);
  await assert.rejects(update.download(async () => response('x', { status: 500 }), a, dir), /500/);
  await assert.rejects(
    update.download(async () => response('x'), { ...a, browser_download_url: 'https://evil.example/setup.exe' }, dir),
    /unexpected download address/,
  );
  await assert.rejects(
    update.download(async () => response('x'), { ...a, name: '..\\..\\evil.exe' }, dir),
    /unexpected file name/,
  );
  assert.deepEqual(fs.readdirSync(dir), []);
});

test('startupCheckOn is on unless turned off', () => {
  assert.equal(update.startupCheckOn({}), true);
  assert.equal(update.startupCheckOn(undefined), true);
  assert.equal(update.startupCheckOn({ dataDir: '/x' }), true);
  assert.equal(update.startupCheckOn({ checkUpdates: true }), true);
  assert.equal(update.startupCheckOn({ checkUpdates: false }), false);
});
