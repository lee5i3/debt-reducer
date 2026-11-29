const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const data = require('./data');

function tmp(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'debt-reducer-data-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  return dir;
}

function writeDb(db, text, { wal = true } = {}) {
  fs.mkdirSync(path.dirname(db), { recursive: true });
  fs.writeFileSync(db, text);
  if (wal) {
    fs.writeFileSync(db + '-wal', text + ' wal');
    fs.writeFileSync(db + '-shm', text + ' shm');
  }
}

test('dbPath: env wins, then the chosen folder, then the default', () => {
  assert.equal(data.dbPath({ env: '/x/my.db', config: { dataDir: '/chosen' }, defaultDir: '/def' }), '/x/my.db');
  assert.equal(data.dbPath({ env: '', config: { dataDir: '/chosen' }, defaultDir: '/def' }), path.join('/chosen', 'debt-reducer.db'));
  assert.equal(data.dbPath({ env: undefined, config: {}, defaultDir: '/def' }), path.join('/def', 'debt-reducer.db'));
});

test('config round-trips and a missing or broken file reads as empty', (t) => {
  const dir = tmp(t);
  const file = path.join(dir, 'sub', 'config.json');
  assert.deepEqual(data.loadConfig(file), {});
  data.saveConfig(file, { dataDir: '/somewhere' });
  assert.deepEqual(data.loadConfig(file), { dataDir: '/somewhere' });
  fs.writeFileSync(file, '{not json');
  assert.deepEqual(data.loadConfig(file), {});
  fs.writeFileSync(file, 'null');
  assert.deepEqual(data.loadConfig(file), {});
});

test('copyData copies the database with its -wal and -shm files', (t) => {
  const dir = tmp(t);
  const from = path.join(dir, 'a', 'debt-reducer.db');
  const to = path.join(dir, 'b', 'new', 'debt-reducer.db');
  writeDb(from, 'mine');
  const written = data.copyData(from, to);
  assert.deepEqual(written, [to, to + '-wal', to + '-shm']);
  assert.equal(fs.readFileSync(to + '-wal', 'utf8'), 'mine wal');
  assert.ok(fs.existsSync(from), 'copy leaves the original');

  const plain = path.join(dir, 'c', 'debt-reducer.db');
  writeDb(plain, 'no wal', { wal: false });
  assert.deepEqual(data.copyData(plain, path.join(dir, 'd', 'debt-reducer.db')), [path.join(dir, 'd', 'debt-reducer.db')]);
});

test('backup moves the files aside and restore puts them back', (t) => {
  const dir = tmp(t);
  const db = path.join(dir, 'debt-reducer.db');
  writeDb(db, 'theirs');
  const when = new Date(2026, 10, 22, 9, 5, 7);
  const moves = data.backup(db, when);
  assert.equal(moves.length, 3);
  assert.ok(!data.hasData(dir));
  assert.equal(fs.readFileSync(path.join(dir, 'debt-reducer.db.backup-20261122-090507'), 'utf8'), 'theirs');
  assert.ok(fs.existsSync(path.join(dir, 'debt-reducer.db.backup-20261122-090507-wal')));

  data.restore(moves);
  assert.equal(fs.readFileSync(db, 'utf8'), 'theirs');
  assert.equal(fs.readFileSync(db + '-shm', 'utf8'), 'theirs shm');
});

test('removeData deletes all three files and ignores missing ones', (t) => {
  const dir = tmp(t);
  const db = path.join(dir, 'debt-reducer.db');
  writeDb(db, 'x');
  data.removeData(db);
  assert.deepEqual(fs.readdirSync(dir), []);
  data.removeData(db); // nothing left: no error
});

