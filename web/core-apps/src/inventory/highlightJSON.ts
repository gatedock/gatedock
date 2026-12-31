/** Token kinds used by the metadata viewer. */
export type JsonTokenKind = "key" | "string" | "number" | "literal" | "punct" | "space";

export type JsonToken = {
  kind: JsonTokenKind;
  text: string;
};

const SPACE = new Set([" ", "\n", "\r", "\t"]);
const PUNCT = new Set(["{", "}", "[", "]", ",", ":"]);

/** Pretty-print a JSON value with two-space indentation. */
export function prettyJSON(value: unknown): string {
  return JSON.stringify(value, null, 2);
}

/**
 * Split pretty-printed JSON into tokens for syntax highlighting.
 * Object keys are distinguished from string values by a following colon.
 */
export function tokenizeJSON(source: string): JsonToken[] {
  const tokens: JsonToken[] = [];
  let i = 0;
  while (i < source.length) {
    const ch = source[i];
    if (SPACE.has(ch)) {
      let j = i + 1;
      while (j < source.length && SPACE.has(source[j])) j += 1;
      tokens.push({ kind: "space", text: source.slice(i, j) });
      i = j;
      continue;
    }
    if (PUNCT.has(ch)) {
      tokens.push({ kind: "punct", text: ch });
      i += 1;
      continue;
    }
    if (ch === '"') {
      let j = i + 1;
      while (j < source.length) {
        if (source[j] === "\\") {
          j += 2;
          continue;
        }
        if (source[j] === '"') {
          j += 1;
          break;
        }
        j += 1;
      }
      const text = source.slice(i, Math.min(j, source.length));
      let k = Math.min(j, source.length);
      while (k < source.length && SPACE.has(source[k])) k += 1;
      tokens.push({ kind: source[k] === ":" ? "key" : "string", text });
      i = Math.min(j, source.length);
      continue;
    }
    if (ch === "-" || (ch >= "0" && ch <= "9")) {
      let j = i + 1;
      while (j < source.length && /[0-9eE+.\-]/.test(source[j])) j += 1;
      tokens.push({ kind: "number", text: source.slice(i, j) });
      i = j;
      continue;
    }
    if (source.startsWith("true", i)) {
      tokens.push({ kind: "literal", text: "true" });
      i += 4;
      continue;
    }
    if (source.startsWith("false", i)) {
      tokens.push({ kind: "literal", text: "false" });
      i += 5;
      continue;
    }
    if (source.startsWith("null", i)) {
      tokens.push({ kind: "literal", text: "null" });
      i += 4;
      continue;
    }
    tokens.push({ kind: "punct", text: ch });
    i += 1;
  }
  return tokens;
}
