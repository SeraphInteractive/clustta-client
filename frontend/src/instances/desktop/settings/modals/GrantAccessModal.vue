<template>
  <div class="modal-container" v-stop-propagation v-esc="closeModal">
    <HeaderArea title="Grant Studio Access" icon="person-plus" :showSearch="false" />

    <div class="general-container grant-container">
      <div class="search-row">
        <SearchBar v-model="searchQuery" placeholder="Search Discord handle or ID..." @clear="searchQuery = ''" />
      </div>

      <div class="grant-fields">
        <div class="field-col">
          <label class="field-label">Role</label>
          <DropDownBox
            :selectedItem="formatStairwayRole(selectedRole)"
            :items="roleOptions.map(formatStairwayRole)"
            :onSelect="onSelectRole"
            :useFilter="false"
          />
        </div>
        <div class="field-col">
          <label class="field-label">Department Specialty</label>
          <DropDownBox
            :selectedItem="selectedSpecialty ? formatSpecialty(selectedSpecialty) : 'None'"
            :items="specialtyOptionLabels"
            :onSelect="onSelectSpecialty"
            :useFilter="false"
          />
        </div>
      </div>

      <div class="candidates-list">
        <div v-if="stairwayStore.isSearching" class="empty-msg">Searching Stairway Discord directory...</div>
        <div v-else-if="!searchQuery.trim()" class="empty-msg">
          Type a Discord username to find Members ready for Contributor access or custom overrides.
        </div>
        <div v-else-if="candidates.length === 0" class="empty-msg">
          No eligible Member or Voter accounts matched "{{ searchQuery }}".
        </div>
        <div v-else v-for="candidate in candidates" :key="candidate.id" class="candidate-row">
          <div class="candidate-left">
            <div class="candidate-avatar">
              <img v-if="candidate.avatarUrl" :src="candidate.avatarUrl" class="avatar-img" alt="" />
              <span v-else class="avatar-fallback">{{ candidate.username.slice(0, 2).toUpperCase() }}</span>
            </div>
            <div class="candidate-info">
              <div class="candidate-name">@{{ candidate.username }}</div>
              <div class="candidate-meta">{{ formatStairwayRole(candidate.role) }}</div>
            </div>
          </div>

          <div class="candidate-actions">
            <GeneralButton
              v-if="candidate.canEditRole"
              :label="grantingId === candidate.id ? 'Granting...' : 'Grant Role'"
              :fullWidth="false"
              :loading="grantingId === candidate.id"
              :isActive="grantingId === ''"
              :buttonFunction="() => grantAccess(candidate)"
            />
            <ActionButton
              v-if="candidate.canEditOverrides && stairwayStore.canEditOverrides"
              :icon="getAppIcon('switches')"
              v-tooltip="'Grant via Custom Override'"
              @click="openCustomOverride(candidate)"
            />
          </div>
        </div>
      </div>

      <div class="pop-up-actions">
        <GeneralButton :label="$t('common.close')" :fullWidth="true" :buttonFunction="closeModal" :colored="false" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import ActionButton from '@/instances/desktop/components/ActionButton.vue';
import SearchBar from '@/instances/desktop/components/SearchBar.vue';
import DropDownBox from '@/instances/common/components/DropDownBox.vue';
import GeneralButton from '@/instances/common/components/GeneralButton.vue';
import HeaderArea from '@/instances/common/components/HeaderArea.vue';
import {
  allowedSpecialtiesFor,
  formatSpecialty,
  formatStairwayRole,
} from '@/lib/stairway';
import { useDesktopModalStore } from '@/stores/desktopModals';
import { useIconStore } from '@/stores/icons';
import { useNotificationStore } from '@/stores/notifications';
import { useStairwayStore } from '@/stores/stairway';

const iconStore = useIconStore();
const modals = useDesktopModalStore();
const notificationStore = useNotificationStore();
const stairwayStore = useStairwayStore();

const searchQuery = ref('');
const selectedRole = ref('contributor');
const selectedSpecialty = ref('');
const grantingId = ref('');
let debounceTimer = null;

const getAppIcon = (name) => iconStore.getAppIcon(name);

const roleOptions = computed(() => {
  const eligible = (stairwayStore.grantableRoles || []).filter((r) => !['member', 'voter'].includes(r));
  return eligible.length > 0 ? eligible : ['contributor'];
});

