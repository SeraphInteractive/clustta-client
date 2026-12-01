<template>
  <div class="stairway-roster-root" :class="{ 'compact-roster': compact }">
    <div v-if="!compact" class="roster-header">
      <div class="roster-actions">
        <ActionButton
          v-if="stairwayStore.canManageRoles"
          :icon="getAppIcon('person-plus')"
          label="Grant Access"
          :showLabel="true"
          :buttonFunction="() => stairwayStore.openGrantAccessModal()"
        />
        <ActionButton
          :icon="getAppIcon('refresh')"
          :label="$t('common.refresh')"
          v-tooltip="$t('common.refresh')"
          :buttonFunction="refreshRoster"
        />
      </div>

      <div class="roster-search">
        <SearchBar v-model="searchQuery" placeholder="Filter by Discord handle or role..." @clear="searchQuery = ''" />
      </div>
    </div>

    <div class="roster-scroll">
      <div v-if="stairwayStore.isLoading && sections.length === 0" class="roster-empty">
        Loading studio accounts...
      </div>

      <div v-else-if="sections.length === 0" class="roster-empty">
        No accounts matched your filter.
      </div>

      <div v-else v-for="section in sections" :key="section.key" class="tier-section">
        <button type="button" class="tier-header" @click="toggleSection(section.key)">
          <div class="tier-title-row">
            <img :src="getAppIcon(collapsed[section.key] ? 'chevron-right' : 'chevron-down')" class="tier-chevron" alt="" />
            <span class="tier-title">{{ section.title }}</span>
            <span class="tier-count">{{ section.members.length }}</span>
          </div>
          <span v-if="!compact" class="tier-subtitle">{{ section.subtitle }}</span>
        </button>

        <div v-if="!collapsed[section.key]" class="tier-members">
          <div
            v-for="member in section.members"
            :key="member.id"
            class="member-card"
            :class="{ 'member-card-compact': compact }"
          >
            <div class="member-left">
              <div class="member-avatar" :style="{ backgroundColor: avatarBg(member.id) }">
                <img v-if="member.avatarUrl" :src="member.avatarUrl" class="member-avatar-img" alt="" />
                <img v-else :src="generateAvatar(member.id)" class="member-avatar-img" alt="" />
              </div>

              <div class="member-meta">
                <div class="member-handle-row">
                  <span class="member-handle">@{{ member.username }}</span>
                  <span v-if="member.hasOverride" class="badge-chip badge-override">Override</span>
                </div>
                <div class="member-pills">
                  <span class="badge-chip">{{ formatStairwayRole(member.role) }}</span>
                  <span v-for="spec in member.specialties" :key="spec" class="badge-chip badge-muted">
                    {{ formatSpecialty(spec) }}
                  </span>
                </div>
              </div>
            </div>

            <div class="member-controls" v-stop-propagation>
              <template v-if="!compact && member.canEditRole && stairwayStore.grantableRoles.length">
                <div class="control-select">
                  <DropDownBox
                    :selectedItem="formatStairwayRole(member.role)"
                    :items="stairwayStore.grantableRoles.map(formatStairwayRole)"
                    :onSelect="(label) => changeRole(member, label)"
                    :useFilter="false"
                  />
                </div>
                <div v-if="specialtyChoicesFor(member).length > 0" class="control-select control-select-spec">
                  <DropDownBox
                    :selectedItem="currentSpecialtyLabel(member)"
                    :items="['None', ...specialtyChoicesFor(member).map(formatSpecialty)]"
                    :onSelect="(label) => changeSpecialty(member, label)"
                    :useFilter="false"
                  />
                </div>
              </template>

              <ActionButton
                v-if="member.canEditOverrides && stairwayStore.canEditOverrides"
                :icon="getAppIcon('switches')"
                :showLabel="!compact"
                :label="compact ? '' : 'Permissions'"
                v-tooltip="'Configure Clustta permission overrides'"
                @click="stairwayStore.openOverrideModal(member)"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue';
import { generateAvatar } from '@/lib/avatar';
import {
  allowedSpecialtiesFor,
  formatSpecialty,
  formatStairwayRole,
} from '@/lib/stairway';
import ActionButton from '@/instances/desktop/components/ActionButton.vue';
import SearchBar from '@/instances/desktop/components/SearchBar.vue';
import DropDownBox from '@/instances/common/components/DropDownBox.vue';
import { useIconStore } from '@/stores/icons';
import { useNotificationStore } from '@/stores/notifications';
import { useStairwayStore } from '@/stores/stairway';
import { useUserStore } from '@/stores/users';

const props = defineProps({
  compact: { type: Boolean, default: false },
  externalQuery: { type: String, default: '' },
});

const iconStore = useIconStore();
const notificationStore = useNotificationStore();
const stairwayStore = useStairwayStore();
const userStore = useUserStore();

const searchQuery = ref('');
const collapsed = reactive({});

const getAppIcon = (name) => iconStore.getAppIcon(name);
const avatarBg = (id) => userStore.userProfileColor(id);

const effectiveQuery = computed(() => props.compact ? props.externalQuery : searchQuery.value);
const sections = computed(() => stairwayStore.categorizedMembers(effectiveQuery.value));

const toggleSection = (key) => {
  collapsed[key] = !collapsed[key];
};

