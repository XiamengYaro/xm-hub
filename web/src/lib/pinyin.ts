const BOUNDARIES: [string, string][] = [
  ['啊', 'a'],
  ['芭', 'b'],
  ['擦', 'c'],
  ['搭', 'd'],
  ['蛾', 'e'],
  ['发', 'f'],
  ['噶', 'g'],
  ['哈', 'h'],
  ['讥', 'j'],
  ['喀', 'k'],
  ['垃', 'l'],
  ['妈', 'm'],
  ['拿', 'n'],
  ['哦', 'o'],
  ['啪', 'p'],
  ['期', 'q'],
  ['然', 'r'],
  ['撒', 's'],
  ['塌', 't'],
  ['挖', 'w'],
  ['昔', 'x'],
  ['压', 'y'],
  ['匝', 'z'],
];

const zhCollator =
  typeof Intl !== 'undefined' ? new Intl.Collator('zh-Hans-CN') : null;

export function toPinyinInitials(text: string): string {
  if (!text) return '';
  let out = '';
  for (const ch of text) {
    if (/^[a-zA-Z0-9]$/.test(ch)) {
      out += ch.toLowerCase();
      continue;
    }
    if (/[\u4e00-\u9fa5]/.test(ch) && zhCollator) {
      if (zhCollator.compare(ch, '啊') < 0 || zhCollator.compare(ch, '座') > 0) {
        continue;
      }
      for (let i = BOUNDARIES.length - 1; i >= 0; i--) {
        if (zhCollator.compare(ch, BOUNDARIES[i][0]) >= 0) {
          out += BOUNDARIES[i][1];
          break;
        }
      }
    }
  }
  return out;
}

export function fuzzyMatch(query: string, ...fields: (string | undefined | null)[]): boolean {
  const q = query.trim().toLowerCase();
  if (!q) return true;

  for (const raw of fields) {
    if (!raw) continue;
    const lower = raw.toLowerCase();
    if (lower.includes(q)) return true;
    const py = toPinyinInitials(raw);
    if (py && py.includes(q)) return true;
  }
  return false;
}
