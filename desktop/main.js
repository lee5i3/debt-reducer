// Debt Reducer desktop shell. It starts the Go server as a hidden helper on
// a free local port and shows its pages in a window, so the desktop app looks
// and works exactly like the web app. The database lives in the folder chosen
// under Settings > Data (default: the app's data folder) unless
// DEBT_REDUCER_DB says otherwise.
const { app, BrowserWindow, dialog, ipcMain, net, shell } = require('electron');
const { spawn } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const data = require('./data');
const update = require('./update');
const { buildMenu, refreshMenu } = require('./menu');

const exe = process.platform === 'win32' ? 'debt-reducer.exe' : 'debt-reducer';

// A development run (`make desktop`) keeps its config, log, window size and
// default database in the repo's data/desktop/, apart from an installed copy.
// This also gives it its own single-instance lock, so both can run at once.
// It has to be set before anything reads userData.
if (!app.isPackaged) {
  app.setPath('userData', path.join(__dirname, '..', 'data', 'desktop'));
}

// serverPath is the bundled server when packaged, else bin/ from `make build`.
function serverPath() {
  if (app.isPackaged) return path.join(process.resourcesPath, 'server', exe);
  return path.join(__dirname, '..', 'bin', exe);
}

const configFile = () => path.join(app.getPath('userData'), 'config.json');
const logFile = () => path.join(app.getPath('userData'), 'debt-reducer.log');

function currentDb() {
  return data.dbPath({
    env: process.env.DEBT_REDUCER_DB,
    config: data.loadConfig(configFile()),
    defaultDir: app.getPath('userData'),
  });
}

let server = null;
let base = null; // the running server's URL; it changes when the server restarts
let win = null;
let quitting = false;

// startServer runs the Go server on port 0 with the given database and
// resolves with its base URL, read from the server's "listening" log line.
function startServer(db) {
  fs.mkdirSync(app.getPath('userData'), { recursive: true });
  const log = fs.createWriteStream(logFile(), { flags: 'a' });

  return new Promise((resolve, reject) => {
    const child = spawn(serverPath(), ['-addr', '127.0.0.1:0', '-db', db, '-exit-with-stdin'], {
      stdio: ['pipe', 'pipe', 'pipe'],
      windowsHide: true,
    });
    server = child;
    let found = false;
    let buffered = '';
    child.stdout.on('data', (chunk) => {
      log.write(chunk);
      if (found) return;
      buffered += chunk.toString();
      const m = buffered.match(/msg=listening addr=(\S+)/);
      if (m) {
        found = true;
        resolve(`http://${m[1]}`);
      }
    });
    child.stderr.on('data', (chunk) => log.write(chunk));
    child.on('error', reject);
    child.on('exit', (code) => {
      if (server === child) server = null;
      if (!found) {
        reject(new Error(`the server stopped before it started (exit ${code}); see ${log.path}`));
      } else if (!quitting && !child.stopping) {
        dialog.showErrorBox('Debt Reducer stopped', `The app's server stopped unexpectedly (exit ${code}).\nSee ${log.path}`);
        app.quit();
      }
    });
  });
}

// stopServer asks the server to shut down (it stops when stdin closes) and
// resolves once it has exited, so its database files are closed.
function stopServer() {
  const s = server;
  if (!s) return Promise.resolve();
  s.stopping = true;
  return new Promise((resolve) => {
    s.once('exit', resolve);
    s.stdin.end();
    setTimeout(() => s.exitCode === null && s.kill(), 5000).unref();
  });
}

// Window size and position are remembered between launches.
const boundsFile = () => path.join(app.getPath('userData'), 'window.json');
function loadBounds() {
  try {
    return JSON.parse(fs.readFileSync(boundsFile(), 'utf8'));
  } catch {
    return { width: 1280, height: 860 };
  }
}
function saveBounds(w) {
  try {
    fs.writeFileSync(boundsFile(), JSON.stringify({ ...w.getNormalBounds(), maximized: w.isMaximized() }));
  } catch {
    // not worth failing over
  }
}

const inside = (url) => url === base || url.startsWith(base + '/');

