<template>
  <div class="stairway-sso-card">
    <div class="env-bar">
      <span class="env-label">Server</span>
      <div class="env-pills" role="group" aria-label="Stairway server environment">
        <button
          v-for="item in envOptions"
          :key="item.id"
          type="button"
          class="env-pill"
          :class="{ 'env-pill-active': preset === item.id }"
          :disabled="isPending"
          @click="selectPreset(item.id)"
        >
          {{ item.label }}
        </button>
      </div>
    </div>

    <div v-if="preset === 'custom'" class="custom-urls">
      <FormInput v-model="customAppUrl" placeholder="Stairway App URL (https://app.projectstairway.net)" />
      <FormInput v-model="customStudioUrl" placeholder="Clustta Studio URL (https://clustta.projectstairway.net)" />
    </div>

    <button type="button" class="discord-btn display-font" :disabled="isPending" @click="startDiscordLogin">
      <img v-if="!isPending" src="/brand-logos/discord.svg" class="discord-icon" alt="" />
      <ActionButton v-else :icon="getAppIcon('loading')" :isLoading="true" :showLabel="false" :noFilter="true" />
      <span>{{ isPending ? 'Waiting for Discord in browser...' : 'Connect with Discord' }}</span>
    </button>

    <div v-if="!compact" class="sso-hint">
      Authenticates through Project Stairway and signs directly into the studio server.
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue';
import { AuthService } from '@/services';
import { loadSavedEnvironment, resolveEnvironmentUrls, saveEnvironment } from '@/lib/stairway';
import ActionButton from '@/instances/desktop/components/ActionButton.vue';
import FormInput from '@/instances/desktop/components/FormInput.vue';
import { useIconStore } from '@/stores/icons';

defineProps({
  compact: { type: Boolean, default: false },
});

const emit = defineEmits(['success', 'error', 'status']);

const iconStore = useIconStore();
const saved = loadSavedEnvironment();
const preset = ref(saved.preset);
const customAppUrl = ref(saved.customAppUrl);
const customStudioUrl = ref(saved.customStudioUrl);
const isPending = ref(false);

const envOptions = [
  { id: 'prod', label: 'Prod' },
  { id: 'dev', label: 'Dev' },
  { id: 'custom', label: 'Custom' },
];

const getAppIcon = (name) => iconStore.getAppIcon(name);

const resolvedUrls = computed(() => resolveEnvironmentUrls(preset.value, customAppUrl.value, customStudioUrl.value));

watch([preset, customAppUrl, customStudioUrl], () => {
  saveEnvironment(preset.value, customAppUrl.value, customStudioUrl.value);
});

const selectPreset = (id) => {
  preset.value = id;
};

const startDiscordLogin = async () => {
  if (isPending.value) return;
  isPending.value = true;
  emit('status', 'Opening Discord sign-in in your browser...');
  try {
    const result = await AuthService.LoginWithDiscordSSO(resolvedUrls.value.appUrl, resolvedUrls.value.studioUrl);
    emit('success', result);
  } catch (error) {
    emit('error', error?.message || String(error) || 'Discord sign-in failed.');
  } finally {
    isPending.value = false;
  }
};
</script>

<style scoped>
.stairway-sso-card {
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
  width: 100%;
  box-sizing: border-box;
}

.env-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.5rem;
}

.env-label {
  font-size: 12px;
  color: var(--text);
  opacity: 0.6;
}

.env-pills {
  display: inline-flex;
  padding: 2px;
  border-radius: 8px;
  background-color: var(--surface-2);
  border: 1px solid var(--surface-4);
  gap: 2px;
}

.env-pill {
  background: transparent;
  border: none;
  color: var(--text);
  opacity: 0.65;
  font-size: 11.5px;
  padding: 0.2rem 0.55rem;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.env-pill:hover {
  opacity: 0.95;
}

.env-pill-active {
  background-color: var(--surface-4);
  opacity: 1;
  font-weight: 500;
}

.custom-urls {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.discord-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.6rem;
  width: 100%;
  padding: 0.82rem 1rem;
  border-radius: var(--normal-radius);
  border: none;
  background-color: #5865F2;
  color: #ffffff;
  font-size: 14.5px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, opacity 0.15s ease;
}

.discord-btn:hover:not(:disabled) {
  background-color: #4752C4;
}

.discord-btn:disabled {
  opacity: 0.7;
  cursor: progress;
}

.discord-icon {
  width: 18px;
  height: 18px;
  color: #ffffff;
  filter: brightness(0) invert(1);
}

.sso-hint {
  font-size: 12px;
  color: var(--text);
  opacity: 0.55;
  text-align: center;
}
</style>
