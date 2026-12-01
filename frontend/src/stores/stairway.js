import { defineStore } from 'pinia';
import { StairwayService } from '@/services';
import { cleanUsernameFromRecord, STAIRWAY_CATEGORIES } from '@/lib/stairway';
import { useDesktopModalStore } from '@/stores/desktopModals';

export const useStairwayStore = defineStore('stairway', {
  state: () => ({
    linked: false,
    appUrl: '',
    studioUrl: '',
    discordUsername: '',
    actorId: '',
    actorRole: '',
    canManageRoles: false,
    canEditOverrides: false,
    grantableRoles: [],
    members: [],
    candidates: [],
    isLoading: false,
    isSearching: false,
    lastError: '',
    overrideTarget: null,
  }),

  getters: {
    memberByClusttaUsername: (state) => {
      const map = new Map();
      for (const m of state.members) {
        if (m.clusttaUsername) map.set(m.clusttaUsername.toLowerCase(), m);
        if (m.username) map.set(m.username.toLowerCase(), m);
      }
      return map;
    },

    findMemberForCollaborator: (state) => (collaborator) => {
      if (!collaborator) return null;
      const byHandle = cleanUsernameFromRecord(collaborator).toLowerCase();
      return state.members.find((m) =>
        m.id === collaborator.id ||
        (byHandle && (m.clusttaUsername?.toLowerCase() === byHandle || m.username?.toLowerCase() === byHandle))
      ) || null;
    },

    categorizedMembers: (state) => {
      return (searchQuery = '') => {
        const q = searchQuery.trim().toLowerCase();
        const filtered = !q
          ? state.members
          : state.members.filter((m) => {
              const haystack = [
                m.username,
                m.clusttaUsername,
                m.role,
                ...(m.specialties || []),
                ...(m.effective?.departments || []),
              ].join(' ').toLowerCase();
              return haystack.includes(q);
            });

        return STAIRWAY_CATEGORIES
          .map((cat) => ({
            ...cat,
            members: filtered.filter((m) => m.category === cat.key),
          }))
          .filter((cat) => cat.members.length > 0);
      };
    },

    actorMember: (state) => {
      return state.members.find((m) => m.id === state.actorId) || null;
    },
  },

  actions: {
    async initialize() {
      try {
        const status = await StairwayService.GetSessionStatus();
        this.linked = !!status.linked;
        this.appUrl = status.appUrl || '';
        this.studioUrl = status.studioUrl || '';
        this.discordUsername = status.discordUsername || '';
        if (this.linked) {
          await this.fetchRoster('');
        }
      } catch (error) {
        console.warn('Stairway session status unavailable:', error);
      }
    },

    reset() {
      this.linked = false;
      this.actorId = '';
      this.actorRole = '';
      this.canManageRoles = false;
      this.canEditOverrides = false;
      this.grantableRoles = [];
      this.members = [];
      this.candidates = [];
      this.overrideTarget = null;
      this.lastError = '';
    },

    async fetchRoster(search = '') {
      const searching = !!search.trim();
      if (searching) {
        this.isSearching = true;
      } else {
        this.isLoading = true;
      }
      this.lastError = '';
      try {
        const res = await StairwayService.GetRoster(search || '');
        this.actorId = res.actorId || '';
        this.actorRole = res.actorRole || '';
        this.canManageRoles = !!res.canManageRoles;
        this.canEditOverrides = !!res.canEditOverrides;
        this.grantableRoles = Array.isArray(res.grantableRoles) ? res.grantableRoles : [];
        if (Array.isArray(res.members)) {
          this.members = res.members;
        }
        this.candidates = Array.isArray(res.candidates) ? res.candidates : [];
        if (this.overrideTarget) {
          const refreshed = this.members.find((m) => m.id === this.overrideTarget.id);
          if (refreshed) this.overrideTarget = refreshed;
        }
        return res;
      } catch (error) {
        this.lastError = error?.message || String(error);
        throw error;
      } finally {
        this.isLoading = false;
        this.isSearching = false;
      }
    },

    async setMemberRole(userId, role, specialties = [], transfer = false) {
      await StairwayService.SetMemberRole(userId, role, specialties, transfer);
      await this.fetchRoster('');
    },

    async updatePermissions(userId, override) {
      const view = await StairwayService.UpdateMemberClusttaPermissions(userId, override);
      await this.fetchRoster('');
      return view;
    },

    async resetPermissions(userId) {
      const view = await StairwayService.ResetMemberClusttaPermissions(userId);
      await this.fetchRoster('');
      return view;
    },

    openOverrideModal(member) {
      if (!member) return;
      this.overrideTarget = member;
      useDesktopModalStore().setModalVisibility('stairwayOverrideModal', true);
    },

    openGrantAccessModal() {
      useDesktopModalStore().setModalVisibility('stairwayGrantModal', true);
    },
  },
});
