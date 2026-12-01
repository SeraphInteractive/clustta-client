import { defineStore } from 'pinia';
import { AppService, UpdateService } from '@/services';
import { Browser, Events } from '@wailsio/runtime';
import { useDesktopModalStore } from '@/stores/desktopModals';

// Re-check every 12 hours while running so contributors catch hotfixes promptly.
const CHECK_INTERVAL_MS = 12 * 60 * 60 * 1000;
let progressListenerBound = false;

export const useUpdateStore = defineStore('updates', {
  state: () => ({
    currentVersion: '',
    channel: 'direct',
    updateInfo: null,
    checked: false,
    isChecking: false,
    isDownloading: false,
    downloadError: '',
    installResult: null,
    progress: {
      stage: '',
      percentage: 0,
      downloaded_bytes: 0,
      total_bytes: 0,
    },
    intervalId: null,
  }),

  getters: {
    isUpdateAvailable: (state) => !!state.updateInfo?.available,
    isUpdateRequired: (state) => !!state.updateInfo?.required,
    latestVersion: (state) => state.updateInfo?.latest_version || '',
    canSelfInstall: (state) => !!state.updateInfo?.can_self_install,
  },

  actions: {
    ensureProgressListener() {
      if (progressListenerBound) return;
      progressListenerBound = true;
      Events.On('update:progress', (event) => {
        const payload = Array.isArray(event?.data) ? event.data[0] : event?.data;
        if (!payload) return;
        this.progress = {
          stage: payload.stage || 'downloading',
          percentage: Number(payload.percentage) || 0,
          downloaded_bytes: Number(payload.downloaded_bytes) || 0,
          total_bytes: Number(payload.total_bytes) || 0,
        };
      });
    },

    async initialize() {
      this.ensureProgressListener();
      try {
        this.currentVersion = await AppService.GetVersion();
      } catch (error) {
        console.warn('Failed to get app version:', error);
      }
    },

    async checkForUpdate({ openIfRequired = true } = {}) {
      this.isChecking = true;
      this.downloadError = '';
      try {
        const info = await UpdateService.CheckForUpdate();
        this.updateInfo = info;
        if (info?.channel) this.channel = info.channel;
        this.checked = true;
        if (openIfRequired && info?.available && info?.required) {
          useDesktopModalStore().setModalVisibility('updateModal', true);
        }
        return info;
      } catch (error) {
        console.warn('Update check failed:', error);
        return null;
      } finally {
        this.isChecking = false;
      }
    },

    startAutoCheck() {
      this.ensureProgressListener();
      if (this.intervalId) return;
      this.checkForUpdate({ openIfRequired: true });
      this.intervalId = setInterval(() => this.checkForUpdate({ openIfRequired: true }), CHECK_INTERVAL_MS);
    },

    stopAutoCheck() {
      if (!this.intervalId) return;
      clearInterval(this.intervalId);
      this.intervalId = null;
    },

    openUpdateModal() {
      useDesktopModalStore().setModalVisibility('updateModal', true);
    },

    async handleUpdateClick() {
      const info = this.updateInfo;
      if (!info || !info.available) return;
      if (info.action === 'store' && info.target_url) {
        Browser.OpenURL(info.target_url);
        return;
      }
      this.openUpdateModal();
    },

    async downloadAndInstall() {
      if (this.isDownloading) return null;
      this.ensureProgressListener();
      this.isDownloading = true;
      this.downloadError = '';
      this.installResult = null;
      this.progress = { stage: 'downloading', percentage: 0, downloaded_bytes: 0, total_bytes: 0 };

      try {
        const result = await UpdateService.DownloadAndInstallUpdate();
        this.installResult = result;
        this.progress.percentage = 100;
        this.progress.stage = 'done';
        return result;
      } catch (error) {
        this.downloadError = error?.message || String(error) || 'Failed to download update.';
        return null;
      } finally {
        this.isDownloading = false;
      }
    },

    openReleasesPage() {
      const target = this.updateInfo?.notes_url || this.updateInfo?.target_url || 'https://github.com/SeraphInteractive/clustta-client/releases/latest';
      Browser.OpenURL(target);
    },
  },
});
