<template>
  <div class="page-root welcome-page-root">
    <div class="auth-root">
      <div class="header-container">
        <ClusttaLogo :colored="true" :inverted="true" />
        <div class="auth-header">Project Stairway</div>
        <div class="stairway-sub">Clustta 3D Studio Desktop</div>
      </div>

      <div class="auth-container">
        <div class="welcome-cards-container">
          <div class="welcome-panel">
            <StairwayDiscordCard @success="handleDiscordSuccess" @error="handleDiscordError" @status="setStatus" />
          </div>

          <OptionCard
            v-if="!platformStore.isWeb"
            :icon="getAppIcon('monitor')"
            :title="$t('auth.welcome.localTitle')"
            :description="$t('auth.welcome.localDescription')"
            :loading="isEnablingOffline"
            @select="enableOfflineMode"
          />
        </div>

        <div class="welcome-footer">
          <div @click="goToManualLogin" class="signin-link">
            Have a manual key?&nbsp;<span class="bold">Manual login</span>
          </div>
          <button type="button" class="credit-link" @click="openEaxumRepo">
            Built on Clustta by Eaxum (AGPLv3)
          </button>
        </div>

        <div v-if="loadingStatus" class="loading-status">{{ loadingStatus }}</div>
        <div v-if="error" class="error-message">{{ error }}</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { Browser } from '@wailsio/runtime';
import { completeStairwaySignIn } from '@/composables/useStairwayAuth';
import ClusttaLogo from '@/instances/common/components/ClusttaLogo.vue';
import OptionCard from '@/instances/common/components/OptionCard.vue';
import StairwayDiscordCard from '@/instances/desktop/components/StairwayDiscordCard.vue';
import { AuthService, SettingsService } from '@/services';
import { useAccountStore } from '@/stores/accounts';
import { useDesktopModalStore } from '@/stores/desktopModals';
import { useIconStore } from '@/stores/icons';
import { useNotificationStore } from '@/stores/notifications';
import { usePlatformStore } from '@/stores/platform';
import { useProjectStore } from '@/stores/projects';
import { useThemeStore } from '@/stores/theme';
import { useTrayStates } from '@/stores/TrayStates';
import { useUserStore } from '@/stores/users';
import { markStoresInitialized } from '@/router';

const accountStore = useAccountStore();
const iconStore = useIconStore();
const modals = useDesktopModalStore();
const notificationStore = useNotificationStore();
const platformStore = usePlatformStore();
const projectStore = useProjectStore();
const themeStore = useThemeStore();
const trayStates = useTrayStates();
const userStore = useUserStore();

const router = useRouter();
const { t } = useI18n();

const error = ref('');
const isAwaitingResponse = ref(false);
const isEnablingOffline = ref(false);
const loadingStatus = ref('');

const getAppIcon = (iconName) => iconStore.getAppIcon(iconName);
const setStatus = (msg) => { loadingStatus.value = msg; error.value = ''; };

const handleDiscordSuccess = async (result) => {
  if (isAwaitingResponse.value) return;
  isAwaitingResponse.value = true;
  error.value = '';
  try {
    await completeStairwaySignIn(router, result, {
      onProgress: (msg) => { loadingStatus.value = msg; },
    });
  } catch (err) {
    console.error('Discord sign-in initialization failed:', err);
    error.value = err?.message || 'Failed to finish studio setup.';
    loadingStatus.value = '';
  } finally {
    isAwaitingResponse.value = false;
  }
};

const handleDiscordError = (message) => {
  loadingStatus.value = '';
  error.value = message;
};

const enableOfflineMode = async () => {
  if (isAwaitingResponse.value) return;
  isAwaitingResponse.value = true;
  isEnablingOffline.value = true;
  error.value = '';
  loadingStatus.value = t('auth.login.enablingOfflineMode');

  try {
    await AuthService.EnableOfflineMode();
    userStore.user = {
      id: 'offline-user',
      username: 'offline',
      email: 'offline@local',
      first_name: 'Offline',
      last_name: 'User',
      photo: null,
    };
    userStore.isUserAuthenticated = true;

    loadingStatus.value = t('auth.login.loadingAccount');
    await accountStore.initialize();
    loadingStatus.value = t('auth.login.applyingTheme');
    await themeStore.initializeTheme();
    loadingStatus.value = t('auth.login.loadingStudios');
    await projectStore.loadStudios();

    const projectDirectoryExists = await SettingsService.GetProjectDirectory();
    if (projectDirectoryExists) {
      loadingStatus.value = t('auth.login.loadingProjects');
      await projectStore.loadProjects();
      trayStates.refreshData();
    } else {
      modals.setModalVisibility('dirOnboardModal', true);
    }

    markStoresInitialized();
    notificationStore.addNotification(t('auth.login.offlineModeTitle'), t('auth.login.offlineModeMessage'), 'success');
    router.push('/');
  } catch (err) {
    console.error('Failed to enable offline mode:', err);
    error.value = t('auth.login.offlineModeFailed');
    loadingStatus.value = '';
  } finally {
    isAwaitingResponse.value = false;
    isEnablingOffline.value = false;
  }
};

const goToManualLogin = () => router.push({ path: '/auth/login', query: { mode: 'manual' } });
const openEaxumRepo = () => Browser.OpenURL('https://github.com/eaxum/clustta-client');
</script>

<style scoped>
@import "@/assets/desktop.css";

.welcome-page-root {
  display: flex;
  box-sizing: border-box;
  width: 100%;
  align-items: center;
  height: 100%;
  flex-direction: column;
  justify-content: center;
  color: var(--text);
  background-color: var(--surface-1);
  overflow-y: auto;
}

.stairway-sub {
  font-size: 0.9rem;
  color: var(--text);
  opacity: 0.6;
  margin-top: 0.25rem;
}

.welcome-cards-container {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  width: 100%;
  min-width: 400px;
}

.welcome-panel {
  padding: 1rem;
  border-radius: var(--large-radius);
  background-color: var(--surface-2);
  border: 1px solid var(--surface-4);
}

.welcome-footer {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  padding: 0.65rem 0.5rem 0.2rem;
  align-items: center;
  justify-content: center;
  width: 100%;
  font-size: 13px;
}

.signin-link,
.credit-link {
  background: none;
  border: none;
  color: var(--text);
  font-size: 13px;
  font-weight: 300;
  opacity: 0.6;
  cursor: pointer;
  transition: opacity 0.2s;
}

.credit-link {
  font-size: 11.5px;
  opacity: 0.48;
  text-decoration: underline;
}

.signin-link:hover,
.credit-link:hover {
  opacity: 0.95;
}

.loading-status {
  text-align: center;
  font-size: 0.85rem;
  color: var(--text);
  opacity: 0.75;
}

@media (max-width: 768px) {
  .welcome-cards-container {
    min-width: 300px;
  }
}
</style>