test('removeAllData deletes the database and backups in both folders, nothing else', (t) => {
  const dir = tmp(t);
  const own = path.join(dir, 'userData');
  const chosen = path.join(dir, 'Dropbox');
  writeDb(path.join(own, 'debt-reducer.db'), 'old');
  writeDb(path.join(chosen, 'debt-reducer.db'), 'mine');
  data.backup(path.join(chosen, 'debt-reducer.db'), new Date(2026, 10, 22, 9, 5, 7));
  writeDb(path.join(chosen, 'debt-reducer.db'), 'mine');
  fs.writeFileSync(path.join(own, 'config.json'), '{}');
  fs.writeFileSync(path.join(chosen, 'taxes.xlsx'), 'not ours');
  fs.writeFileSync(path.join(chosen, 'debt-reducer.db.notes'), 'not ours either');
  // The copy a restore keeps goes; a backup the person saved there stays.
  fs.writeFileSync(path.join(chosen, 'debt-reducer-before-restore-2026-11-29-143102.zip'), 'zip');
  fs.writeFileSync(path.join(chosen, 'debt-reducer-backup-2026-11-29-1430.zip'), 'zip');

  const removed = data.removeAllData({ config: { dataDir: chosen }, defaultDir: own });

  assert.equal(removed.length, 10); // 3 in the app's folder, 3 + 3 backup files + 1 before-restore copy in the chosen one
  assert.deepEqual(fs.readdirSync(own), ['config.json'], 'the uninstaller removes the rest of userData');
  assert.deepEqual(fs.readdirSync(chosen).sort(), ['debt-reducer-backup-2026-11-29-1430.zip', 'debt-reducer.db.notes', 'taxes.xlsx']);
});

test('backupName matches the server\'s, with the date and time', () => {
  assert.equal(data.backupName(new Date(2026, 10, 29, 14, 30, 59)), 'debt-reducer-backup-2026-11-29-1430.zip');
  assert.equal(data.backupName(new Date(2027, 0, 5, 9, 7)), 'debt-reducer-backup-2027-01-05-0907.zip');
});

test('saveFile replaces a file whole and leaves no temp file', (t) => {
  const dir = tmp(t);
  const file = path.join(dir, 'b.zip');
  fs.writeFileSync(file, 'old');
  data.saveFile(file, Buffer.from('new'));
  assert.equal(fs.readFileSync(file, 'utf8'), 'new');
  assert.deepEqual(fs.readdirSync(dir), ['b.zip']);
  assert.throws(() => data.saveFile(path.join(dir, 'missing', 'c.zip'), 'x'));
  assert.deepEqual(fs.readdirSync(dir), ['b.zip']);
});

test('pageWith keeps the page, drops the settings popup and adds params', () => {
  assert.equal(data.pageWith('http://127.0.0.1:5000/debts?settings=1', { backed_up: 'C:\\b.zip' }), '/debts?backed_up=C%3A%5Cb.zip');
  assert.equal(data.pageWith('http://127.0.0.1:5000/reports/debts', {}), '/reports/debts');
  assert.equal(data.pageWith('http://127.0.0.1:5000/simulate?budget=900&settings=1', {}), '/simulate?budget=900');
});

test('removeAllData skips a missing folder and a chosen folder that is the default', (t) => {
  const dir = tmp(t);
  writeDb(path.join(dir, 'debt-reducer.db'), 'x');
  const removed = data.removeAllData({ config: { dataDir: path.join(dir, '.') }, defaultDir: dir });
  assert.equal(removed.length, 3, 'the same folder is only cleared once');
  assert.deepEqual(data.removeAllData({ config: { dataDir: path.join(dir, 'gone') }, defaultDir: path.join(dir, 'also-gone') }), []);
});

test('sameFile and lastChanged', (t) => {
  const dir = tmp(t);
  assert.ok(data.sameFile(path.join(dir, 'a', '..', 'x.db'), path.join(dir, 'x.db')));
  assert.ok(!data.sameFile(path.join(dir, 'x.db'), path.join(dir, 'y.db')));
  assert.equal(data.lastChanged(path.join(dir, 'missing.db')), null);
  writeDb(path.join(dir, 'x.db'), 'x', { wal: false });
  assert.ok(data.lastChanged(path.join(dir, 'x.db')) instanceof Date);
});
