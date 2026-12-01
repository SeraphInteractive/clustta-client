import { markStoresInitialized } from '@/router';
import { SettingsService } from '@/services';
import { useAccountStore } from '@/stores/accounts';
import { useDesktopModalStore } from '@/stores/desktopModals';
import { useEntitlementStore } from '@/stores/entitlements';
import { useNotificationStore } from '@/stores/notifications';
import { useProjectStore } from '@/stores/projects';
import { useStairwayStore } from '@/stores/stairway';
import { useThemeStore } from '@/stores/theme';
import { useTrayStates } from '@/stores/TrayStates';
import { useUserStore } from '@/stores/users';

// Initializes stores after Discord SSO or manual Studio login and auto-opens Project Stairway if downloaded.
export async function completeStairwaySignIn(router, authResult, { onProgress, targetProjectName = '' } = {}) {
  const accountStore = useAccountStore();
  const entitlementStore = useEntitlementStore();
  const modals = useDesktopModalStore();
  const notificationStore = useNotificationStore();
  const projectStore = useProjectStore();
  const stairwayStore = useStairwayStore();
  const themeStore = useThemeStore();
  const trayStates = useTrayStates();
  const userStore = useUserStore();

  const token = authResult?.token || authResult;
  if (!token?.user) {
    throw new Error('Missing signed-in user payload');
  }

  userStore.user = token.user;
  userStore.isUserAuthenticated = true;

  onProgress?.('Loading Stairway account...');
  await accountStore.initialize();
  await stairwayStore.initialize();
  await entitlementStore.fetchEntitlements();

  onProgress?.('Applying theme...');
  await themeStore.initializeTheme();

  onProgress?.('Connecting to Project Stairway...');
  await projectStore.loadStudios();

  let openedProject = false;
  const projectDirectoryExists = await SettingsService.GetProjectDirectory();
  if (projectDirectoryExists) {
    onProgress?.('Syncing studio projects...');
    await projectStore.loadProjects();
    trayStates.refreshData();

    const desiredName = (targetProjectName || authResult?.project_name || 'Project Stairway').toLowerCase();
    const match = projectStore.projects.find((p) => (p.name || '').toLowerCase() === desiredName)
      || projectStore.projects.find((p) => p.is_downloaded);

    if (match?.is_downloaded) {
      projectStore.gotoProject(match);
      openedProject = true;
    }
  } else {
    modals.setModalVisibility('dirOnboardModal', true);
  }

  markStoresInitialized();

  const studioLabel = projectStore.selectedStudio?.name || 'Project Stairway';
  notificationStore.addNotification('Connected to ' + studioLabel, 'Signed in with Discord', 'success');

  if (!openedProject) {
    router.push('/');
  }
}
