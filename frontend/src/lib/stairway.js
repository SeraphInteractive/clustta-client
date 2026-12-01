const STORAGE_ENV_KEY = 'stairway.envPreset';
const STORAGE_CUSTOM_APP_KEY = 'stairway.customAppUrl';
const STORAGE_CUSTOM_STUDIO_KEY = 'stairway.customStudioUrl';

export const STAIRWAY_PRESETS = {
  prod: {
    id: 'prod',
    label: 'Prod',
    appUrl: 'https://app.projectstairway.net',
    studioUrl: 'https://clustta.projectstairway.net',
  },
  dev: {
    id: 'dev',
    label: 'Dev',
    appUrl: 'https://dev-app.projectstairway.net',
    studioUrl: 'https://dev-clustta.projectstairway.net',
  },
};

export function loadSavedEnvironment() {
  try {
    const preset = localStorage.getItem(STORAGE_ENV_KEY) || 'prod';
    const customAppUrl = localStorage.getItem(STORAGE_CUSTOM_APP_KEY) || STAIRWAY_PRESETS.prod.appUrl;
    const customStudioUrl = localStorage.getItem(STORAGE_CUSTOM_STUDIO_KEY) || STAIRWAY_PRESETS.prod.studioUrl;
    return {
      preset: ['prod', 'dev', 'custom'].includes(preset) ? preset : 'prod',
      customAppUrl,
      customStudioUrl,
    };
  } catch {
    return {
      preset: 'prod',
      customAppUrl: STAIRWAY_PRESETS.prod.appUrl,
      customStudioUrl: STAIRWAY_PRESETS.prod.studioUrl,
    };
  }
}

export function saveEnvironment(preset, customAppUrl, customStudioUrl) {
  try {
    localStorage.setItem(STORAGE_ENV_KEY, preset);
    if (customAppUrl) localStorage.setItem(STORAGE_CUSTOM_APP_KEY, customAppUrl.trim());
    if (customStudioUrl) localStorage.setItem(STORAGE_CUSTOM_STUDIO_KEY, customStudioUrl.trim());
  } catch {
    // ignore storage failures inside sandboxed previews
  }
}

export function resolveEnvironmentUrls(preset, customAppUrl, customStudioUrl) {
  if (preset === 'dev') {
    return { ...STAIRWAY_PRESETS.dev };
  }
  if (preset === 'custom') {
    return {
      id: 'custom',
      label: 'Custom',
      appUrl: (customAppUrl || STAIRWAY_PRESETS.prod.appUrl).trim().replace(/\/+$/, ''),
      studioUrl: (customStudioUrl || STAIRWAY_PRESETS.prod.studioUrl).trim().replace(/\/+$/, ''),
    };
  }
  return { ...STAIRWAY_PRESETS.prod };
}

export function isSyntheticStairwayEmail(email) {
  const value = String(email || '').trim().toLowerCase();
  if (!value) return true;
  return value.endsWith('@users.projectstairway.net') || value === 'offline@local';
}

export function cleanUsernameFromRecord(record) {
  if (!record) return '';
  if (record.discordUsername) return String(record.discordUsername).replace(/^@/, '');
  if (record.discord_username) return String(record.discord_username).replace(/^@/, '');
  if (record.username) return String(record.username).replace(/^@/, '');
  const email = String(record.email || '').trim();
  if (email.toLowerCase().endsWith('@users.projectstairway.net')) {
    return email.split('@')[0];
  }
  return '';
}

export function formatDisplayHandle(record) {
  const handle = cleanUsernameFromRecord(record);
  if (handle) return `@${handle}`;
  const full = `${record?.first_name || ''} ${record?.last_name || ''}`.replace(/\s*-\s*$/, '').trim();
  return full || 'Unknown';
}

export const STAIRWAY_ROLE_LABELS = {
  super_admin: 'Super Admin',
  admin: 'Admin',
  supervisor: 'Supervisor',
  senior_contributor: 'Senior Contributor',
  contributor: 'Contributor',
  voter: 'Voter',
  member: 'Member',
};

export function formatStairwayRole(role) {
  return STAIRWAY_ROLE_LABELS[role] || String(role || '');
}

export function formatSpecialty(specialty) {
  if (!specialty) return '';
  if (specialty === 'lighting_and_vfx_lead') return 'Lighting and VFX Lead';
  if (specialty === 'modeling_and_surfacing_lead') return 'Modeling and Surfacing Lead';
  return String(specialty)
    .split('_')
    .map((part) => (part === '3d' ? '3D' : part.charAt(0).toUpperCase() + part.slice(1)))
    .join(' ');
}

