import type {
  EfficiencyStats,
  LoomEvent,
  Mission,
  MissionDetail,
  NoteIndex,
  PackManifest,
  Project,
  ProjectOutput,
} from './types';

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  if (init?.method && init.method !== 'GET' && init.method !== 'HEAD') {
    headers.set('X-Loom', '1');
    if (!headers.has('Content-Type') && init.body) {
      headers.set('Content-Type', 'application/json');
    }
  }
  const res = await fetch(url, { ...init, headers });
  if (!res.ok) {
    throw new Error(`${res.status} ${res.statusText}`);
  }
  return res.json() as Promise<T>;
}

export const loomApi = {
  health: () => request<{ status: string }>('/healthz'),
  packs: () => request<Record<string, PackManifest>>('/api/packs'),
  projects: () => request<Project[]>('/api/projects'),
  createProject: (payload: { name: string; pack_id: string; description: string; goal: string; autonomy?: string; auto_plan_backlog?: boolean }) =>
    request<Project>('/api/projects', { method: 'POST', body: JSON.stringify(payload) }),
  projectBacklog: (id: string) =>
    request<{ exists: boolean; items: { id: string; priority: string; title: string; goal: string }[] }>(
      `/api/projects/${encodeURIComponent(id)}/backlog`,
    ),
  planBacklog: (id: string) =>
    request<{ items: { id: string; priority: string; title: string; goal: string }[] }>(
      `/api/projects/${encodeURIComponent(id)}/backlog/plan`,
      { method: 'POST' },
    ),
  launchBacklog: (id: string) =>
    request<{ created: Mission[] }>(`/api/projects/${encodeURIComponent(id)}/backlog/launch`, {
      method: 'POST',
    }),
  deleteProject: (id: string, mode: 'remove' | 'purge', confirmName: string) =>
    request<{ deleted: string; name: string; mode: string }>(`/api/projects/${encodeURIComponent(id)}`, {
      method: 'DELETE',
      body: JSON.stringify({ mode, confirm_name: confirmName }),
    }),
  projectOutputs: (projectId: string) =>
    request<ProjectOutput[]>(`/api/projects/${encodeURIComponent(projectId)}/outputs`),
  missions: (projectId?: string) =>
    request<Mission[]>(projectId ? `/api/missions?project_id=${encodeURIComponent(projectId)}` : '/api/missions'),
  missionDetail: (id: string) => request<MissionDetail>(`/api/missions/${encodeURIComponent(id)}`),
  missionEvents: (id: string) => request<LoomEvent[]>(`/api/missions/${encodeURIComponent(id)}/events`),
  missionQuestions: (id: string) =>
    request<{ id: string; from_role: string; to_role: string; question: string; answer?: string; status: string; created_at: string }[]>(
      `/api/missions/${encodeURIComponent(id)}/questions`,
    ),
  createMission: (payload: { project_id?: string; title: string; pack_id: string; goal: string }) =>
    request<Mission>('/api/missions', { method: 'POST', body: JSON.stringify(payload) }),
  tickMission: (id: string) =>
    request<{ status: string }>(`/api/missions/${encodeURIComponent(id)}/tick`, { method: 'POST' }),
  retryTask: (missionId: string, taskId: string) =>
    request<{ status: string }>(
      `/api/missions/${encodeURIComponent(missionId)}/tasks/${encodeURIComponent(taskId)}/retry`,
      { method: 'POST' },
    ),
  missionVariants: (missionId: string) =>
    request<{ name: string; kind: 'html' | 'png'; url: string }[]>(
      `/api/missions/${encodeURIComponent(missionId)}/variants`,
    ),
  resolveEscalation: (id: string, resolution: string) =>
    request(`/api/escalations/${encodeURIComponent(id)}/resolve`, {
      method: 'POST',
      body: JSON.stringify({ resolution }),
    }),
  vaultNotes: (missionId?: string) =>
    request<NoteIndex[]>(missionId ? `/api/vault/notes?mission_id=${encodeURIComponent(missionId)}` : '/api/vault/notes'),
  vaultNoteContent: (path: string) =>
    request<{ path: string; content: string }>(`/api/vault/note?path=${encodeURIComponent(path)}`),
  reindexVault: () => request<{ indexed: number }>('/api/vault/reindex', { method: 'POST' }),
  telemetry: (missionId?: string) =>
    request<EfficiencyStats>(missionId ? `/api/telemetry?mission_id=${encodeURIComponent(missionId)}` : '/api/telemetry'),
  schedulerStatus: () => request<{ paused: boolean }>('/api/scheduler/status'),
  pauseScheduler: () => request<{ paused: boolean }>('/api/scheduler/pause', { method: 'POST' }),
  resumeScheduler: () => request<{ paused: boolean }>('/api/scheduler/resume', { method: 'POST' }),
  runners: () =>
    request<{ active: string; runners: { kind: string; bin: string; available: boolean }[] }>('/api/runners'),
  switchRunner: (kind: string) =>
    request<{ active: string; runners: { kind: string; bin: string; available: boolean }[] }>('/api/runners/switch', {
      method: 'POST',
      body: JSON.stringify({ kind }),
    }),
};