function createWindow() {
  const bounds = loadBounds();
  const w = new BrowserWindow({
    ...bounds,
    minWidth: 900,
    minHeight: 600,
    title: 'Debt Reducer',
    // The window/taskbar icon on Linux and Windows (macOS uses the app bundle's).
    icon: path.join(__dirname, 'build', 'icon.png'),
    backgroundColor: '#0f1318', // --bg, so there's no white flash
    show: false,
    webPreferences: {
      contextIsolation: true,
      nodeIntegration: false,
      sandbox: true,
      preload: path.join(__dirname, 'preload.js'),
    },
  });
  if (bounds.maximized) w.maximize();
  w.once('ready-to-show', () => w.show());
  w.on('close', () => saveBounds(w));

  // Links that leave the app open in the system browser.
  w.webContents.setWindowOpenHandler(({ url }) => {
    if (!inside(url)) shell.openExternal(url);
    return { action: 'deny' };
  });
  w.webContents.on('will-navigate', (e, url) => {
    if (!inside(url)) {
      e.preventDefault();
      shell.openExternal(url);
    }
  });

  w.webContents.on('did-navigate', () => refreshMenu(base));

  w.loadURL(base + '/');
  return w;
}

function openDataFolder() {
  return shell.openPath(path.dirname(currentDb())).then((err) => (err ? { error: err } : {}));
}