const refreshRoster = async () => {
  try {
    await stairwayStore.fetchRoster('');
  } catch (error) {
    notificationStore.errorNotification('Failed to refresh roster', error?.message || error);
  }
};

const specialtyChoicesFor = (member) => {
  const actorSpecs = stairwayStore.actorMember?.specialties || [];
  return allowedSpecialtiesFor(member.role, stairwayStore.actorRole, actorSpecs);
};

const currentSpecialtyLabel = (member) => {
  const first = member.specialties?.[0];
  return first ? formatSpecialty(first) : 'None';
};

const changeRole = async (member, label) => {
  const nextRole = stairwayStore.grantableRoles.find((r) => formatStairwayRole(r) === label);
  if (!nextRole || nextRole === member.role) return true;
  try {
    await stairwayStore.setMemberRole(member.id, nextRole, [], false);
    notificationStore.addNotification('Role updated', `@${member.username} -> ${label}`, 'success');
    return true;
  } catch (error) {
    notificationStore.errorNotification('Failed to update role', error?.message || error);
    return false;
  }
};

const changeSpecialty = async (member, label) => {
  const choices = specialtyChoicesFor(member);
  const nextSpecs = label === 'None'
    ? []
    : choices.filter((s) => formatSpecialty(s) === label).slice(0, 1);
  try {
    await stairwayStore.setMemberRole(member.id, member.role, nextSpecs, false);
    notificationStore.addNotification('Department updated', `@${member.username} -> ${label}`, 'success');
    return true;
  } catch (error) {
    const msg = error?.message || String(error);
    if (msg.toLowerCase().includes('already held')) {
      try {
        await stairwayStore.setMemberRole(member.id, member.role, nextSpecs, true);
        notificationStore.addNotification('Department transferred', `@${member.username} -> ${label}`, 'success');
        return true;
      } catch (transferError) {
        notificationStore.errorNotification('Failed to assign specialty', transferError?.message || transferError);
        return false;
      }
    }
    notificationStore.errorNotification('Failed to assign specialty', msg);
    return false;
  }
};

onMounted(() => {
  if (stairwayStore.linked && stairwayStore.members.length === 0) {
    stairwayStore.fetchRoster('').catch(() => {});
  }
});
</script>

<style scoped>
.stairway-roster-root {
  display: flex;
  flex-direction: column;
  width: 100%;
  height: 100%;
  min-height: 0;
  gap: 0.65rem;
}

.roster-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
  width: 100%;
  padding: 0.1rem;
  box-sizing: border-box;
}

.roster-actions {
  display: flex;
  align-items: center;
  gap: 0.4rem;
}

.roster-search {
  flex: 1;
  max-width: 320px;
}

.roster-scroll {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  width: 100%;
  min-height: 0;
  flex: 1;
  overflow-y: auto;
  padding-right: 0.2rem;
}

.roster-scroll::-webkit-scrollbar {
  width: 4px;
}

.roster-scroll::-webkit-scrollbar-thumb {
  border-radius: var(--small-radius);
  background-color: var(--surface-4);
}

.roster-empty {
  font-size: 13px;
  color: var(--text);
  opacity: 0.6;
  text-align: center;
  padding: 2rem 1rem;
}

.tier-section {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}

.tier-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  background: none;
  border: none;
  color: var(--text);
  cursor: pointer;
  padding: 0.25rem 0.2rem;
  text-align: left;
}

.tier-title-row {
  display: flex;
  align-items: center;
  gap: 0.4rem;
}

.tier-chevron {
  width: 12px;
  height: 12px;
  opacity: 0.65;
  filter: var(--icon-filter);
}

.tier-title {
  font-size: 12px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  opacity: 0.85;
}

.tier-count {
  font-size: 11px;
  padding: 0.05rem 0.45rem;
  border-radius: 999px;
  background-color: var(--surface-3);
  opacity: 0.8;
}

.tier-subtitle {
  font-size: 11px;
  opacity: 0.5;
}

.tier-members {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}

.member-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.65rem;
  padding: 0.55rem 0.7rem;
  background-color: var(--surface-2);
  border-radius: var(--large-radius);
  outline: var(--transparent-line);
  transition: background-color 0.15s ease, outline-color 0.15s ease;
}

.member-card:hover {
  background-color: var(--surface-3);
  outline: 1px solid var(--surface-4);
}

.member-card-compact {
  padding: 0.45rem 0.55rem;
  border-radius: var(--normal-radius);
}

.member-left {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  min-width: 0;
  flex: 1;
}

.member-avatar {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  overflow: hidden;
  flex-shrink: 0;
}

.member-avatar-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.member-meta {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
  min-width: 0;
}

.member-handle-row {
  display: flex;
  align-items: center;
  gap: 0.4rem;
}

.member-handle {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.member-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 0.3rem;
}

.badge-chip {
  font-size: 11px;
  padding: 0.1rem 0.45rem;
  border-radius: 5px;
  background-color: var(--surface-3);
  color: var(--text);
  opacity: 0.9;
}

.badge-muted {
  opacity: 0.68;
}

.badge-override {
  font-size: 10px;
  background-color: rgba(59, 130, 246, 0.2);
  color: #93c5fd;
}

.member-controls {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  flex-shrink: 0;
}

.control-select {
  width: 160px;
}

.control-select-spec {
  width: 185px;
}
</style>
