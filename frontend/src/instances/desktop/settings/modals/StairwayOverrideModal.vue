<template>
  <div class="modal-container" v-stop-propagation v-esc="closeModal">
    <HeaderArea :title="modalTitle" icon="switches" :showSearch="false" />

    <div class="general-container">
      <div class="member-summary">
        <div class="member-handle">@{{ target?.username || 'member' }}</div>
        <div class="member-badges">
          <span class="meta-pill">{{ formatStairwayRole(target?.role) }}</span>
          <span v-for="spec in target?.specialties || []" :key="spec" class="meta-pill meta-pill-muted">
            {{ formatSpecialty(spec) }}
          </span>
          <span v-if="target?.hasOverride" class="meta-pill meta-pill-accent">Custom override active</span>
        </div>
      </div>

      <div class="role-config" v-stop-propagation>
        <div class="role-config-group">
          <div class="role-config-group-meta">
            <div class="role-config-group-name">Server Access &amp; Scope</div>
            <span class="active-count">Effective mode: {{ form.allDepartments ? 'Project-wide' : `${form.departments.length} dept(s)` }}</span>
          </div>
          <div class="menu-divider"></div>

          <span class="role-item" @click="form.enabled = !form.enabled">
            <div class="horizontal-flex">
              <div>Server Access Enabled</div>
              <ToggleSwitch :switchValueProp="form.enabled" />
            </div>
          </span>

          <span class="role-item" @click="form.allDepartments = !form.allDepartments">
            <div class="horizontal-flex">
              <div>All Departments (Project-Wide Write Scope)</div>
              <ToggleSwitch :switchValueProp="form.allDepartments" />
            </div>
          </span>

          <span class="role-item" @click="form.browseDepartment = !form.browseDepartment">
            <div class="horizontal-flex">
              <div>Browse Entire Department Scenes</div>
              <ToggleSwitch :switchValueProp="form.browseDepartment" />
            </div>
          </span>

          <span class="role-item" @click="form.softLockExempt = !form.softLockExempt">
            <div class="horizontal-flex">
              <div>Bypass Shot Claim Lock</div>
              <ToggleSwitch :switchValueProp="form.softLockExempt" />
            </div>
          </span>
        </div>

        <div v-if="!form.allDepartments" class="role-config-group">
          <div class="role-config-group-meta">
            <div class="role-config-group-name">Allowed Departments</div>
            <span class="active-count">{{ form.departments.length }} selected</span>
          </div>
          <div class="menu-divider"></div>

          <span
            v-for="dept in STAIRWAY_DEPARTMENTS"
            :key="dept.slug"
            class="role-item"
            @click="toggleDepartment(dept.slug)"
          >
            <div class="horizontal-flex">
              <div>{{ dept.label }}</div>
              <ToggleSwitch :switchValueProp="form.departments.includes(dept.slug)" />
            </div>
          </span>
        </div>

        <div v-for="group in CLUSTTA_CAPABILITY_GROUPS" :key="group.key" class="role-config-group">
          <div class="role-config-group-meta">
            <div class="role-config-group-name">{{ group.title }}</div>
            <span class="active-count">
              {{ group.items.filter((i) => form.capabilities[i.key]).length }} active
            </span>
          </div>
          <div class="menu-divider"></div>

          <span
            v-for="item in group.items"
            :key="item.key"
            class="role-item"
            @click="form.capabilities[item.key] = !form.capabilities[item.key]"
          >
            <div class="horizontal-flex">
              <div class="cap-label-row">
                <span>{{ item.label }}</span>
                <span v-if="isOverriddenCapability(item.key)" class="override-dot">Overridden</span>
              </div>
              <ToggleSwitch :switchValueProp="form.capabilities[item.key]" />
            </div>
          </span>
        </div>
      </div>

      <div class="pop-up-actions">
        <GeneralButton
          :label="$t('common.close')"
          :fullWidth="true"
          :buttonFunction="closeModal"
          :isActive="!isSaving"
          :colored="false"
        />
        <GeneralButton
          v-if="target?.hasOverride"
          label="Reset Defaults"
          :fullWidth="true"
          :buttonFunction="resetOverrides"
          :isActive="!isSaving"
          :colored="false"
        />
        <GeneralButton
          label="Save Overrides"
          :fullWidth="true"
          :buttonFunction="saveOverrides"
          :loading="isSaving"
          :isActive="!isSaving && !!target"
        />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, reactive, ref, watch } from 'vue';
import GeneralButton from '@/instances/common/components/GeneralButton.vue';
import HeaderArea from '@/instances/common/components/HeaderArea.vue';
import ToggleSwitch from '@/instances/common/components/ToggleSwitch.vue';
import {
  CLUSTTA_CAPABILITY_GROUPS,
  formatSpecialty,
  formatStairwayRole,
  STAIRWAY_DEPARTMENTS,
} from '@/lib/stairway';
import { useDesktopModalStore } from '@/stores/desktopModals';
import { useNotificationStore } from '@/stores/notifications';
import { useStairwayStore } from '@/stores/stairway';

const modals = useDesktopModalStore();
const notificationStore = useNotificationStore();
const stairwayStore = useStairwayStore();

const isSaving = ref(false);
const target = computed(() => stairwayStore.overrideTarget);
const modalTitle = computed(() => `Permission Overrides`);

const form = reactive({
  enabled: false,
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
});

