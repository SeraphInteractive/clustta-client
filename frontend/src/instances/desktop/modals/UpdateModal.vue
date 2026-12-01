<template>
  <div class="modal-container update-modal" v-stop-propagation v-esc="tryCloseModal">
    <div v-if="!updateStore.isUpdateRequired" class="single-action-button close" @click="closeModal()">
      <img class="small-icons" src="/icons/close.svg">
    </div>

    <HeaderArea :title="modalTitle" icon="download" :showSearch="false" />

    <div class="general-container update-body">
      <div class="version-banner" :class="{ 'version-banner-required': updateStore.isUpdateRequired }">
        <div class="version-pills">
          <span class="version-chip">Current v{{ updateStore.currentVersion || 'dev' }}</span>
          <span class="version-arrow">-></span>
          <span class="version-chip version-chip-new">v{{ updateStore.latestVersion || '?' }}</span>
        </div>
        <span v-if="updateStore.isUpdateRequired" class="required-tag">Required update</span>
        <span v-else-if="updateStore.updateInfo?.package_kind" class="package-tag">{{ packageLabel }}</span>
      </div>

      <div v-if="updateStore.updateInfo?.release_notes" class="notes-box">
        <div class="notes-title">Release Notes</div>
        <div class="notes-text">{{ updateStore.updateInfo.release_notes }}</div>
      </div>

      <div v-if="updateStore.isDownloading" class="progress-wrapper">
        <div class="progress-meta">
          <span>{{ progressStageLabel }}</span>
          <span>{{ progressDetail }}</span>
        </div>
        <div class="progress-track">
          <ProgressBar :assetProgress="updateStore.progress.percentage" />
        </div>
      </div>

      <div v-if="updateStore.installResult?.message" class="status-box status-ok">
        {{ updateStore.installResult.message }}
      </div>

      <div v-if="updateStore.downloadError" class="status-box status-error">
        {{ updateStore.downloadError }}
      </div>

      <div class="update-footer-links">
        <button type="button" class="link-btn" @click="updateStore.openReleasesPage()">
          View release on GitHub
        </button>
        <span v-if="updateStore.updateInfo?.download_sha256" class="sha-label" :title="updateStore.updateInfo.download_sha256">
          SHA-256 verified
        </span>
      </div>

      <div class="pop-up-actions">
        <GeneralButton
          v-if="!updateStore.isUpdateRequired"
          :label="$t('common.close')"
          :fullWidth="true"
          :buttonFunction="closeModal"
          :isActive="!updateStore.isDownloading"
          :colored="false"
        />
        <GeneralButton
          v-if="updateStore.canSelfInstall"
          :label="updateStore.isDownloading ? 'Installing...' : 'Download & Install'"
          :fullWidth="true"
          :buttonFunction="startInstall"
          :loading="updateStore.isDownloading"
          :isActive="!updateStore.isDownloading"
        />
        <GeneralButton
          v-else
          label="Open Downloads"
          :fullWidth="true"
          :buttonFunction="() => updateStore.openReleasesPage()"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue';
import GeneralButton from '@/instances/common/components/GeneralButton.vue';
import HeaderArea from '@/instances/common/components/HeaderArea.vue';
import ProgressBar from '@/instances/common/components/ProgressBar.vue';
import { useDesktopModalStore } from '@/stores/desktopModals';
import { useUpdateStore } from '@/stores/updates';

const modals = useDesktopModalStore();
const updateStore = useUpdateStore();

const modalTitle = computed(() =>
  updateStore.isUpdateRequired ? 'Required Stairway Update' : 'Clustta Update Available'
);

const packageLabel = computed(() => {
  const kind = updateStore.updateInfo?.package_kind;
  switch (kind) {
    case 'linux_appimage': return 'Linux AppImage (auto-swap)';
    case 'linux_deb': return 'Linux Debian (.deb)';
    case 'linux_rpm': return 'Linux RPM (.rpm)';
    case 'windows': return 'Windows Installer (.exe)';
    case 'darwin': return 'macOS Image (.dmg)';
    default: return 'Direct Release';
  }
});

const progressStageLabel = computed(() => {
  switch (updateStore.progress.stage) {
    case 'verifying': return 'Verifying SHA-256 signature...';
    case 'installing': return 'Launching installer...';
    case 'done': return 'Ready';
    default: return 'Downloading update package...';
  }
});

const progressDetail = computed(() => {
  const { downloaded_bytes, total_bytes, percentage } = updateStore.progress;
  if (total_bytes > 0) {
    const dlMb = (downloaded_bytes / (1024 * 1024)).toFixed(1);
    const totalMb = (total_bytes / (1024 * 1024)).toFixed(1);
    return `${dlMb} / ${totalMb} MB (${percentage}%)`;
  }
  return percentage > 0 ? `${percentage}%` : '';
});

const closeModal = () => modals.disableAllModals();
const tryCloseModal = () => {
  if (!updateStore.isUpdateRequired && !updateStore.isDownloading) closeModal();
};

const startInstall = async () => {
  await updateStore.downloadAndInstall();
};
</script>

<style scoped>
@import "@/assets/desktop.css";

.update-modal {
  min-width: 460px;
  max-width: 540px;
}

.close {
  opacity: .5;
  border-radius: 60px;
  position: absolute;
  top: 8px;
  right: 8px;
}

.close:hover {
  opacity: 1;
  background-color: crimson;
}

.update-body {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  width: 100%;
  color: var(--text);
}

.version-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.65rem 0.8rem;
  border-radius: var(--small-radius);
  background-color: var(--surface-2);
  outline: 1px solid var(--surface-4);
}

.version-banner-required {
  outline-color: rgba(245, 158, 11, 0.5);
  background-color: rgba(245, 158, 11, 0.08);
}

.version-pills {
  display: flex;
  align-items: center;
  gap: 0.4rem;
  font-size: 13px;
}

.version-chip {
  padding: 0.15rem 0.5rem;
  border-radius: 6px;
  background-color: var(--surface-3);
}

.version-chip-new {
  background-color: var(--selected);
  color: white;
  font-weight: 500;
}

.version-arrow {
  opacity: 0.5;
  font-size: 12px;
}

.required-tag {
  font-size: 11px;
  font-weight: 500;
  color: #f59e0b;
}

.package-tag {
  font-size: 11px;
  opacity: 0.65;
}

.notes-box {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  padding: 0.65rem 0.8rem;
  border-radius: var(--small-radius);
  background-color: var(--surface-2);
  max-height: 180px;
  overflow-y: auto;
}

.notes-title {
  font-size: 12px;
  font-weight: 500;
  opacity: 0.75;
}

.notes-text {
  font-size: 12px;
  line-height: 1.45;
  white-space: pre-wrap;
  opacity: 0.9;
}

.progress-wrapper {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  width: 100%;
}

.progress-meta {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  opacity: 0.8;
}

.progress-track {
  position: relative;
  height: 10px;
  width: 100%;
  border-radius: 10px;
  overflow: hidden;
}

.status-box {
  font-size: 12px;
  padding: 0.55rem 0.75rem;
  border-radius: var(--small-radius);
}

.status-ok {
  background-color: rgba(16, 185, 129, 0.12);
  color: #34d399;
}

.status-error {
  background-color: rgba(239, 68, 68, 0.12);
  color: #f87171;
}

.update-footer-links {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  opacity: 0.7;
}

.link-btn {
  background: none;
  border: none;
  padding: 0;
  color: var(--text);
  cursor: pointer;
  text-decoration: underline;
  font-size: 12px;
}

.sha-label {
  font-size: 11px;
  opacity: 0.7;
}
</style>
