export interface Project {
  id: string;
  name: string;
  slug: string;
  pack_id: string;
  description: string;
  goal: string;
  autonomy?: string;
  dir_path: string;
  vault_path: string;
  created_at: string;
}

export interface Mission {
  id: string;
  project_id?: string;
  title: string;
  pack_id: string;
  goal: string;
  autonomy: string;
  status: string;
  workspace_path: string;
  vault_path: string;
  created_at: string;
  updated_at: string;
}

export interface Task {
  id: string;
  mission_id: string;
  node_id: string;
  role: string;
  kind: 'agent' | 'gate' | 'checkpoint';
  tier: string;
  status: 'pending' | 'ready' | 'running' | 'waiting_human' | 'done' | 'failed' | 'skipped';
  attempt_count: number;
  worktree_path?: string;
  artifact_paths?: string[];
  last_error?: string;
  updated_at: string;
}

export interface Edge {
  mission_id: string;
  from_node: string;
  to_node: string;
  condition?: string;
}

export interface Run {
  id: string;
  mission_id: string;
  task_id: string;
  session_id?: string;
  runner_kind: string;
  model_tier: string;
  resumed: boolean;
  packet_bytes: number;
  est_tokens_in: number;
  est_tokens_out: number;
  duration_ms: number;
  exit_code: number;
  status: string;
  skills_used?: string[];
  summary?: string;
  created_at: string;
}

export interface Escalation {
  id: string;
  mission_id: string;
  task_id: string;
  code: string;
  prompt: string;
  options?: string[];
  status: 'open' | 'resolved';
  resolution?: string;
  created_at: string;
}

export interface NoteIndex {
  path: string;
  note_id: string;
  type: string;
  mission_id?: string;
  status?: string;
  summary: string;
  links?: string[];
  tags?: string[];
  mtime: string;
}

export interface EfficiencyStats {
  total_runs: number;
  resumed_runs: number;
  rule_transitions: number;
  cli_transitions: number;
  median_packet_bytes: number;
  zero_token_ratio: number;
  session_reuse_rate: number;
}

export interface PackManifest {
  id: string;
  title: string;
  description: string;
  autonomy_default: string;
}

export interface MissionDetail {
  mission: Mission;
  tasks: Task[];
  edges: Edge[];
  runs: Run[];
  escalations: Escalation[];
  efficiency: EfficiencyStats;
}

export interface LoomEvent {
  id: number;
  mission_id: string;
  task_id?: string;
  run_id?: string;
  kind: string;
  payload: Record<string, unknown>;
  created_at: string;
}

export type ViewKey = 'canvas' | 'flow' | 'variants' | 'vault' | 'outputs' | 'telemetry';

export interface ProjectOutput {
  name: string;
  rel_path: string;
  category: 'design' | 'docs' | 'code';
  ext: string;
  size_bytes: number;
  mod_time: number;
  url: string;
}

export interface StyleDials {
  energy: 'calm' | 'balanced' | 'expressive';
  density: 'airy' | 'comfortable' | 'compact';
  motion: 'still' | 'subtle' | 'tactile';
  typography: 'editorial' | 'geometric' | 'humanist' | 'mono-tech';
  palette_mode: 'dark-studio' | 'warm-paper' | 'high-contrast' | 'vivid-brand';
}
