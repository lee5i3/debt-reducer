// Where the desktop app keeps its database, and moving it to another folder.
// No Electron here so it can be tested with `node --test`.
const fs = require('node:fs');
const path = require('node:path');

const DB_NAME = 'debt-reducer.db';
// SQLite in WAL mode keeps recent changes in -wal (and an index in -shm), so
// the three files always move together.
const PARTS = ['', '-wal', '-shm'];

const dbIn = (dir) => path.join(dir, DB_NAME);
const hasData = (dir) => fs.existsSync(dbIn(dir));
const sameFile = (a, b) => path.resolve(a) === path.resolve(b);

// The chosen folder is kept in config.json next to Electron's other files,
// since the database can't hold its own location.
function loadConfig(file) {
  try {
    const c = JSON.parse(fs.readFileSync(file, 'utf8'));
    return c && typeof c === 'object' ? c : {};
  } catch {
    return {};
  }
}

function saveConfig(file, config) {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  const tmp = file + '.tmp';
  fs.writeFileSync(tmp, JSON.stringify(config, null, 2));
  fs.renameSync(tmp, file);
}

// dbPath is the database to use: DEBT_REDUCER_DB, else the chosen folder,
// else the app's own data folder.
function dbPath({ env, config, defaultDir }) {
  if (env) return env;
  if (config.dataDir) return dbIn(config.dataDir);
  return dbIn(defaultDir);
}

function stamp(d) {
  const p = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}${p(d.getMonth() + 1)}${p(d.getDate())}-${p(d.getHours())}${p(d.getMinutes())}${p(d.getSeconds())}`;
}

// backup renames a database's files to <name>.backup-<time>, returning the
// renames so they can be undone.
function backup(db, when = new Date()) {
  const moves = [];
  for (const part of PARTS) {
    const from = db + part;
    if (!fs.existsSync(from)) continue;
    const to = `${db}.backup-${stamp(when)}${part}`;
    fs.renameSync(from, to);
    moves.push([from, to]);
  }
  return moves;
}

function restore(moves) {
  for (const [from, to] of [...moves].reverse()) fs.renameSync(to, from);
}

// copyData copies a database's files from one path to another and returns
// the files it wrote.
function copyData(from, to) {
  fs.mkdirSync(path.dirname(to), { recursive: true });
  const written = [];
  for (const part of PARTS) {
    if (!fs.existsSync(from + part)) continue;
    fs.copyFileSync(from + part, to + part);
    written.push(to + part);
  }
  return written;
}

function removeData(db) {
  for (const part of PARTS) fs.rmSync(db + part, { force: true });
}

// removeAllData deletes the database and its backups (debt-reducer.db,
// -wal, -shm and .backup-* files) from the app's own folder and from the
// folder chosen under Settings > Data. A chosen folder is the user's own
// (Dropbox, say), so only Debt Reducer's files go, never the folder or
// anything else in it. It returns the files it removed. The Windows
// uninstaller uses it (through --remove-data) when asked to delete data.
function removeAllData({ config, defaultDir }) {
  const dirs = [defaultDir];
  if (config.dataDir && !sameFile(config.dataDir, defaultDir)) dirs.push(config.dataDir);
  const ours = (name) => PARTS.some((part) => name === DB_NAME + part) || name.startsWith(`${DB_NAME}.backup-`)
    || (name.startsWith(BEFORE_RESTORE) && name.endsWith('.zip'));
  const removed = [];
  for (const dir of dirs) {
    let names;
    try {
      names = fs.readdirSync(dir);
    } catch {
      continue; // folder gone (unplugged drive, deleted): nothing to remove
    }
    for (const name of names.filter(ours)) {
      const file = path.join(dir, name);
      fs.rmSync(file, { force: true });
      removed.push(file);
    }
  }
  return removed;
}

// A restore first saves the data it replaces in the data folder as
// debt-reducer-before-restore-<time>.zip (the Go server writes it).
const BEFORE_RESTORE = 'debt-reducer-before-restore-';

// backupName is the suggested name for a backup made at d, the same one the
// server uses for a browser download: debt-reducer-backup-2026-11-29-1430.zip.
function backupName(d = new Date()) {
  const p = (n) => String(n).padStart(2, '0');
  return `debt-reducer-backup-${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}-${p(d.getHours())}${p(d.getMinutes())}.zip`;
}

// saveFile writes data to file through a temp file next to it, so a failed
// save never leaves a half-written backup (or a broken older one) behind.
function saveFile(file, data) {
  const tmp = `${file}.${process.pid}.tmp`;
  try {
    fs.writeFileSync(tmp, data);
    fs.renameSync(tmp, file);
  } catch (err) {
    fs.rmSync(tmp, { force: true });
    throw err;
  }
}

// pageWith is the app page at url (path and query only, without the
// settings popup) with params added: where the app goes after a backup or
// restore so the message shows over the page you were on.
function pageWith(url, params) {
  const u = new URL(url);
  u.searchParams.delete('settings');
  for (const [k, v] of Object.entries(params)) u.searchParams.set(k, v);
  return u.pathname + u.search;
}

function lastChanged(db) {
  try {
    return fs.statSync(db).mtime;
  } catch {
    return null;
  }
}

module.exports = {
  DB_NAME, dbIn, hasData, sameFile, loadConfig, saveConfig, dbPath,
  backup, restore, copyData, removeData, removeAllData, lastChanged,
  backupName, saveFile, pageWith,
};