const allowedSpecs = computed(() => {
  const actorSpecs = stairwayStore.actorMember?.specialties || [];
  return allowedSpecialtiesFor(selectedRole.value, stairwayStore.actorRole, actorSpecs);
});

const specialtyOptionLabels = computed(() => ['None', ...allowedSpecs.value.map(formatSpecialty)]);
const candidates = computed(() => stairwayStore.candidates || []);

watch(allowedSpecs, (next) => {
  if (selectedSpecialty.value && !next.includes(selectedSpecialty.value)) {
    selectedSpecialty.value = next[0] || '';
  } else if (!selectedSpecialty.value && next.length > 0) {
    selectedSpecialty.value = next[0];
  }
}, { immediate: true });

watch(searchQuery, (val) => {
  if (debounceTimer) clearTimeout(debounceTimer);
  const q = val.trim();
  if (!q) {
    stairwayStore.candidates = [];
    return;
  }
  debounceTimer = setTimeout(() => {
    stairwayStore.fetchRoster(q).catch(() => {});
  }, 240);
});

const onSelectRole = (label) => {
  const matched = roleOptions.value.find((r) => formatStairwayRole(r) === label);
  if (matched) selectedRole.value = matched;
  return true;
};

const onSelectSpecialty = (label) => {
  if (label === 'None') {
    selectedSpecialty.value = '';
    return true;
  }
  const matched = allowedSpecs.value.find((s) => formatSpecialty(s) === label);
  if (matched) selectedSpecialty.value = matched;
  return true;
};

const grantAccess = async (candidate) => {
  grantingId.value = candidate.id;
  try {
    const specs = selectedSpecialty.value ? [selectedSpecialty.value] : [];
    await stairwayStore.setMemberRole(candidate.id, selectedRole.value, specs, false);
    notificationStore.addNotification('Studio access granted', `@${candidate.username} -> ${formatStairwayRole(selectedRole.value)}`, 'success');
    await stairwayStore.fetchRoster(searchQuery.value.trim());
  } catch (error) {
    notificationStore.errorNotification('Failed to grant role', error?.message || error);
  } finally {
    grantingId.value = '';
  }
};

const openCustomOverride = (candidate) => {
  stairwayStore.openOverrideModal({
    ...candidate,
    hasOverride: false,
    defaults: {
      enabled: false,
      studioRole: 'artist',
      allDepartments: false,
      departments: [],
      browseDepartment: false,
      softLockExempt: false,
      capabilities: {
        canDownload: false,
        canUpload: false,
        canCreateAssets: false,
        canManageDependencies: false,
        canDelete: false,
        canSetReviewStatus: false,
        canManageTags: false,
      },
    },
    effective: {
      enabled: true,
      studioRole: 'artist',
      allDepartments: false,
      departments: ['assets'],
      browseDepartment: false,
      softLockExempt: false,
      capabilities: {
        canDownload: true,
        canUpload: true,
        canCreateAssets: false,
        canManageDependencies: false,
        canDelete: false,
        canSetReviewStatus: false,
        canManageTags: false,
      },
    },
  });
};

const closeModal = () => modals.setModalVisibility('stairwayGrantModal', false);
</script>

<style scoped>
@import "@/assets/desktop.css";

.grant-container {
  min-width: 520px;
  gap: 0.7rem;
}

.search-row {
  width: 100%;
}

.grant-fields {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.6rem;
  width: 100%;
}

.field-col {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.field-label {
  font-size: 11px;
  opacity: 0.65;
  color: var(--text);
}

.candidates-list {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
  width: 100%;
  min-height: 180px;
  max-height: 280px;
  overflow-y: auto;
  padding: 0.25rem 0;
}

.empty-msg {
  font-size: 12px;
  opacity: 0.6;
  text-align: center;
  padding: 2rem 1rem;
  color: var(--text);
}

.candidate-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
  padding: 0.5rem 0.65rem;
  border-radius: var(--small-radius);
  background-color: var(--surface-2);
  color: var(--text);
}

.candidate-left {
  display: flex;
  align-items: center;
  gap: 0.55rem;
  min-width: 0;
}

.candidate-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  overflow: hidden;
  background-color: var(--surface-3);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 600;
  flex-shrink: 0;
}

.avatar-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.candidate-info {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.candidate-name {
  font-size: 13px;
  font-weight: 500;
}

.candidate-meta {
  font-size: 11px;
  opacity: 0.6;
}

.candidate-actions {
  display: flex;
  align-items: center;
  gap: 0.35rem;
}
</style>
