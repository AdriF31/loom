import React from 'react';

interface Props {
  content: string;
  comfortable?: boolean;
}

function stripFrontmatter(raw: string): string {
  const trimmed = raw.replace(/^\uFEFF/, '');
  if (!trimmed.startsWith('---\n') && !trimmed.startsWith('---\r\n')) return trimmed;
  const rest = trimmed.slice(trimmed.startsWith('---\r\n') ? 5 : 4);
  const idx = rest.indexOf('\n---\n');
  if (idx >= 0) return rest.slice(idx + 5);
  const idxCRLF = rest.indexOf('\n---\r\n');
  if (idxCRLF >= 0) return rest.slice(idxCRLF + 6);
  return trimmed;
}

function renderInline(text: string): React.ReactNode[] {
  const nodes: React.ReactNode[] = [];
  const re = /(\[\[[^\]]+\]\]|`[^`]+`|\*\*[^*]+\*\*|\*[^*]+\*|\[[^\]]+\]\([^)]+\))/g;
  let last = 0;
  let m: RegExpExecArray | null;
  let key = 0;
  while ((m = re.exec(text)) !== null) {
    if (m.index > last) nodes.push(text.slice(last, m.index));
    const tok = m[0];
    if (tok.startsWith('[[')) {
      const id = tok.slice(2, -2).split('|')[0];
      nodes.push(
        <span
          key={key++}
          className="px-1.5 py-0.5 rounded font-mono text-[11px]"
          style={{ background: 'var(--accent-soft)', color: 'var(--accent)' }}
        >
          {id}
        </span>,
      );
    } else if (tok.startsWith('`')) {
      nodes.push(
        <code key={key++} className="px-1 py-0.5 rounded font-mono text-[11px] surface-2">
          {tok.slice(1, -1)}
        </code>,
      );
    } else if (tok.startsWith('**')) {
      nodes.push(<strong key={key++}>{tok.slice(2, -2)}</strong>);
    } else if (tok.startsWith('*')) {
      nodes.push(<em key={key++}>{tok.slice(1, -1)}</em>);
    } else if (tok.startsWith('[')) {
      const parts = tok.match(/^\[([^\]]+)\]\(([^)]+)\)$/);
      if (parts && /^https?:\/\//i.test(parts[2])) {
        nodes.push(
          <a
            key={key++}
            href={parts[2]}
            target="_blank"
            rel="noreferrer"
            className="underline"
            style={{ color: 'var(--accent)' }}
          >
            {parts[1]}
          </a>,
        );
      } else {
        nodes.push(tok);
      }
    }
    last = m.index + tok.length;
  }
  if (last < text.length) nodes.push(text.slice(last));
  return nodes;
}

