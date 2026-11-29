// Gives the app's pages the few desktop-only actions they need. The Settings
// popup shows its Data buttons only when window.debtReducer exists.
const { contextBridge, ipcRenderer } = require('electron');

contextBridge.exposeInMainWorld('debtReducer', {
  // chooseDataFolder asks for a folder, moves the data there and restarts.
  // It resolves with {} (or {error}) and the page reloads on success.
  chooseDataFolder: () => ipcRenderer.invoke('data:choose'),
  openDataFolder: () => ipcRenderer.invoke('data:open'),
  // backup and restore run File > Back Up Data... and Restore from Backup...
  // (Settings > Data has the same buttons); showBackup shows the file just
  // saved in its folder.
  backup: () => ipcRenderer.invoke('data:backup'),
  restore: () => ipcRenderer.invoke('data:restore'),
  showBackup: () => ipcRenderer.invoke('data:show-backup'),
  // Settings > Updates: whether to look for a new version when the app
  // starts ({on}), and Check now (same as Help > Check for Updates).
  getUpdateCheck: () => ipcRenderer.invoke('updates:get'),
  setUpdateCheck: (on) => ipcRenderer.invoke('updates:set', on === true),
  checkForUpdates: () => ipcRenderer.invoke('updates:check'),
});