const syncFromTarget = () => {
  const eff = target.value?.effective;
  if (!eff) return;
  form.enabled = !!eff.enabled;
  form.allDepartments = !!eff.allDepartments;
  form.departments = [...(eff.departments || [])];
  form.browseDepartment = !!eff.browseDepartment;
  form.softLockExempt = !!eff.softLockExempt;
  const caps = eff.capabilities || {};
  for (const key of Object.keys(form.capabilities)) {
    form.capabilities[key] = !!caps[key];
  }
};

watch(target, syncFromTarget, { immediate: true });

const toggleDepartment = (slug) => {
  if (form.departments.includes(slug)) {
    form.departments = form.departments.filter((d) => d !== slug);
  } else {
    form.departments = [...form.departments, slug];
  }
};

const isOverriddenCapability = (key) => {
  const defVal = !!target.value?.defaults?.capabilities?.[key];
  return form.capabilities[key] !== defVal;
};

const buildOverridePayload = () => {
  const defaults = target.value?.defaults || {};
  const defaultDepts = [...(defaults.departments || [])].sort().join(',');
  const currentDepts = [...form.departments].sort().join(',');

  const capabilitiesPatch = {};
  for (const key of Object.keys(form.capabilities)) {
    if (form.capabilities[key] !== !!defaults.capabilities?.[key]) {
      capabilitiesPatch[key] = form.capabilities[key];
    }
  }

  return {
    enabled: form.enabled,
    allDepartments: form.allDepartments !== !!defaults.allDepartments ? form.allDepartments : null,
    departments: !form.allDepartments && currentDepts !== defaultDepts ? [...form.departments] : null,
    browseDepartment: form.browseDepartment !== !!defaults.browseDepartment ? form.browseDepartment : null,
    softLockExempt: form.softLockExempt !== !!defaults.softLockExempt ? form.softLockExempt : null,
    capabilities: Object.keys(capabilitiesPatch).length > 0 ? capabilitiesPatch : null,
  };
};

const closeModal = () => modals.setModalVisibility('stairwayOverrideModal', false);

const saveOverrides = async () => {
  if (!target.value || isSaving.value) return;
  isSaving.value = true;
  try {
    await stairwayStore.updatePermissions(target.value.id, buildOverridePayload());
    notificationStore.addNotification('Permissions updated', `@${target.value.username}`, 'success');
    closeModal();
  } catch (error) {
    notificationStore.errorNotification('Failed to save permission overrides', error?.message || error);
  } finally {
    isSaving.value = false;
  }
};

const resetOverrides = async () => {
  if (!target.value || isSaving.value) return;
  isSaving.value = true;
  try {
    await stairwayStore.resetPermissions(target.value.id);
    notificationStore.addNotification('Overrides cleared', `Restored defaults for @${target.value.username}`, 'success');
    closeModal();
  } catch (error) {
    notificationStore.errorNotification('Failed to reset overrides', error?.message || error);
  } finally {
    isSaving.value = false;
  }
};
</script>

<style scoped>
@import "@/assets/desktop.css";

.general-container {
  min-width: 520px;
  gap: 0.65rem;
}

.member-summary {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  padding: 0.6rem 0.75rem;
  border-radius: var(--small-radius);
  background-color: var(--surface-2);
  box-sizing: border-box;
}

.member-handle {
  font-size: 14px;
  font-weight: 500;
  color: var(--text);
}

.member-badges {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
}

.meta-pill {
  font-size: 11px;
  padding: 0.15rem 0.5rem;
  border-radius: 6px;
  background-color: var(--surface-3);
  color: var(--text);
}

.meta-pill-muted {
  opacity: 0.75;
}

.meta-pill-accent {
  background-color: rgba(59, 130, 246, 0.2);
  color: #93c5fd;
}

.horizontal-flex {
  font-weight: 400;
}

.cap-label-row {
  display: flex;
  align-items: center;
  gap: 0.45rem;
}

.override-dot {
  font-size: 10px;
  padding: 0.1rem 0.4rem;
  border-radius: 4px;
  background-color: rgba(59, 130, 246, 0.22);
  color: #93c5fd;
}

.role-config {
  display: flex;
  flex-direction: column;
  color: var(--text);
  align-items: center;
  gap: .5rem;
  padding: .4rem;
  box-sizing: border-box;
  width: 100%;
  max-height: 50vh;
  border-radius: var(--normal-radius);
  overflow-y: auto;
}

.role-config::-webkit-scrollbar {
  width: 4px;
}

.role-config::-webkit-scrollbar-thumb {
  border-radius: var(--small-radius);
  background-color: var(--surface-4);
}

.role-config-group {
  display: flex;
  flex-direction: column;
  width: 100%;
  gap: .3rem;
  padding: .5rem;
  border-radius: var(--normal-radius);
  background-color: var(--surface-2);
  box-sizing: border-box;
}

.role-config-group-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: .1rem .3rem;
}

.role-config-group-name {
  font-size: 12px;
  font-weight: 500;
  opacity: 0.85;
}

.active-count {
  font-size: 11px;
  opacity: 0.55;
}

.role-item {
  width: 100%;
  padding: .35rem .45rem;
  border-radius: var(--small-radius);
  cursor: pointer;
  box-sizing: border-box;
  font-size: 13px;
}

.role-item:hover {
  background-color: var(--surface-3);
}
</style>