export const MarkdownView: React.FC<Props> = ({ content, comfortable = false }) => {
  const body = stripFrontmatter(content);
  const lines = body.split(/\r?\n/);
  const blocks: React.ReactNode[] = [];
  const pCls = comfortable ? 'text-[15px] leading-7' : 'text-xs leading-relaxed';
  const liCls = comfortable ? 'text-[15px] leading-7' : 'text-xs leading-relaxed';
  let i = 0;

  while (i < lines.length) {
    const line = lines[i];

    // Fenced code block.
    if (line.trim().startsWith('```')) {
      const codeLines: string[] = [];
      i++;
      while (i < lines.length && !lines[i].trim().startsWith('```')) {
        codeLines.push(lines[i]);
        i++;
      }
      i++;
      blocks.push(
        <pre key={blocks.length} className="surface-2 rounded-xl p-3 text-[11px] font-mono overflow-x-auto leading-relaxed">
          {codeLines.join('\n')}
        </pre>,
      );
      continue;
    }

    // Markdown table.
    if (line.includes('|') && i + 1 < lines.length && /^\|?[\s:|-]+\|[\s:|-]*$/.test(lines[i + 1].trim())) {
      const parseRow = (row: string) =>
        row.trim().replace(/^\|/, '').replace(/\|$/, '').split('|').map((c) => c.trim());
      const headers = parseRow(line);
      i += 2;
      const rows: string[][] = [];
      while (i < lines.length && lines[i].includes('|') && lines[i].trim() !== '') {
        rows.push(parseRow(lines[i]));
        i++;
      }
      blocks.push(
        <div key={blocks.length} className="overflow-x-auto rounded-xl border" style={{ borderColor: 'var(--border)' }}>
          <table className="w-full text-left text-[11px]">
            <thead className="surface-2">
              <tr>
                {headers.map((h, hi) => (
                  <th key={hi} className="px-2.5 py-1.5 font-semibold">{renderInline(h)}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((r, ri) => (
                <tr key={ri} className="border-t" style={{ borderColor: 'var(--border)' }}>
                  {r.map((c, ci) => (
                    <td key={ci} className="px-2.5 py-1.5 align-top">{renderInline(c)}</td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>,
      );
      continue;
    }

    // Headings.
    const hm = line.match(/^(#{1,4})\s+(.*)$/);
    if (hm) {
      const lvl = hm[1].length;
      const cls = comfortable
        ? lvl === 1 ? 'font-display text-2xl font-bold pt-3'
          : lvl === 2 ? 'font-display text-lg font-semibold pt-4 border-b pb-1.5'
          : 'text-base font-semibold pt-2'
        : lvl === 1 ? 'font-display text-base font-bold pt-2'
          : lvl === 2 ? 'font-display text-sm font-semibold pt-2 border-b pb-1'
          : 'text-xs font-semibold pt-1.5';
      blocks.push(
        <div key={blocks.length} className={cls} style={lvl === 2 ? { borderColor: 'var(--border)' } : undefined}>
          {renderInline(hm[2])}
        </div>,
      );
      i++;
      continue;
    }

    // Horizontal rule.
    if (/^---+$/.test(line.trim())) {
      blocks.push(<hr key={blocks.length} style={{ borderColor: 'var(--border)' }} />);
      i++;
      continue;
    }

    // Blockquote.
    if (line.trim().startsWith('>')) {
      blocks.push(
        <blockquote
          key={blocks.length}
          className="border-l-2 pl-3 text-xs italic"
          style={{ borderColor: 'var(--accent)', color: 'var(--text-muted)' }}
        >
          {renderInline(line.replace(/^\s*>\s?/, ''))}
        </blockquote>,
      );
      i++;
      continue;
    }

    // Bullet list.
    if (/^\s*[-*]\s+/.test(line)) {
      const items: string[] = [];
      while (i < lines.length && /^\s*[-*]\s+/.test(lines[i])) {
        items.push(lines[i].replace(/^\s*[-*]\s+/, ''));
        i++;
      }
      blocks.push(
        <ul key={blocks.length} className={`list-disc pl-5 space-y-1.5 ${liCls}`}>
          {items.map((it, idx) => <li key={idx}>{renderInline(it)}</li>)}
        </ul>,
      );
      continue;
    }

    // Numbered list.
    if (/^\s*\d+\.\s+/.test(line)) {
      const items: string[] = [];
      while (i < lines.length && /^\s*\d+\.\s+/.test(lines[i])) {
        items.push(lines[i].replace(/^\s*\d+\.\s+/, ''));
        i++;
      }
      blocks.push(
        <ol key={blocks.length} className={`list-decimal pl-5 space-y-1.5 ${liCls}`}>
          {items.map((it, idx) => <li key={idx}>{renderInline(it)}</li>)}
        </ol>,
      );
      continue;
    }

    // Blank line.
    if (line.trim() === '') {
      i++;
      continue;
    }

    // Paragraph.
    blocks.push(
      <p key={blocks.length} className={pCls}>
        {renderInline(line)}
      </p>,
    );
    i++;
  }

  return <div className="space-y-2.5">{blocks}</div>;
};