export const STAIRWAY_CATEGORIES = [
  {
    key: 'leadership',
    title: 'Leadership',
    subtitle: 'Executive directors and studio administrators',
  },
  {
    key: 'supervisors',
    title: 'Department Supervisors',
    subtitle: 'Leads overseeing scene departments and review QA',
  },
  {
    key: 'senior_contributors',
    title: 'Senior Contributors',
    subtitle: 'Trusted artists with priority task claiming',
  },
  {
    key: 'contributors',
    title: 'Contributors',
    subtitle: 'Portfolio-approved artists synced by department',
  },
  {
    key: 'custom_overrides',
    title: 'Custom Overrides',
    subtitle: 'Members with bespoke Clustta access rules',
  },
];

export const STAIRWAY_DEPARTMENTS = [
  { slug: 'art-and-writing', label: 'Art & Writing' },
  { slug: 'assets', label: 'Assets' },
  { slug: 'animation', label: 'Animation' },
  { slug: 'lighting-and-vfx', label: 'Lighting & VFX' },
  { slug: 'post-production', label: 'Post-Production' },
];

export const ADMIN_SPECIALTIES = [
  'producer',
  'creative_director',
  'production_manager',
  'technical_director',
];

export const SUPERVISOR_SPECIALTIES = [
  'art_director',
  'modeling_and_surfacing_lead',
  'rigging_supervisor',
  'layout_previs_lead',
  'animation_supervisor',
  'lighting_and_vfx_lead',
  'editorial_supervisor',
  'sound_director',
];

export const CONTRIBUTOR_SPECIALTIES = [
  'animator',
  'layout_artist',
  '3d_modeler',
  'rigger',
  'surface_texture_artist',
  'lighting_artist',
  'vfx_artist',
  'concept_artist',
  'screenwriter',
  'voice_actor',
  'sound_designer',
  'video_editor',
];

export const TEAM_SPECIALTIES = ['media_team'];

const SUPERVISOR_GRANTABLE = {
  art_director: ['concept_artist', 'screenwriter'],
  modeling_and_surfacing_lead: ['surface_texture_artist', '3d_modeler', 'rigger'],
  modelling_supervisor: ['3d_modeler'],
  rigging_supervisor: ['rigger', '3d_modeler'],
  surfacing_lookdev_lead: ['surface_texture_artist', '3d_modeler', 'rigger'],
  layout_previs_lead: ['layout_artist', 'animator'],
  animation_supervisor: ['animator', 'layout_artist', 'video_editor'],
  lighting_and_vfx_lead: ['lighting_artist', 'vfx_artist'],
  cfx_vfx_supervisor: ['vfx_artist'],
  lighting_compositing_supervisor: ['lighting_artist', 'vfx_artist'],
  editorial_supervisor: ['video_editor'],
  sound_director: ['sound_designer', 'voice_actor'],
};

export function allowedSpecialtiesFor(role, actorRole, actorSpecialties = []) {
  const isAdmin = actorRole === 'super_admin' || actorRole === 'admin';
  if (role === 'super_admin' || role === 'admin') {
    return isAdmin ? [...ADMIN_SPECIALTIES, ...TEAM_SPECIALTIES] : [];
  }
  if (role === 'supervisor') {
    return isAdmin ? [...SUPERVISOR_SPECIALTIES, ...TEAM_SPECIALTIES] : [];
  }
  if (role === 'senior_contributor' || role === 'contributor') {
    if (isAdmin) return [...CONTRIBUTOR_SPECIALTIES, ...TEAM_SPECIALTIES];
    const allowed = new Set();
    for (const s of actorSpecialties) {
      for (const child of SUPERVISOR_GRANTABLE[s] || []) allowed.add(child);
    }
    return [...allowed];
  }
  return [];
}

export const CLUSTTA_CAPABILITY_GROUPS = [
  {
    key: 'files',
    title: 'Files & Sync',
    items: [
      { key: 'canDownload', label: 'Pull & Download Checkpoints' },
      { key: 'canUpload', label: 'Push Checkpoints & Edits' },
      { key: 'canManageDependencies', label: 'Manage Linked Asset Dependencies' },
    ],
  },
  {
    key: 'production',
    title: 'Shots & Collections',
    items: [
      { key: 'canCreateAssets', label: 'Create Shots & Assets' },
      { key: 'canManageTags', label: 'Manage Tags' },
    ],
  },
  {
    key: 'governance',
    title: 'Review & Destructive',
    items: [
      { key: 'canSetReviewStatus', label: 'Set Review Status (Approve / Retake)' },
      { key: 'canDelete', label: 'Delete Shots & Checkpoints' },
    ],
  },
];
