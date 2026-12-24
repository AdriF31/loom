import type { MissionDetail, NoteIndex, PackManifest } from './types';

export const DEMO_PACKS: PackManifest[] = [
  {
    id: 'software-engineering',
    title: 'Software Engineering',
    description: 'Spec-first, parallel worktree build, 0-token gates, and independent verification.',
    autonomy_default: 'checkpoint-design',
  },
  {
    id: 'ui-ux-design',
    title: 'UI/UX Design Studio',
    description: 'Distinct visual worlds, interactive variants, human pick, prototype, and critique via Impeccable.',
    autonomy_default: 'checkpoint-design',
  },
  {
    id: 'research-writing',
    title: 'Research & Writing',
    description: 'Parallel sourced research into atomic Obsidian notes, fact-check, and humanized polish.',
    autonomy_default: 'full',
  },
  {
    id: 'market-research',
    title: 'Market Research & Intelligence',
    description: 'Competitor, pricing, and audience sweeps synthesized into evidence-backed strategy briefs.',
    autonomy_default: 'full',
  },
];

export const DEMO_DETAIL: MissionDetail = {
  mission: {
    id: 'MSN-DEMO-001',
    title: 'Launch Studio Workbench',
    pack_id: 'software-engineering',
    goal: 'Build a token-lean autonomous workbench with interactive Variant Explorer and Obsidian context graph.',
    autonomy: 'checkpoint-design',
    status: 'active',
    workspace_path: '.',
    vault_path: './vault',
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
  },
  tasks: [
    { id: 't1', mission_id: 'MSN-DEMO-001', node_id: 'plan', role: 'architect', kind: 'agent', tier: 'deep', status: 'done', attempt_count: 1, updated_at: new Date().toISOString() },
    { id: 't2', mission_id: 'MSN-DEMO-001', node_id: 'design_variants', role: 'designer', kind: 'agent', tier: 'deep', status: 'done', attempt_count: 1, updated_at: new Date().toISOString() },
    { id: 't3', mission_id: 'MSN-DEMO-001', node_id: 'human_pick', role: 'human', kind: 'checkpoint', tier: '—', status: 'waiting_human', attempt_count: 0, updated_at: new Date().toISOString() },
    { id: 't4', mission_id: 'MSN-DEMO-001', node_id: 'backend', role: 'backend', kind: 'agent', tier: 'standard', status: 'running', attempt_count: 1, worktree_path: '.loom/worktrees/backend', updated_at: new Date().toISOString() },
    { id: 't5', mission_id: 'MSN-DEMO-001', node_id: 'frontend', role: 'frontend', kind: 'agent', tier: 'standard', status: 'pending', attempt_count: 0, worktree_path: '.loom/worktrees/frontend', updated_at: new Date().toISOString() },
    { id: 't6', mission_id: 'MSN-DEMO-001', node_id: 'auto_gate', role: 'rules', kind: 'gate', tier: '0-tok', status: 'pending', attempt_count: 0, updated_at: new Date().toISOString() },
    { id: 't7', mission_id: 'MSN-DEMO-001', node_id: 'verify', role: 'verifier', kind: 'agent', tier: 'deep', status: 'pending', attempt_count: 0, updated_at: new Date().toISOString() },
  ],
  edges: [
    { mission_id: 'MSN-DEMO-001', from_node: 'plan', to_node: 'design_variants' },
    { mission_id: 'MSN-DEMO-001', from_node: 'design_variants', to_node: 'human_pick' },
    { mission_id: 'MSN-DEMO-001', from_node: 'plan', to_node: 'backend' },
    { mission_id: 'MSN-DEMO-001', from_node: 'human_pick', to_node: 'frontend' },
    { mission_id: 'MSN-DEMO-001', from_node: 'backend', to_node: 'auto_gate' },
    { mission_id: 'MSN-DEMO-001', from_node: 'frontend', to_node: 'auto_gate' },
    { mission_id: 'MSN-DEMO-001', from_node: 'auto_gate', to_node: 'verify' },
  ],
  runs: [
    { id: 'RUN-101', mission_id: 'MSN-DEMO-001', task_id: 't1', runner_kind: 'claude', model_tier: 'deep', resumed: false, packet_bytes: 2840, est_tokens_in: 710, est_tokens_out: 940, duration_ms: 8200, exit_code: 0, status: 'ok', skills_used: ['prod-backend', 'security-baseline', 'ponytail', 'caveman'], summary: 'Created MSN-DEMO-001 spec and contract.', created_at: new Date().toISOString() },
    { id: 'RUN-102', mission_id: 'MSN-DEMO-001', task_id: 't2', runner_kind: 'kiro', model_tier: 'deep', resumed: true, packet_bytes: 3120, est_tokens_in: 780, est_tokens_out: 1180, duration_ms: 9600, exit_code: 0, status: 'ok', skills_used: ['impeccable', 'caveman'], summary: 'Generated 3 distinct interactive directions.', created_at: new Date().toISOString() },
  ],
  escalations: [
    { id: 'ESC-001', mission_id: 'MSN-DEMO-001', task_id: 't3', code: 'CHECKPOINT', prompt: 'Pick a design direction or mix tokens in Variant Explorer before frontend build starts.', status: 'open', created_at: new Date().toISOString() },
  ],
  efficiency: {
    total_runs: 2,
    resumed_runs: 1,
    rule_transitions: 4,
    cli_transitions: 2,
    median_packet_bytes: 2980,
    zero_token_ratio: 0.67,
    session_reuse_rate: 0.5,
  },
};

export const DEMO_NOTES: NoteIndex[] = [
  { path: 'vault/10-missions/MSN-DEMO-001.md', note_id: 'MSN-DEMO-001', type: 'mission', mission_id: 'MSN-DEMO-001', status: 'active', summary: 'Launch token-lean multi-domain studio workbench.', links: ['SPEC-001', 'DES-001', 'DEC-002'], tags: ['loom'], mtime: new Date().toISOString() },
  { path: 'vault/40-specs/SPEC-001.md', note_id: 'SPEC-001', type: 'spec', mission_id: 'MSN-DEMO-001', status: 'approved', summary: 'Go daemon + SQLite state bus + REST/SSE API contract.', links: ['DEC-002', 'RES-004'], tags: ['architecture'], mtime: new Date().toISOString() },
  { path: 'vault/30-design/DES-001.md', note_id: 'DES-001', type: 'brief', mission_id: 'MSN-DEMO-001', status: 'review', summary: 'Three distinct visual worlds ready for Variant Explorer pick.', links: ['MSN-DEMO-001'], tags: ['ui-ux', 'impeccable'], mtime: new Date().toISOString() },
  { path: 'vault/50-decisions/DEC-002.md', note_id: 'DEC-002', type: 'decision', mission_id: 'MSN-DEMO-001', status: 'approved', summary: 'Pure-Go SQLite for machine state; Obsidian Vault for human memory.', links: ['SPEC-001'], tags: ['storage'], mtime: new Date().toISOString() },
  { path: 'vault/20-research/RES-004.md', note_id: 'RES-004', type: 'research', mission_id: 'MSN-DEMO-001', status: 'approved', summary: '1-hop wikilink context packing keeps median packets under 3 KB.', links: ['SPEC-001', 'CMP-001'], tags: ['efficiency'], mtime: new Date().toISOString() },
  { path: 'vault/20-research/CMP-001.md', note_id: 'CMP-001', type: 'competitor', mission_id: 'MSN-DEMO-001', status: 'approved', summary: 'Benchmark vs cold-start CLI orchestrators baseline.', links: ['RES-004'], tags: ['market-research'], mtime: new Date().toISOString() },
];