// changeDataFolder asks for a folder and moves the database there: the
// server stops (closing the files), they're copied over, the server starts on
// the new copy and only then are the old files removed. If the folder already
// has data, the person picks between using it and replacing it (the old file
// is kept as a backup).
async function changeDataFolder() {
  if (process.env.DEBT_REDUCER_DB) {
    return { error: 'The data location is set by DEBT_REDUCER_DB, so it can\'t be changed here.' };
  }
  const from = currentDb();
  const picked = await dialog.showOpenDialog(win, {
    title: 'Choose a folder for your data',
    defaultPath: path.dirname(from),
    buttonLabel: 'Use this folder',
    properties: ['openDirectory', 'createDirectory'],
  });
  if (picked.canceled || picked.filePaths.length === 0) return {};
  const dir = picked.filePaths[0];
  const to = data.dbIn(dir);
  if (data.sameFile(from, to)) return {};

  try {
    fs.accessSync(dir, fs.constants.W_OK);
  } catch {
    return { error: `${dir} can't be written to. Pick another folder.` };
  }

  let mode = 'move';
  if (data.hasData(dir)) {
    const changed = data.lastChanged(to);
    const { response } = await dialog.showMessageBox(win, {
      type: 'question',
      title: 'Debt Reducer',
      message: 'That folder already has Debt Reducer data',
      detail: `${dir} has its own debts and plan${changed ? `, last changed ${changed.toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' })}` : ''}.\n\n`
        + 'Use the data that\'s there, or replace it with the data you have now. Replacing keeps a backup of the old file next to it.',
      buttons: ['Use the data there', 'Replace with my data', 'Cancel'],
      defaultId: 0,
      cancelId: 2,
      noLink: true,
    });
    if (response === 2) return {};
    mode = response === 0 ? 'use' : 'replace';
  }

  const page = new URL(win.webContents.getURL() || base + '/');
  await stopServer();
  let backups = [];
  let written = [];
  try {
    if (mode === 'replace') backups = data.backup(to);
    if (mode !== 'use') written = data.copyData(from, to);
    base = await startServer(to);
  } catch (err) {
    // Put everything back and carry on with the old data.
    for (const f of written) fs.rmSync(f, { force: true });
    data.restore(backups);
    base = await startServer(from);
    win.loadURL(base + page.pathname + page.search);
    return { error: `Your data couldn't be moved to ${dir}: ${err.message}` };
  }

  data.saveConfig(configFile(), { ...data.loadConfig(configFile()), dataDir: dir });
  if (mode !== 'use') data.removeData(from);
  win.loadURL(base + page.pathname + page.search);
  return {};
}

// Backups (File > Back Up Data... and Restore from Backup..., and the same
// buttons under Settings > Data). The server makes and reads the .zip; this
// side only picks the file with the system dialogs. The folder used last is
// remembered in config.json (Documents the first time).
let lastBackup = null; // the file saved last, for "Show in folder"

function backupFolder() {
  const dir = data.loadConfig(configFile()).backupDir;
  return dir && fs.existsSync(dir) ? dir : app.getPath('documents');
}

function rememberBackupFolder(file) {
  data.saveConfig(configFile(), { ...data.loadConfig(configFile()), backupDir: path.dirname(file) });
}

const currentPage = () => win?.webContents.getURL() || base + '/';

async function backupData() {
  if (!win) return {};
  const picked = await dialog.showSaveDialog(win, {
    title: 'Back up Debt Reducer data',
    defaultPath: path.join(backupFolder(), data.backupName()),
    buttonLabel: 'Save',
    filters: [{ name: 'Debt Reducer backup', extensions: ['zip'] }],
    properties: ['createDirectory', 'showOverwriteConfirmation'],
  });
  if (picked.canceled || !picked.filePath) return {};
  const file = picked.filePath;
  try {
    const res = await fetch(base + '/backup');
    if (!res.ok) throw new Error(`the app couldn't make the backup (HTTP ${res.status})`);
    data.saveFile(file, Buffer.from(await res.arrayBuffer()));
  } catch (err) {
    await messageBox({ type: 'error', title: 'Debt Reducer', message: 'Your data couldn\'t be backed up', detail: `${file}\n\n${err.message}` });
    return {};
  }
  lastBackup = file;
  rememberBackupFolder(file);
  win.loadURL(base + data.pageWith(currentPage(), { backed_up: file }));
  return {};
}

// restoreData uploads the chosen backup; the server checks it and the page
// it sends back has the restore popup (or says why it can't be restored).
// Nothing changes until Restore is pressed there.
async function restoreData() {
  if (!win) return {};
  const picked = await dialog.showOpenDialog(win, {
    title: 'Restore from backup',
    defaultPath: backupFolder(),
    buttonLabel: 'Open',
    filters: [{ name: 'Debt Reducer backup', extensions: ['zip'] }],
    properties: ['openFile'],
  });
  if (picked.canceled || picked.filePaths.length === 0) return {};
  const file = picked.filePaths[0];
  try {
    const form = new FormData();
    form.set('back', data.pageWith(currentPage(), {}));
    form.set('file', new Blob([fs.readFileSync(file)], { type: 'application/zip' }), path.basename(file));
    // fetch follows the redirect; its final URL is the page to show.
    const res = await fetch(base + '/restore', { method: 'POST', body: form });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    rememberBackupFolder(file);
    win.loadURL(res.url);
  } catch (err) {
    await messageBox({ type: 'error', title: 'Debt Reducer', message: 'That backup couldn\'t be opened', detail: `${file}\n\n${err.message}` });
  }
  return {};
}

function showBackup() {
  if (lastBackup && fs.existsSync(lastBackup)) shell.showItemInFolder(lastBackup);
  return {};
}

// messageBox shows a dialog over the window when there is one.
const messageBox = (opts) => (win ? dialog.showMessageBox(win, opts) : dialog.showMessageBox(opts));

const megabytes = (bytes) => `${Math.round(bytes / 1024 / 1024)} MB`;

let updating = false; // a check or download is under way

// Settings > Updates: "Check for updates when the app starts" (on unless
// turned off). It's kept in config.json, not the database: it belongs to
// this install of the app, not to the data.
const startupCheckOn = () => update.startupCheckOn(data.loadConfig(configFile()));
function setStartupCheck(on) {
  data.saveConfig(configFile(), { ...data.loadConfig(configFile()), checkUpdates: Boolean(on) });
  return { on: Boolean(on) };
}

// checkOnStartup looks for a newer version a few seconds after the window
// opens and says nothing unless there is one (no "up to date", no error when
// offline).
function checkOnStartup() {
  if (!startupCheckOn()) return;
  setTimeout(() => {
    if (!updating) checkForUpdates({ quiet: true });
  }, 5000);
}

// checkForUpdates (Help > Check for Updates) asks GitHub for the Latest
// release. If it's newer, it offers to download the installer into the temp
// folder and open it. With quiet (the check at startup) it only speaks up
// when there's a newer version:
//   Windows: the setup runs. When it gets to installing it finds Debt
//            Reducer running, says so and offers to close it (OK), then
//            removes the old version and installs the new one, keeping data.
//   macOS:   the .dmg opens; the person drags the app into Applications.
//   Linux:   there's no installer to run, so the release page opens.
async function checkForUpdates({ quiet = false } = {}) {
  if (updating) {
    if (quiet) return;
    await messageBox({ type: 'info', title: 'Debt Reducer', message: 'Already checking for updates', detail: 'The download shows on the taskbar icon.' });
    return;
  }
  updating = true;
  try {
    await runUpdate(quiet);
  } finally {
    updating = false;
    win?.setProgressBar(-1);
  }
}

async function runUpdate(quiet) {
  const current = app.getVersion();
  let release;
  try {
    release = await update.latestRelease(net.fetch);
  } catch (err) {
    if (quiet) return;
    await messageBox({
      type: 'error',
      title: 'Debt Reducer',
      message: 'Couldn\'t check for updates',
      detail: `Check your internet connection and try again.\n\n${err.message}`,
    });
    return;
  }

  if (!release || !update.isNewer(release.version, current)) {
    if (quiet) return;
    await messageBox({
      type: 'info',
      title: 'Debt Reducer',
      message: 'You\'re up to date',
      detail: `Debt Reducer ${current} is the latest version.`,
    });
    return;
  }

  const asset = update.installerAsset(release, process.platform, process.arch);
  const how = !asset
    ? 'Download it from the release page.'
    : process.platform === 'win32'
      ? `The installer (${megabytes(asset.size)}) downloads and starts. It closes Debt Reducer before it updates. Your debts and plan are kept.`
      : `The new version (${megabytes(asset.size)}) downloads and opens. Drag Debt Reducer into Applications to replace this one. Your debts and plan are kept.`;
  const { response } = await messageBox({
    type: 'info',
    title: 'Debt Reducer',
    message: `Debt Reducer ${release.version} is available`,
    detail: `You have ${current}.\n\n${how}${quiet ? '\n\nTo stop checking when the app starts, turn it off in Settings > Updates.' : ''}`,
    buttons: [asset ? 'Download and Install' : 'Open Release Page', 'What\'s New', 'Later'],
    defaultId: 0,
    cancelId: 2,
    noLink: true,
  });
  if (response === 1 || (response === 0 && !asset)) {
    shell.openExternal(release.url);
    return;
  }
  if (response !== 0) return;

  // A folder of its own in temp, emptied first so old downloads don't pile up.
  const dir = path.join(os.tmpdir(), 'debt-reducer-update');
  fs.rmSync(dir, { recursive: true, force: true });
  let file;
  try {
    file = await update.download(net.fetch, asset, dir, (p) => win?.setProgressBar(p));
  } catch (err) {
    await messageBox({
      type: 'error',
      title: 'Debt Reducer',
      message: 'The update couldn\'t be downloaded',
      detail: `Try again later, or download it from the release page.\n\n${err.message}`,
    });
    return;
  }
  win?.setProgressBar(-1);

  // openPath starts the setup (or mounts the .dmg) as its own process, so it
  // keeps running when the installer closes this app.
  const err = await shell.openPath(file);
  if (err) {
    await messageBox({
      type: 'error',
      title: 'Debt Reducer',
      message: 'The installer couldn\'t be started',
      detail: `It was downloaded to ${file}. Open it from there.\n\n${err}`,
    });
  }
}

// Only the app's own pages may use the desktop actions.
function fromApp(e) {
  return inside(e.senderFrame?.url || '');
}

// The Windows uninstaller runs `Debt Reducer.exe --remove-data` when the user
// chooses to delete their data (desktop/build/installer.nsh). Only the app
// knows where Settings > Data put the database, so it removes the database
// there and exits without a window; the uninstaller then deletes userData.
// It runs before the single-instance lock: the uninstaller has already
// closed the app.
const removingData = process.argv.includes('--remove-data');

if (removingData) {
  let code = 0;
  try {
    const removed = data.removeAllData({ config: data.loadConfig(configFile()), defaultDir: app.getPath('userData') });
    console.log(`removed ${removed.length} file(s)`);
  } catch (err) {
    console.error(err);
    code = 1;
  }
  app.exit(code);
} else if (!app.requestSingleInstanceLock()) {
  app.quit();
} else {
  app.on('second-instance', () => {
    if (!win) return;
    if (win.isMinimized()) win.restore();
    win.focus();
  });

  ipcMain.handle('data:choose', (e) => (fromApp(e) ? changeDataFolder() : { error: 'not allowed' }));
  ipcMain.handle('data:open', (e) => (fromApp(e) ? openDataFolder() : { error: 'not allowed' }));
  ipcMain.handle('data:backup', (e) => (fromApp(e) ? backupData() : { error: 'not allowed' }));
  ipcMain.handle('data:restore', (e) => (fromApp(e) ? restoreData() : { error: 'not allowed' }));
  ipcMain.handle('data:show-backup', (e) => (fromApp(e) ? showBackup() : { error: 'not allowed' }));
  ipcMain.handle('updates:get', (e) => (fromApp(e) ? { on: startupCheckOn() } : { error: 'not allowed' }));
  ipcMain.handle('updates:set', (e, on) => (fromApp(e) ? setStartupCheck(on === true) : { error: 'not allowed' }));
  ipcMain.handle('updates:check', (e) => {
    if (!fromApp(e)) return { error: 'not allowed' };
    checkForUpdates(); // goes on with its own dialogs
    return {};
  });

  app.whenReady().then(async () => {
    try {
      base = await startServer(currentDb());
    } catch (err) {
      dialog.showErrorBox('Debt Reducer could not start', String(err.message || err));
      app.quit();
      return;
    }
    buildMenu({ getWindow: () => win, getBase: () => base, openDataFolder, backupData, restoreData, checkForUpdates, logFile: logFile() });
    win = createWindow();
    checkOnStartup();
    app.on('activate', () => {
      if (BrowserWindow.getAllWindows().length === 0) win = createWindow();
    });
  });

  app.on('window-all-closed', () => {
    if (process.platform !== 'darwin') app.quit();
  });
  app.on('before-quit', () => {
    quitting = true;
    stopServer();
  });
}
